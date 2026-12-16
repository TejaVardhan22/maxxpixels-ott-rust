import * as Keychain from 'react-native-keychain';
import { ApiClient } from './apiClient';
import { AuthService } from './authService';

jest.mock('react-native-keychain', () => ({
  ACCESSIBLE: {},
  getGenericPassword: jest.fn(async () => ({
    password: JSON.stringify({
      user: { id: 42, fullName: 'Test User' },
      authToken: 'first-access',
      refreshToken: 'first-refresh',
    }),
  })),
  setGenericPassword: jest.fn(async () => true),
  resetGenericPassword: jest.fn(async () => true),
}));
jest.mock('./deviceService', () => ({ registerCurrentDevice: jest.fn(async () => {}) }));
jest.mock('./pushNotificationService', () => ({ setupPushNotifications: jest.fn(async () => {}) }));
jest.mock('../core/config', () => ({
  AppConfig: { apiBaseUrl: 'https://api.example.test', normalizeMediaUrl: (value: string) => value },
}));

it('recovers from a temporary refresh failure and clears credentials after confirmed rejection', async () => {
  const originalFetch = globalThis.fetch;
  const reply = (status: number, payload: object) => ({
    ok: status < 400, status, text: async () => JSON.stringify(payload),
  }) as Response;
  const refresh = jest.fn()
    .mockResolvedValueOnce(reply(503, { code: 'AUTH_UNAVAILABLE' }))
    .mockResolvedValueOnce(reply(200, {
      user: { id: 42 },
      data: { accessToken: 'new-access', refreshToken: 'new-refresh' },
    }))
    .mockResolvedValueOnce(reply(200, {
      data: { user: { id: 42 }, accessToken: 'latest-access', refreshToken: 'latest-refresh' },
    }))
    .mockResolvedValueOnce(reply(401, { code: 'REFRESH_REJECTED' }));
  const expectedRefreshTokens = ['first-refresh', 'first-refresh', 'new-refresh', 'latest-refresh'];
  let acceptedToken = 'new-access';
  globalThis.fetch = async (url, options) => {
    const path = String(url);
    if (path.endsWith('/auth/refresh')) {
      expect(options?.headers).not.toHaveProperty('Authorization');
      expect(JSON.parse(String(options?.body))).toEqual({ refreshToken: expectedRefreshTokens.shift() });
      return refresh();
    }
    if (path.endsWith('/payments/my-subscription')) return reply(200, { data: [] });
    const headers = options?.headers as Record<string, string> | undefined;
    if (headers?.Authorization === `Bearer ${acceptedToken}`) return reply(200, { data: [] });
    return reply(401, { code: 'UNAUTHORIZED' });
  };
  try {
    await AuthService.init();
    await expect(ApiClient.getApi('auth/profile')).rejects.toMatchObject({ status: 503 });
    expect(AuthService.isLoggedIn).toBe(true);
    expect(Keychain.resetGenericPassword).not.toHaveBeenCalled();

    await expect(ApiClient.getApi('auth/profile')).resolves.toEqual([]);
    expect(AuthService.refreshToken).toBe('new-refresh');
    expect(AuthService.user?.fullName).toBe('Test User');
    expect(JSON.parse(jest.mocked(Keychain.setGenericPassword).mock.lastCall![1]).refreshToken).toBe('new-refresh');

    acceptedToken = 'latest-access';
    await expect(ApiClient.getApi('auth/profile')).resolves.toEqual([]);
    expect(AuthService.refreshToken).toBe('latest-refresh');
    expect(Keychain.resetGenericPassword).not.toHaveBeenCalled();

    acceptedToken = '';
    await expect(ApiClient.getApi('auth/profile')).rejects.toMatchObject({ isSessionExpired: true });
    expect(AuthService.isLoggedIn).toBe(false);
    expect(Keychain.resetGenericPassword).toHaveBeenCalledTimes(1);
    expect(expectedRefreshTokens).toHaveLength(0);
  } finally {
    globalThis.fetch = originalFetch;
  }
});
