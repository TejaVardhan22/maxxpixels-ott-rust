import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { BannerAd, BannerAdSize } from 'react-native-google-mobile-ads';
import { AdMobService } from '../services/adMobService';
import { SettingsService } from '../services/settingsService';
import { ErrorTracker } from '../services/errorTrackerService';
import { AdMobBanner } from './AdMobBanner';

jest.mock('@react-navigation/native', () => ({ useIsFocused: () => true }));
jest.mock('react-native-google-mobile-ads', () => ({
  BannerAd: () => null,
  BannerAdSize: { ANCHORED_ADAPTIVE_BANNER: 'ANCHORED_ADAPTIVE_BANNER', LARGE_ANCHORED_ADAPTIVE_BANNER: 'LARGE_ANCHORED_ADAPTIVE_BANNER', INLINE_ADAPTIVE_BANNER: 'INLINE_ADAPTIVE_BANNER', BANNER: 'BANNER' },
  TestIds: { BANNER: 'test-banner', ADAPTIVE_BANNER: 'test-adaptive' },
}));
jest.mock('../services/adMobService', () => ({ AdMobService: {
  isInitialized: jest.fn(() => true), isBannerEnabled: jest.fn(() => true), getBannerAdUnitId: jest.fn(() => 'ca-app-pub-2191993313473081/9642555174'),
  isTestMode: jest.fn(() => false), init: jest.fn(async () => {}), onReady: jest.fn(() => () => {}), reportAdEvent: jest.fn(),
} }));
jest.mock('../services/settingsService', () => ({ SettingsService: { onRemoteSettingsChanged: jest.fn(() => () => {}) } }));
jest.mock('../services/errorTrackerService', () => ({ ErrorTracker: { captureMessage: jest.fn() } }));

it('requests a measured inline banner, retries no-fill with real standard banner and only reports real impressions', async () => {
  jest.useFakeTimers();
  let renderer: ReactTestRenderer | undefined;
  try {
    await act(async () => { renderer = create(<AdMobBanner />); });
    const slot = renderer!.root.findAll(node => typeof node.props.onLayout === 'function')[0];
    await act(async () => { slot.props.onLayout({ nativeEvent: { layout: { width: 360 } } }); });
    let banner = renderer!.root.findByType(BannerAd);
    expect(banner.props.size).toBe(BannerAdSize.INLINE_ADAPTIVE_BANNER);
    expect(banner.props.width).toBe(360);
    expect(banner.props.maxHeight).toBe(90);
    expect(AdMobService.reportAdEvent).not.toHaveBeenCalled();
    const firstId = banner.props.unitId;
    await act(async () => { banner.props.onAdFailedToLoad({ reason: 'no-fill' }); });
    expect(renderer!.root.findAllByType(BannerAd)).toHaveLength(0);
    expect(ErrorTracker.captureMessage).toHaveBeenCalledWith(expect.stringContaining('no-fill'), 'warning', expect.anything());
    await act(async () => { jest.advanceTimersByTime(59_999); });
    expect(renderer!.root.findAllByType(BannerAd)).toHaveLength(0);
    await act(async () => { jest.advanceTimersByTime(1); });
    banner = renderer!.root.findByType(BannerAd);
    expect(banner.props.size).toBe(BannerAdSize.BANNER);
    expect(banner.props.unitId).toBe(firstId);
    await act(async () => { banner.props.onAdLoaded(); banner.props.onAdImpression(); });
    expect(AdMobService.reportAdEvent).toHaveBeenCalledTimes(1);
    await act(async () => { jest.mocked(AdMobService.isBannerEnabled).mockReturnValue(false); jest.mocked(SettingsService.onRemoteSettingsChanged).mock.calls[0][0](); });
    expect(renderer!.root.findAllByType(BannerAd)).toHaveLength(0);
  } finally {
    await act(async () => { renderer?.unmount(); });
    jest.clearAllTimers(); jest.useRealTimers();
  }
});
