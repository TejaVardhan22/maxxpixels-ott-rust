import { BannerAdSize } from 'react-native-google-mobile-ads';

export function isAdaptiveBanner(size: BannerAdSize): boolean {
  return size === BannerAdSize.ANCHORED_ADAPTIVE_BANNER || size === BannerAdSize.LARGE_ANCHORED_ADAPTIVE_BANNER || size === BannerAdSize.INLINE_ADAPTIVE_BANNER;
}

export function bannerRetryPlan(size: BannerAdSize, width: number, attempt: number, reason: string): { size: BannerAdSize; delayMs: number } | null {
  const code = reason.toLowerCase().replace(/^google_mobile_ads\//, '');
  // Retrying a bad app/ad-unit configuration cannot produce a fill.
  if (['invalid-request', 'invalid-argument', 'invalid-ad-string', 'app-id-missing'].includes(code)) return null;
  const noFill = ['no-fill', 'mediation-no-fill', 'mediation-invalid-ad-size'].includes(code);
  // Keep the real production unit, but allow a standard 320x50 creative when
  // an adaptive format is unavailable. Never request a size wider than the slot.
  const nextSize = noFill && width >= 320 && isAdaptiveBanner(size) ? BannerAdSize.BANNER : size;
  return { size: nextSize, delayMs: Math.min(120_000, (noFill ? 60_000 : 30_000) * 2 ** Math.min(attempt, 2)) };
}
