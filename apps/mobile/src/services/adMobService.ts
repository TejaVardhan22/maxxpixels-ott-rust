import mobileAds, {
  InterstitialAd,
  RewardedAd,
  TestIds,
  AdEventType,
  RewardedAdEventType,
  MaxAdContentRating,
} from 'react-native-google-mobile-ads';
import { SettingsService } from './settingsService';
import { ApiClient } from './apiClient';

export class AdMobService {
  public static readonly PROD_BANNER_ID = 'ca-app-pub-2191993313473081/9642555174';
  public static readonly PROD_INTERSTITIAL_ID = 'ca-app-pub-2191993313473081/2987672632';
  private static readonly LEGACY_PARTNER_BANNER_ID = 'ca-app-pub-2191993313473081/7343539365';
  private static readonly LEGACY_BANNER_ID = 'ca-app-pub-2191993313473081/8776873716';

  private static _initialized = false;
  private static _initPromise: Promise<void> | null = null;
  private static _readyListeners: Set<() => void> = new Set();
  private static _interstitialAd: InterstitialAd | null = null;
  private static _interstitialLoadedListeners: Set<() => void> = new Set();
  private static _interstitialLoading = false;
  private static _interstitialUnitId: string | null = null;
  private static _disposeInterstitial: (() => void) | null = null;

  private static _interstitialRetries = 0;
  private static _isShowingInterstitial = false;

  public static isInitialized(): boolean {
    return this._initialized;
  }

  public static onReady(listener: () => void): () => void {
    if (this._initialized) {
      listener();
      return () => {};
    }
    this._readyListeners.add(listener);
    return () => {
      this._readyListeners.delete(listener);
    };
  }

  private static notifyReady(): void {
    this._readyListeners.forEach((cb) => {
      try {
        cb();
      } catch {}
    });
    this._readyListeners.clear();
  }

  public static async init(): Promise<void> {
    if (this._initialized) return;
    if (this._initPromise) return this._initPromise;

    this._initPromise = (async () => {
      try {
        try {
          await mobileAds().setRequestConfiguration({
            maxAdContentRating: MaxAdContentRating.PG,
            tagForChildDirectedTreatment: false,
            tagForUnderAgeOfConsent: false,
            testDeviceIdentifiers: ['EMULATOR'],
          });
        } catch {}

        // Initialize the native Google Mobile Ads SDK in parallel with remote settings
        // so BannerAd views mounted on HomeScreen never request ads before SDK init.
        const [sdkResult] = await Promise.allSettled([
          mobileAds().initialize(),
          SettingsService.init(),
        ]);

        // Retry if initialization raced with Activity creation.
        const adapters = sdkResult.status === 'fulfilled' ? sdkResult.value : await mobileAds().initialize();
        console.info('[AdMobService] Mediation adapter status:', adapters.map(({ name, state, description }) => ({ name, state, description })));

        this._initialized = true;
        SettingsService.onRemoteSettingsChanged(() => {
          if (!this._isShowingInterstitial && !this.isInterstitialEnabled()) this.clearInterstitial();
          if (this.isInterstitialEnabled()) this.preloadInterstitial();
        });
        console.log('[AdMobService] Google Mobile Ads SDK initialized successfully.');
        this.notifyReady();

        if (this.isInterstitialEnabled()) this.preloadInterstitial();
      } catch (error) {
        console.warn('[AdMobService] Failed to initialize Google Mobile Ads:', error);
        // Keep the SDK unready so a later foreground transition can retry initialization.
      } finally {
        this._initPromise = null;
      }
    })();

    return this._initPromise;
  }

  private static isFormatEnabled(key: string): boolean {
    const value = SettingsService.getRemoteSetting(key, 'true').trim().toLowerCase();
    return value !== 'false' && value !== '0' && value !== 'no' && value !== 'off';
  }

  public static isAdMobEnabled(): boolean {
    return this.isFormatEnabled('admob_enabled');
  }

  public static isBannerEnabled(): boolean {
    return this.isAdMobEnabled() && this.isFormatEnabled('admob_banner_enabled');
  }

  public static isInterstitialEnabled(): boolean {
    return this.isAdMobEnabled() && this.isFormatEnabled('admob_interstitial_enabled');
  }

  public static isInspectorEnabled(): boolean {
    const value = SettingsService.getRemoteSetting('admob_inspector_enabled', 'false').trim().toLowerCase();
    return ['true', '1', 'yes', 'on'].includes(value);
  }

  public static async openAdInspector(): Promise<void> {
    await this.init();
    if (!this.isInitialized()) throw new Error('AdMob has not initialized.');
    await mobileAds().openAdInspector();
  }

  public static isMetaEnabled(): boolean {
    const v = SettingsService.getRemoteSetting('meta_enabled', 'false').trim().toLowerCase();
    return v === 'true' || v === '1' || v === 'yes';
  }

  public static isInMobiEnabled(): boolean {
    const v = SettingsService.getRemoteSetting('inmobi_enabled', 'false').trim().toLowerCase();
    return v === 'true' || v === '1' || v === 'yes';
  }

  public static getAdMediationConfig() {
    return {
      mode: SettingsService.getRemoteSetting('ad_mediation_mode', 'BIDDING'),
      priority: SettingsService.getRemoteSetting('ad_network_priority', 'admob,meta,inmobi')
        .split(',').map(s => s.trim()).filter(Boolean),
      admob: this.isAdMobEnabled(),
      meta: this.isMetaEnabled(),
      inmobi: this.isInMobiEnabled(),
    };
  }

  public static async reportAdEvent(event: { providerCode: string; eventType: string; campaignId?: number; contentId?: number; revenuePaise?: number; metadata?: any; dedupKey?: string; }) {
    try {
      await ApiClient.postApi('ads/events', {
        provider_code: event.providerCode,
        event_type: event.eventType,
        campaign_id: event.campaignId,
        content_id: event.contentId,
        revenue_paise: event.revenuePaise,
        dedup_key: event.dedupKey,
        metadata: event.metadata ? JSON.stringify(event.metadata) : undefined,
      });
    } catch {}
  }

  /**
   * Test mode is active in local dev builds (__DEV__) or if explicitly
   * enabled via the remote setting `admob_test_mode=true`.
   */
  public static isTestMode(): boolean {
    if (typeof __DEV__ !== 'undefined' && __DEV__) return true;
    const testSetting = SettingsService.getRemoteSetting('admob_test_mode', 'false')
      .trim()
      .toLowerCase();
    return testSetting === 'true' || testSetting === '1' || testSetting === 'yes';
  }

  private static isValidAdUnitId(id: string): boolean {
    return /^ca-app-pub-\d{16}\/\d{10}$/.test(id.trim());
  }

  public static getBannerAdUnitId(adaptive = false): string {
    if (this.isTestMode()) return adaptive ? TestIds.ADAPTIVE_BANNER : TestIds.BANNER;
    const remoteId = SettingsService.getRemoteSetting('admob_banner_id', '').trim();
    if (this.isValidAdUnitId(remoteId) && remoteId !== this.LEGACY_PARTNER_BANNER_ID) {
      return remoteId;
    }
    return this.PROD_BANNER_ID;
  }

  public static getInterstitialAdUnitId(): string {
    if (this.isTestMode()) return TestIds.INTERSTITIAL;
    const remoteId = SettingsService.getRemoteSetting('admob_interstitial_id', '').trim();
    const bannerId = this.getBannerAdUnitId();

    // Reject legacy and current banner units in the interstitial slot.
    if (
      this.isValidAdUnitId(remoteId) &&
      remoteId !== this.PROD_BANNER_ID &&
      remoteId !== this.LEGACY_BANNER_ID &&
      remoteId !== this.LEGACY_PARTNER_BANNER_ID &&
      remoteId !== bannerId
    ) {
      return remoteId;
    }
    return this.PROD_INTERSTITIAL_ID;
  }

  public static getRewardedAdUnitId(): string {
    if (this.isTestMode()) return TestIds.REWARDED;
    const remoteId = SettingsService.getRemoteSetting('admob_rewarded_id', '').trim();
    const bannerId = this.getBannerAdUnitId();

    // Guard against passing a Banner or Interstitial Ad Unit ID to RewardedAd
    if (
      this.isValidAdUnitId(remoteId) &&
      remoteId !== this.PROD_BANNER_ID &&
      remoteId !== bannerId &&
      remoteId !== this.PROD_INTERSTITIAL_ID
    ) {
      return remoteId;
    }
    return '';
  }

  private static clearInterstitial(): void {
    this._disposeInterstitial?.();
    this._disposeInterstitial = null;
    this._interstitialAd = null;
    this._interstitialLoading = false;
  }

  public static preloadInterstitial(overrideId?: string): void {
    if (!this.isInterstitialEnabled()) return;
    if (!this._initialized) {
      this.init().catch(() => {});
      return;
    }
    if (this._isShowingInterstitial) return;
    const adUnitId = overrideId || this.getInterstitialAdUnitId();
    if (this._interstitialUnitId !== adUnitId) {
      this.clearInterstitial();
      this._interstitialRetries = 0;
    }
    if (this._interstitialAd?.loaded || this._interstitialLoading) return;
    this._interstitialUnitId = adUnitId;
    this._interstitialLoading = true;

    try {
      console.log(`[AdMobService] Preloading interstitial ad with ID: ${adUnitId}`);
      const interstitial = InterstitialAd.createForAdRequest(adUnitId, {
        requestNonPersonalizedAdsOnly: false,
      });

      const unsubscribeLoaded = interstitial.addAdEventListener(AdEventType.LOADED, () => {
        console.log(`[AdMobService] Interstitial ad loaded and ready (${adUnitId}).`);
        this._interstitialAd = interstitial;
        this._interstitialLoading = false;
        this._interstitialRetries = 0;

        this._interstitialLoadedListeners.forEach((cb) => {
          try {
            cb();
          } catch {}
        });
        this._interstitialLoadedListeners.clear();
      });

      const unsubscribeClosed = interstitial.addAdEventListener(AdEventType.CLOSED, () => {
        console.log('[AdMobService] Interstitial ad closed.');
        this.clearInterstitial();
      });

      const unsubscribeError = interstitial.addAdEventListener(AdEventType.ERROR, (err) => {
        console.warn(`[AdMobService] Interstitial load error (${adUnitId}):`, err);
        this.clearInterstitial();

        // Notify any waiting caller so UI navigation is never blocked
        this._interstitialLoadedListeners.forEach((cb) => {
          try {
            cb();
          } catch {}
        });
        this._interstitialLoadedListeners.clear();

        // Retry live production ad with capped exponential backoff (no TestIds fallback in prod)
        const delay = Math.min(60000, 10000 * Math.pow(2, Math.min(this._interstitialRetries, 3)));
        this._interstitialRetries++;
        setTimeout(() => this.preloadInterstitial(), delay);
      });

      this._disposeInterstitial = () => {
        unsubscribeLoaded();
        unsubscribeClosed();
        unsubscribeError();
      };
      interstitial.load();
    } catch (e) {
      this.clearInterstitial();
      console.warn('[AdMobService] Interstitial preload exception:', e);
    }
  }

  private static displayLoadedInterstitial(proceed: () => void, placement: string): void {
    if (!this.isInterstitialEnabled() || !this._interstitialAd?.loaded ||
      this._interstitialUnitId !== this.getInterstitialAdUnitId()) {
      proceed();
      this.preloadInterstitial();
      return;
    }

    console.log(`[AdMobService] Showing interstitial ad (placement: "${placement}")`);
    this._isShowingInterstitial = true;
    const testAd = this._interstitialUnitId === TestIds.INTERSTITIAL;
    const unImpression = this._interstitialAd.addAdEventListener(AdEventType.IMPRESSION, () => {
      if (!testAd) {
        void this.reportAdEvent({ providerCode: 'admob', eventType: 'IMPRESSION', metadata: { placement, format: 'interstitial' } });
      }
    });

    let finished = false;
    const finishOnce = () => {
      if (!finished) {
        finished = true;
        this._isShowingInterstitial = false;
        unClosed();
        unError();
        unImpression();
        this.clearInterstitial();
        proceed();
        setTimeout(() => this.preloadInterstitial(), 3000);
      }
    };

    const unClosed = this._interstitialAd.addAdEventListener(AdEventType.CLOSED, finishOnce);
    const unError = this._interstitialAd.addAdEventListener(AdEventType.ERROR, (err) => {
      console.warn('[AdMobService] Error while displaying interstitial:', err);
      finishOnce();
    });

    this._interstitialAd.show().catch((err) => {
      console.warn('[AdMobService] Error showing interstitial:', err);
      finishOnce();
    });
  }

  public static showInterstitial(onClosed?: () => void, placement: string = 'general'): void {
    let called = false;
    const proceed = () => {
      if (!called) {
        called = true;
        if (onClosed) {
          onClosed();
        }
      }
    };

    if (!this.isInterstitialEnabled()) {
      proceed();
      return;
    }

    if (this._isShowingInterstitial) {
      proceed();
      return;
    }

    if (this._interstitialAd?.loaded && this._interstitialUnitId === this.getInterstitialAdUnitId()) {
      this.displayLoadedInterstitial(proceed, placement);
      return;
    }

    // Start loading if not already loading, and wait briefly (up to 2.5s) so fast taps after launch still show the ad
    this.preloadInterstitial();

    if (this._interstitialLoading) {
      const timeout = setTimeout(() => {
        this._interstitialLoadedListeners.delete(onLoadedOrFailed);
        console.log(`[AdMobService] Interstitial wait timed out (${placement}), proceeding.`);
        proceed();
      }, 2500);

      const onLoadedOrFailed = () => {
        clearTimeout(timeout);
        this._interstitialLoadedListeners.delete(onLoadedOrFailed);
        if (this._interstitialAd && this._interstitialAd.loaded && !this._isShowingInterstitial) {
          this.displayLoadedInterstitial(proceed, placement);
        } else {
          proceed();
        }
      };

      this._interstitialLoadedListeners.add(onLoadedOrFailed);
      return;
    }

    proceed();
  }

  public static showRewarded(
    onRewarded: (reward: any) => void,
    onDismiss?: () => void,
    overrideId?: string
  ): void {
    if (!this.isAdMobEnabled()) {
      if (onDismiss) onDismiss();
      return;
    }

    const adUnitId = overrideId || this.getRewardedAdUnitId();
    if (!adUnitId) {
      // No distinct Rewarded Ad Unit configured; fallback to Interstitial
      this.showInterstitial(() => {
        onRewarded({ type: 'reward', amount: 1 });
        if (onDismiss) onDismiss();
      }, 'rewarded_fallback');
      return;
    }

    try {
      const rewarded = RewardedAd.createForAdRequest(adUnitId, {
        requestNonPersonalizedAdsOnly: false,
      });

      const unLoaded = rewarded.addAdEventListener(RewardedAdEventType.LOADED, () => {
        rewarded.show().catch((err) => {
          console.warn('[AdMobService] Error showing rewarded ad:', err);
          if (onDismiss) onDismiss();
        });
      });

      const unEarned = rewarded.addAdEventListener(RewardedAdEventType.EARNED_REWARD, (reward) => {
        onRewarded(reward);
      });

      const unClosed = rewarded.addAdEventListener(AdEventType.CLOSED, () => {
        unLoaded();
        unEarned();
        unClosed();
        unError();
        if (onDismiss) onDismiss();
      });

      const unError = rewarded.addAdEventListener(AdEventType.ERROR, (err) => {
        console.warn(`[AdMobService] Rewarded ad error (${adUnitId}):`, err);
        unLoaded();
        unEarned();
        unClosed();
        unError();
        if (this.isTestMode() && adUnitId !== TestIds.REWARDED) {
          console.log('[AdMobService] Test mode: trying Google Test Rewarded ad...');
          this.showRewarded(onRewarded, onDismiss, TestIds.REWARDED);
          return;
        }
        if (onDismiss) onDismiss();
      });

      rewarded.load();
    } catch (err) {
      console.warn('[AdMobService] Rewarded ad exception:', err);
      if (onDismiss) onDismiss();
    }
  }
}
