import { test, expect } from '@playwright/test';
import { GoogleIMAService } from '../src/components/player/ads/services/GoogleIMAService';

const primary = 'https://ads.maxxpixels.com/vast';
const fallback = 'https://ads.inmobi.com/vast';

function mockIma() {
  const requests: string[] = [];
  const loaders: MockLoader[] = [];
  const managers: MockManager[] = [];
  class MockEmitter {
    handlers = new Map<string, (event: any) => void>();
    addEventListener(name: string, fn: (event: any) => void) { this.handlers.set(name, fn); }
    emit(name: string, event: any = {}) { this.handlers.get(name)?.(event); }
    destroy() {}
  }
  class MockLoader extends MockEmitter {
    constructor() { super(); loaders.push(this); }
    requestAds(request: { adTagUrl: string }) { requests.push(request.adTagUrl); }
    fail(code = 303) { this.emit('error', { getError: () => ({ getErrorCode: () => code }) }); }
    load() {
      const manager = new MockManager();
      managers.push(manager);
      this.emit('loadedManager', { getAdsManager: () => manager });
      return manager;
    }
  }
  class MockManager extends MockEmitter {
    init() {}
    start() {}
  }
  const eventTypes = Object.fromEntries([
    'CONTENT_PAUSE_REQUESTED', 'CONTENT_RESUME_REQUESTED', 'LOADED', 'STARTED',
    'IMPRESSION', 'PAUSED', 'RESUMED', 'FIRST_QUARTILE', 'MIDPOINT',
    'THIRD_QUARTILE', 'COMPLETE', 'SKIPPED', 'CLICK', 'ALL_ADS_COMPLETED',
  ].map(name => [name, name]));
  Object.defineProperty(globalThis, 'window', { configurable: true, value: { google: { ima: {
    AdDisplayContainer: class { initialize() {} destroy() {} },
    AdsLoader: MockLoader,
    AdsRequest: class {},
    AdsManagerLoadedEvent: { Type: { ADS_MANAGER_LOADED: 'loadedManager' } },
    AdErrorEvent: { Type: { AD_ERROR: 'error' } },
    AdEvent: { Type: eventTypes },
    ViewMode: { NORMAL: 'normal' },
  } } } });
  return { requests, loaders, managers };
}

test('web VAST waterfall attributes impressions to InMobi, not failed primary', async () => {
  const mock = mockIma();
  const service = new GoogleIMAService();
  const events: string[] = [];
  service.on('AD_IMPRESSION', e => events.push(e.providerCode!));
  service.on('AD_ERROR', () => events.push('ERROR'));
  try {
    await service.initialize({} as HTMLElement, {} as HTMLVideoElement);
    service.requestAds({ adTagUrl: primary, adTagUrls: [primary, fallback] });
    mock.loaders[0].fail();
    expect(mock.requests).toEqual([primary, fallback]);
    mock.loaders[0].fail(); // stale callback must not cancel fallback
    const ad = mock.loaders[1].load();
    ad.emit('LOADED', { getAd: () => ({}) });
    expect(events).toEqual([]);
    ad.emit('IMPRESSION', { getAd: () => ({}) });
    expect(events).toEqual(['INMOBI']);
  } finally { service.destroy(); Reflect.deleteProperty(globalThis, 'window'); }
});

test('web waterfall does not retry after an impression; failed ads resume content', async () => {
  const mock = mockIma();
  const service = new GoogleIMAService();
  const events: string[] = [];
  service.on('AD_ERROR', () => events.push('ERROR'));
  try {
    await service.initialize({} as HTMLElement, {} as HTMLVideoElement);
    service.requestAds({ adTagUrl: primary, adTagUrls: [primary, fallback] });
    const manager = mock.loaders[0].load();
    manager.emit('IMPRESSION', { getAd: () => ({}) });
    manager.emit('error', { getError: () => ({ getErrorCode: () => 405 }) });
    expect(mock.requests).toEqual([primary]);
    expect(events).toEqual(['ERROR']);
  } finally { service.destroy(); Reflect.deleteProperty(globalThis, 'window'); }
});
