import { VastService } from './vastService';
import { parseAdQueue, vastProviderCode } from './adPlayback';

const primary = 'https://ads.maxxpixels.com/vast';
const fallback = 'https://ads.inmobi.com/vast';
const vast = '<VAST><Ad><InLine><Creatives><Creative><Linear><Duration>00:00:15</Duration><TrackingEvents><Tracking event="firstQuartile">https://example.com/q1</Tracking></TrackingEvents><MediaFiles><MediaFile type="video/mp4">https://example.com/ad.mp4</MediaFile></MediaFiles></Linear></Creative></Creatives></InLine></Ad></VAST>';

afterEach(() => { jest.restoreAllMocks(); jest.useRealTimers(); });

test('one break tries InMobi only after primary no fill', async () => {
  const request = jest.spyOn(globalThis, 'fetch')
    .mockResolvedValueOnce({ ok: true, text: async () => '<VAST/>' } as Response)
    .mockResolvedValueOnce({ ok: true, text: async () => vast } as Response);
  const queue = parseAdQueue({ pre_roll: [{ tag_url: primary, vast_tag_urls: [primary, fallback] }] }, url => url);
  expect(queue).toHaveLength(1);
  const selected = await VastService.resolveFirstAvailable([queue[0].tagUrl!, ...queue[0].tagUrls!], jest.fn());
  expect(request.mock.calls.map(call => call[0])).toEqual([primary, fallback]);
  expect(vastProviderCode(selected?.tagUrl)).toBe('INMOBI');
  expect(selected?.ad.mediaUrl).toBe('https://example.com/ad.mp4');
  expect(selected?.ad.skipOffsetSeconds).toBeNull();
  expect(selected?.ad.trackingEvents.firstQuartile).toEqual(['https://example.com/q1']);
});

test('successful primary does not request fallback', async () => {
  const request = jest.spyOn(globalThis, 'fetch').mockResolvedValue({ ok: true, text: async () => vast } as Response);
  expect((await VastService.resolveFirstAvailable([primary, fallback], jest.fn()))?.tagUrl).toBe(primary);
  expect(request).toHaveBeenCalledTimes(1);
});

test('timed out primary is abandoned and fallback is tried', async () => {
  jest.useFakeTimers();
  jest.spyOn(globalThis, 'fetch')
    .mockImplementationOnce(() => new Promise(() => {}))
    .mockResolvedValueOnce({ ok: true, text: async () => vast } as Response);
  const failed = jest.fn();
  const pending = VastService.resolveFirstAvailable([primary, fallback], failed);
  await jest.advanceTimersByTimeAsync(8000);
  expect((await pending)?.tagUrl).toBe(fallback);
  expect(failed).toHaveBeenCalledWith(primary);
});
