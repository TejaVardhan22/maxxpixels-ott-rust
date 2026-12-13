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
    .mockResolvedValueOnce(reply(200, { user: { id: 42 }, accessToken: 'new-access', refreshToken: 'new-refresh' }))
    .mockResolvedValueOnce(reply(401, { code: 'REFRESH_REJECTED' }));
  let acceptNewToken = true;
  globalThis.fetch = async (url, options) => {
    const path = String(url);
    if (path.endsWith('/auth/refresh')) {
      expect(options?.headers).not.toHaveProperty('Authorization');
      return refresh();
    }
    if (path.endsWith('/payments/my-subscription')) return reply(200, { data: [] });
    const headers = options?.headers as Record<string, string> | undefined;
    if (acceptNewToken && headers?.Authorization === 'Bearer new-access') return reply(200, { data: [] });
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

    acceptNewToken = false;
    await expect(ApiClient.getApi('auth/profile')).rejects.toMatchObject({ isSessionExpired: true });
    expect(AuthService.isLoggedIn).toBe(false);
    expect(Keychain.resetGenericPassword).toHaveBeenCalledTimes(1);
  } finally {
    globalThis.fetch = originalFetch;
  }
});
