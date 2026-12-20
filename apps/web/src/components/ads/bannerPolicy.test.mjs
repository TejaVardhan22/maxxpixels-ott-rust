import { test } from 'node:test';
import assert from 'node:assert/strict';
import { resolveBannerSlot, shouldReportBanner } from './bannerPolicy.ts';

test('placement-specific numeric slot takes precedence', () => {
  assert.equal(resolveBannerSlot(' 1234567890 ', '0987654321'), '1234567890');
});
test('invalid placement falls back to configured numeric slot', () => {
  assert.equal(resolveBannerSlot('home-banner', '0987654321'), '0987654321');
});
test('missing or invalid IDs disable the placement', () => {
  assert.equal(resolveBannerSlot(), undefined);
  assert.equal(resolveBannerSlot('1234', 'ad-slot'), undefined);
});
test('only filled, visible units not yet reported count as impressions', () => {
  assert.equal(shouldReportBanner('filled', true, false), true);
  for (const status of [null, 'unfilled', 'unfill-optimized', 'done']) {
    assert.equal(shouldReportBanner(status, true, false), false);
  }
  assert.equal(shouldReportBanner('filled', false, false), false);
  assert.equal(shouldReportBanner('filled', true, true), false);
});
