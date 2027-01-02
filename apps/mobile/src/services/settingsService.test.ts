import AsyncStorage from '@react-native-async-storage/async-storage';
import { ApiClient } from './apiClient';
import { SettingsService } from './settingsService';

jest.mock('@react-native-async-storage/async-storage', () => ({ __esModule: true, default: { getItem: jest.fn() } }));
jest.mock('./apiClient', () => ({ ApiClient: { getApi: jest.fn() } }));

it('loads public ad controls anonymously even when local storage fails, preferring canonical settings', async () => {
  jest.mocked(AsyncStorage.getItem).mockRejectedValue(new Error('local storage unavailable'));
  jest.mocked(ApiClient.getApi).mockResolvedValue({ data: {
    ADMOB_BANNER_ID: 'legacy', admob_banner_id: 'canonical', ADMOB_ENABLED: 'false', admob_banner_enabled: false,
  } });
  await SettingsService.init();
  expect(ApiClient.getApi).toHaveBeenCalledWith('settings/public', { anonymous: true, timeoutMs: 8000 });
  expect(SettingsService.getRemoteSetting('admob_banner_id')).toBe('canonical');
  expect(SettingsService.getRemoteSetting('admob_enabled')).toBe('false');
  expect(SettingsService.getRemoteSetting('admob_banner_enabled')).toBe('false');
});
