import { ApiClient } from './apiClient';

jest.mock('../core/config', () => ({ AppConfig: { apiBaseUrl: 'https://api.example.test' } }));

const originalFetch = globalThis.fetch;
const mockFetch = jest.fn();

beforeEach(() => {
  globalThis.fetch = mockFetch;
  ApiClient.setAuthTokenGetter(() => 'current-account');
  ApiClient.setErrorReporter(jest.fn());
});

afterEach(() => {
  globalThis.fetch = originalFetch;
  mockFetch.mockReset();
  jest.useRealTimers();
});

it('shares overlapping subscription reads for the same credentials', async () => {
  mockFetch.mockResolvedValue({ ok: true, status: 200, text: async () => '{"data":{"active":true}}' });

  const first = ApiClient.getApi('payments/my-subscription');
  const second = ApiClient.getApi('/payments/my-subscription', { userToken: 'current-account' });
  const otherAccount = ApiClient.getApi('payments/my-subscription', { userToken: 'other-account' });

  expect(first).toBe(second);
  expect(otherAccount).not.toBe(first);
  await expect(first).resolves.toEqual({ active: true });
  await otherAccount;
  await ApiClient.getApi('payments/my-subscription');
  expect(mockFetch).toHaveBeenCalledTimes(3);
});

it('keeps HTTP status and error payload available to callers', async () => {
  mockFetch.mockResolvedValue({
    ok: false,
    status: 409,
    text: async () => '{"code":"DEVICE_LIMIT_REACHED"}',
  });

  await expect(ApiClient.postApi('auth/verify-otp', {})).rejects.toMatchObject({
    status: 409,
    payload: { code: 'DEVICE_LIMIT_REACHED' },
  });
});

it('leaves authentication off public reads in a signed-in session', async () => {
  mockFetch.mockResolvedValue({ ok: true, status: 200, text: async () => '{}' });

  await ApiClient.getApi('home/intro-video', { anonymous: true });

  expect(mockFetch.mock.calls[0][1].headers).not.toHaveProperty('Authorization');
});

it('times out while reading the response body', async () => {
  jest.useFakeTimers();
  const report = jest.fn();
  ApiClient.setErrorReporter(report);
  mockFetch.mockImplementation((_url, { signal }) => Promise.resolve({
    ok: true,
    status: 200,
    text: () => new Promise((_resolve, reject) => {
      signal.addEventListener('abort', () => reject(new Error('Aborted')));
    }),
  }));

  const checked = expect(ApiClient.getApi('profiles', { timeoutMs: 500 })).rejects.toThrow('Request timed out');
  await Promise.resolve();
  jest.advanceTimersByTime(500);
  await checked;
  expect(report).toHaveBeenCalledWith(expect.any(Error), expect.objectContaining({
    action: 'API_TIMEOUT',
    extra: expect.objectContaining({ path: 'profiles', phase: 'body', timeoutMs: 500 }),
  }));
});
