import { BannerAdSize } from 'react-native-google-mobile-ads';
import { bannerRetryPlan } from './bannerAdRetry';
jest.mock('react-native-google-mobile-ads', () => ({ BannerAdSize: { INLINE_ADAPTIVE_BANNER: 'INLINE_ADAPTIVE_BANNER', ANCHORED_ADAPTIVE_BANNER: 'ANCHORED_ADAPTIVE_BANNER', LARGE_ANCHORED_ADAPTIVE_BANNER: 'LARGE_ANCHORED_ADAPTIVE_BANNER', BANNER: 'BANNER' } }));
test('preserves width constraints and backs off routine no-fill', () => {
  expect(bannerRetryPlan(BannerAdSize.INLINE_ADAPTIVE_BANNER, 360, 0, 'no-fill')).toEqual({ size: BannerAdSize.BANNER, delayMs: 60000 });
  expect(bannerRetryPlan(BannerAdSize.INLINE_ADAPTIVE_BANNER, 300, 0, 'mediation-no-fill')).toEqual({ size: BannerAdSize.INLINE_ADAPTIVE_BANNER, delayMs: 60000 });
  expect(bannerRetryPlan(BannerAdSize.BANNER, 360, 4, 'no-fill')?.delayMs).toBe(120000);
  expect(bannerRetryPlan(BannerAdSize.BANNER, 360, 0, 'invalid-request')).toBeNull();
});
