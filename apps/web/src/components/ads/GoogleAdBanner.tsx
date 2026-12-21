'use client';

import { useEffect, useRef, useState } from 'react';
import { resolveBannerSlot, shouldReportBanner } from './bannerPolicy';

const slots = {
  home: process.env.NEXT_PUBLIC_ADSENSE_SLOT_HOME,
  explore: process.env.NEXT_PUBLIC_ADSENSE_SLOT_EXPLORE,
  detail: process.env.NEXT_PUBLIC_ADSENSE_SLOT_DETAIL,
  player: process.env.NEXT_PUBLIC_ADSENSE_SLOT_PLAYER,
} as const;

export type BannerPlacement = keyof typeof slots;

export interface GoogleAdBannerProps {
  placement: BannerPlacement;
  className?: string;
  contentId?: number;
}

export default function GoogleAdBanner(props: GoogleAdBannerProps) {
  const slot = resolveBannerSlot(slots[props.placement], process.env.NEXT_PUBLIC_GOOGLE_ADSENSE_DEFAULT_SLOT);
  const client = process.env.NEXT_PUBLIC_GOOGLE_ADSENSE_CLIENT_ID?.trim() ||
    'ca-pub-2191993313473081';

  // A display ad must use a real AdSense ad unit, not a made-up placement ID.
  if (!slot || !/^ca-pub-\d{16}$/.test(client)) return null;
  return <BannerUnit key={`${props.placement}:${slot}:${props.contentId ?? ''}`} {...props} slot={slot} client={client} />;
}

function BannerUnit({
  placement, className = '', contentId, slot, client,
}: GoogleAdBannerProps & { slot: string; client: string }) {
  const adRef = useRef<HTMLModElement>(null);
  const requested = useRef(false);
  const reported = useRef(false);
  const [status, setStatus] = useState<string | null>(null);

  useEffect(() => {
    const ad = adRef.current;
    if (!ad) return;
    let visible = false;

    // Google controls data-ad-status. Only report filled units that have
    // actually entered the viewport, not requests, blanks or ad-blocked units.
    const reportIfVisible = () => {
      const nextStatus = ad.getAttribute('data-ad-status');
      setStatus(nextStatus);
      if (!shouldReportBanner(nextStatus, visible && document.visibilityState === 'visible', reported.current)) return;
      reported.current = true;
      const token = `web-banner-${crypto.randomUUID()}`;
      void fetch('/api/v1/ads/events', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        keepalive: true,
        body: JSON.stringify({
          sessionToken: token,
          dedupKey: token,
          ...(contentId && contentId > 0 ? { contentId } : {}),
          providerCode: 'ADSENSE',
          eventType: 'IMPRESSION',
          metadata: { device: 'WEB', format: 'BANNER', placement, slot },
        }),
      }).catch(() => {});
    };

    const statusObserver = new MutationObserver(reportIfVisible);
    statusObserver.observe(ad, { attributes: true, attributeFilter: ['data-ad-status'] });
    const visibilityObserver = new IntersectionObserver(([entry]) => {
      visible = Boolean(entry?.isIntersecting && entry.intersectionRatio >= 0.5);
      reportIfVisible();
    }, { threshold: 0.5 });
    visibilityObserver.observe(ad);
    document.addEventListener('visibilitychange', reportIfVisible);

    if (!requested.current) {
      requested.current = true;
      try {
        const adsWindow = window as Window & { adsbygoogle?: Record<string, unknown>[] };
        // Queue the unit before loading the SDK; no global ad script on
        // authentication, account, payment or empty catalogue screens.
        (adsWindow.adsbygoogle = adsWindow.adsbygoogle || []).push({});
        if (!document.querySelector('script[src^="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"]')) {
          const script = document.createElement('script');
          script.async = true;
          script.crossOrigin = 'anonymous';
          script.src = 'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=' + encodeURIComponent(client);
          document.head.appendChild(script);
        }
      } catch {
        // Never retry a single ad unit automatically or interrupt playback.
      }
    }
    reportIfVisible();
    return () => {
      statusObserver.disconnect();
      visibilityObserver.disconnect();
      document.removeEventListener('visibilitychange', reportIfVisible);
    };
  }, [client, contentId, placement, slot]);

  return (
    <div
      data-maxx-banner={placement}
      hidden={status === 'unfilled'}
      className={`mx-auto w-full max-w-5xl shrink-0 px-4 ${status === 'filled' ? 'py-4' : ''} ${className}`}
    >
      <ins
        ref={adRef}
        className="adsbygoogle"
        style={{ display: 'block' }}
        data-ad-client={client}
        data-ad-slot={slot}
        data-ad-format="auto"
        data-full-width-responsive="true"
      />
    </div>
  );
}
