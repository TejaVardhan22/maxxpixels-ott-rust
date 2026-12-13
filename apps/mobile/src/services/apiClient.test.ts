import { ApiClient } from './apiClient';

jest.mock('../core/config', () => ({ AppConfig: { apiBaseUrl: 'https://api.example.test' } }));

const originalFetch = globalThis.fetch;
const mockFetch = jest.fn();

beforeEach(() => {
  globalThis.fetch = mockFetch;
  ApiClient.setAuthTokenGetter(() => 'current-account');
  ApiClient.setErrorReporter(jest.fn());
  ApiClient.setSessionRefresher(async () => 'unavailable');
  ApiClient.setUnauthorizedHandler(jest.fn());
});

it('keeps the session when refresh is temporarily unavailable', async () => {
  const signOut = jest.fn();
  ApiClient.setUnauthorizedHandler(signOut);
  mockFetch.mockResolvedValue({ ok: false, status: 401, text: async () => '{"code":"UNAUTHORIZED"}' });

  await expect(ApiClient.getApi('profiles')).rejects.toMatchObject({ status: 503 });
  expect(signOut).not.toHaveBeenCalled();
});

it('clears the session after the server rejects its refresh token', async () => {
  const signOut = jest.fn();
  ApiClient.setUnauthorizedHandler(signOut);
  ApiClient.setSessionRefresher(async () => 'rejected');
  mockFetch.mockResolvedValue({ ok: false, status: 401, text: async () => '{"code":"UNAUTHORIZED"}' });

  await expect(ApiClient.getApi('auth/profile')).rejects.toMatchObject({ status: 401, isSessionExpired: true });
  expect(signOut).toHaveBeenCalledTimes(1);
});

it('retries a stale 401 with credentials already refreshed for the same sign-in', async () => {
  let token = 'old-token';
  const refresh = jest.fn();
  ApiClient.setAuthTokenGetter(() => token, () => 1);
  ApiClient.setSessionRefresher(refresh);
  mockFetch
    .mockImplementationOnce(async () => {
      token = 'new-token';
      return { ok: false, status: 401, text: async () => '{}' };
    })
    .mockResolvedValueOnce({ ok: true, status: 200, text: async () => '{"data":[]}' });

  await expect(ApiClient.getApi('auth/profile')).resolves.toEqual([]);
  expect(mockFetch.mock.calls[1][1].headers.Authorization).toBe('Bearer new-token');
  expect(refresh).not.toHaveBeenCalled();
});

it('never retries a previous sign-in’s request using a different session', async () => {
  let token = 'old-token';
  let version = 1;
  ApiClient.setAuthTokenGetter(() => token, () => version);
  const signOut = jest.fn();
  ApiClient.setUnauthorizedHandler(signOut);
  mockFetch.mockImplementationOnce(async () => {
    token = 'other-user-token';
    version++;
    return { ok: false, status: 401, text: async () => '{"code":"SESSION_REVOKED"}' };
  });

  await expect(ApiClient.putApi('profile', { fullName: 'Old user' })).rejects.toMatchObject({ status: 401 });
  expect(mockFetch).toHaveBeenCalledTimes(1);
  expect(signOut).not.toHaveBeenCalled();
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
