import mobileAds, { AdEventType, InterstitialAd, TestIds } from 'react-native-google-mobile-ads';
import { AdMobService } from './adMobService';
import { SettingsService } from './settingsService';
import { ApiClient } from './apiClient';

jest.mock('react-native-google-mobile-ads', () => ({
  __esModule: true,
  default: jest.fn(),
  InterstitialAd: { createForAdRequest: jest.fn() },
  TestIds: { BANNER: 'test-banner', ADAPTIVE_BANNER: 'test-adaptive', INTERSTITIAL: 'test-interstitial' },
  AdEventType: { LOADED: 'loaded', CLOSED: 'closed', ERROR: 'error', IMPRESSION: 'impression' },
  MaxAdContentRating: { PG: 'PG' },
}));
jest.mock('./settingsService', () => ({
  SettingsService: { init: jest.fn(), getRemoteSetting: jest.fn(), onRemoteSettingsChanged: jest.fn() },
}));
jest.mock('./apiClient', () => ({ ApiClient: { postApi: jest.fn() } }));

test('uses test units for both formats, discards a stale interstitial, and only reports SDK impressions', async () => {
  const runtime = globalThis as typeof globalThis & { __DEV__: boolean };
  const savedDev = runtime.__DEV__;
  runtime.__DEV__ = false;
  jest.useFakeTimers();
  const settings: Record<string, string> = { admob_test_mode: 'true' };
  jest.mocked(SettingsService.getRemoteSetting).mockImplementation((key, fallback = '') => settings[key] ?? fallback);
  const initialize = jest.fn().mockRejectedValueOnce(new Error('SDK not ready')).mockRejectedValueOnce(new Error('SDK not ready')).mockResolvedValue([]);
  jest.mocked(mobileAds).mockReturnValue({ initialize, setRequestConfiguration: jest.fn() } as never);

  const ads: { loaded: boolean; show: jest.Mock; emit: (event: string) => void }[] = [];
  jest.mocked(InterstitialAd.createForAdRequest).mockImplementation(() => {
    const listeners = new Map<string, Set<() => void>>();
    const ad = {
      loaded: false,
      load: jest.fn(),
      show: jest.fn().mockResolvedValue(undefined),
      addAdEventListener: (event: string, handler: () => void) => {
        const callbacks = listeners.get(event) ?? new Set();
        callbacks.add(handler);
        listeners.set(event, callbacks);
        return () => callbacks.delete(handler);
      },
      emit: (event: string) => {
        if (event === 'loaded') ad.loaded = true;
        [...(listeners.get(event) ?? [])].forEach(handler => handler());
      },
    };
    ads.push(ad);
    return ad as never;
  });

  try {
    await AdMobService.init();
    expect(AdMobService.isInitialized()).toBe(false);
    expect(ads).toHaveLength(0);
    await AdMobService.init();
    expect(AdMobService.getBannerAdUnitId()).toBe(TestIds.BANNER);
    expect(AdMobService.getBannerAdUnitId(true)).toBe(TestIds.ADAPTIVE_BANNER);
    expect(InterstitialAd.createForAdRequest).toHaveBeenLastCalledWith(TestIds.INTERSTITIAL, expect.anything());
    ads[0].emit(AdEventType.LOADED);

    settings.admob_test_mode = 'false';
    settings.admob_banner_id = 'ca-app-pub-2191993313473081/7343539365';
    settings.admob_interstitial_id = 'ca-app-pub-2191993313473081/8776873716';
    expect(AdMobService.getBannerAdUnitId()).toBe('ca-app-pub-2191993313473081/9642555174');
    jest.mocked(SettingsService.onRemoteSettingsChanged).mock.calls[0][0]();
    expect(InterstitialAd.createForAdRequest).toHaveBeenLastCalledWith(AdMobService.PROD_INTERSTITIAL_ID, expect.anything());
    ads[1].emit(AdEventType.LOADED);
    const onClosed = jest.fn();
    AdMobService.showInterstitial(onClosed, 'content_exit');
    expect(ads[0].show).not.toHaveBeenCalled();
    expect(ads[1].show).toHaveBeenCalledTimes(1);
    expect(ApiClient.postApi).not.toHaveBeenCalled();
    ads[1].emit(AdEventType.IMPRESSION);
    expect(ApiClient.postApi).toHaveBeenCalledWith('ads/events', expect.objectContaining({ event_type: 'IMPRESSION' }));
    ads[1].emit(AdEventType.CLOSED);
    expect(onClosed).toHaveBeenCalledTimes(1);

    settings.admob_interstitial_enabled = 'false';
    settings.admob_inspector_enabled = 'true';
    jest.mocked(SettingsService.onRemoteSettingsChanged).mock.calls[0][0]();
    const disabledTransition = jest.fn();
    AdMobService.showInterstitial(disabledTransition);
    expect(disabledTransition).toHaveBeenCalledTimes(1);
    expect(ads).toHaveLength(2);
    expect(AdMobService.isBannerEnabled()).toBe(true);
    expect(AdMobService.isInspectorEnabled()).toBe(true);
    settings.admob_banner_enabled = 'false';
    expect(AdMobService.isBannerEnabled()).toBe(false);
  } finally {
    runtime.__DEV__ = savedDev;
    jest.clearAllTimers();
    jest.useRealTimers();
  }
});
