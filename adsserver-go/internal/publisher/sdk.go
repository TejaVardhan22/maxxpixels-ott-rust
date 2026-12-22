package publisher

import (
	"net/http"
)

type SDKServer struct {
	apiBaseURL string
}

func NewSDKServer(apiBaseURL string) *SDKServer {
	return &SDKServer{apiBaseURL: apiBaseURL}
}

// ServeSDKJS returns a lightweight javascript SDK that registers placements, renders display creatives, and tracks viewability.
func (s *SDKServer) ServeSDKJS(w http.ResponseWriter, r *http.Request) {
	jsCode := `(function() {
		var script = document.currentScript || document.querySelector('script[src*="ads.js"]');
		var baseURL = script ? new URL(script.src).origin : window.location.origin;
		
		function trackImpression(url) {
			var img = new Image();
			img.src = url;
		}

		window.Ads = {
			publisherId: null,
			init: function(config) {
				this.publisherId = config.publisherId;
				this.scanSlots();
			},
			scanSlots: function() {
				var slots = document.querySelectorAll('.ad-slot');
				for (var i = 0; i < slots.length; i++) {
					var slot = slots[i];
					var placement = slot.getAttribute('data-placement');
					if (placement && !slot.getAttribute('data-ad-loaded')) {
						this.display({
							placement: placement,
							container: slot
						});
					}
				}
			},
			display: function(config) {
				var container = typeof config.container === 'string' ? document.querySelector(config.container) : config.container;
				if (!container) return;
				
				var publisherId = this.publisherId || container.getAttribute('data-publisher');
				var placementId = config.placement;

				var payload = {
					publisher_id: publisherId,
					placement_id: placementId,
					formats: ["banner", "native"],
					sizes: [{ width: 300, height: 250 }],
					page: {
						url: window.location.href,
						domain: window.location.hostname
					},
					device: {
						type: /Mobi|Android/i.test(navigator.userAgent) ? 'mobile' : 'desktop',
						os: navigator.platform,
						browser: navigator.userAgent
					},
					context: {}
				};

				fetch(baseURL + '/v1/ad/request', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(payload)
				})
				.then(function(res) { return res.json(); })
				.then(function(res) {
					if (res.success && res.data && res.data.status === 'FILLED') {
						renderAd(container, res.data.ad);
					}
				})
				.catch(function(err) {
					console.error("Ad display request failed", err);
				});
			}
		};

		function renderAd(container, ad) {
			container.innerHTML = '';
			container.setAttribute('data-ad-loaded', 'true');

			var link = document.createElement('a');
			link.href = ad.click_url;
			link.target = '_blank';
			link.style.display = 'inline-block';
			link.style.textDecoration = 'none';

			if (ad.type === 'banner' || ad.type === 'image') {
				var img = document.createElement('img');
				img.src = ad.asset_url;
				img.style.maxWidth = '100%';
				img.style.border = 'none';
				if (ad.width) img.width = ad.width;
				if (ad.height) img.height = ad.height;
				link.appendChild(img);
			} else if (ad.type === 'native' && ad.native) {
				var wrap = document.createElement('div');
				wrap.style.border = '1px solid #ddd';
				wrap.style.padding = '10px';
				wrap.style.fontFamily = 'sans-serif';
				
				var headline = document.createElement('h3');
				headline.innerText = ad.native.headline;
				wrap.appendChild(headline);

				var body = document.createElement('p');
				body.innerText = ad.native.description;
				wrap.appendChild(body);

				var button = document.createElement('button');
				button.innerText = ad.native.cta;
				wrap.appendChild(button);

				link.appendChild(wrap);
			}

			container.appendChild(link);

			// Setup IAB Viewability Tracking (track impression once 50% of element is visible for 1s)
			var observer = new IntersectionObserver(function(entries) {
				entries.forEach(function(entry) {
					if (entry.isIntersecting) {
						// Element visible in viewport
						setTimeout(function() {
							if (entry.target.getAttribute('data-ad-loaded') === 'true') {
								trackImpression(ad.impression_url);
								observer.unobserve(entry.target);
							}
						}, 1000); // 1-second viewability cap
					}
				});
			}, { threshold: 0.5 });

			observer.observe(container);
		}

		// Auto-initialize when script loads
		document.addEventListener('DOMContentLoaded', function() {
			var script = document.querySelector('script[data-publisher]');
			if (script) {
				var pubId = script.getAttribute('data-publisher');
				window.Ads.init({ publisherId: pubId });
			}
		});
	})();`

	w.Header().Set("Content-Type", "application/javascript")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(jsCode))
}
