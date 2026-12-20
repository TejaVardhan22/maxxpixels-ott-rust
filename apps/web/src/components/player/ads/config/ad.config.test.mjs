import { test } from 'node:test';
import assert from 'node:assert/strict';
import { resolveDefaultVideoAdTag, SAMPLE_AD_TAGS } from './ad.config.ts';

test('production never uses a sample tag by default', () => {
  assert.equal(resolveDefaultVideoAdTag(undefined, false), undefined);
  assert.equal(resolveDefaultVideoAdTag('  ', false), undefined);
  assert.equal(resolveDefaultVideoAdTag('http://invalid.example/vast', false), undefined);
});

test('explicit secure production tag is preserved', () => {
  assert.equal(resolveDefaultVideoAdTag(' https://video.inmobi.com/vast?placement=123 ', false),
    'https://video.inmobi.com/vast?placement=123');
});

test('development can use Google sample inventory', () => {
  assert.equal(resolveDefaultVideoAdTag(undefined, true), SAMPLE_AD_TAGS.VMAP_STANDARD);
});
