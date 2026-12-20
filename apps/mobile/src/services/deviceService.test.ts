import { ApiClient } from './apiClient';
import { listActiveDevices, revokeDevice } from './deviceService';

jest.mock('react-native-device-info', () => ({}));

afterEach(() => jest.restoreAllMocks());

it('lists only active devices for the authenticated account', async () => {
  const active = { deviceId: 'phone-1', deviceName: 'Phone', isActive: true };
  const get = jest.spyOn(ApiClient, 'getApi').mockResolvedValue([
    active,
    { deviceId: 'old-tablet', isActive: false },
    { isActive: true },
  ]);

  await expect(listActiveDevices()).resolves.toEqual([active]);
  expect(get).toHaveBeenCalledWith('devices');
});

it('signs out only the selected device using its encoded ID', async () => {
  const remove = jest.spyOn(ApiClient, 'deleteApi').mockResolvedValue({ status: 'ok' });

  await revokeDevice('browser device?1');

  expect(remove).toHaveBeenCalledTimes(1);
  expect(remove).toHaveBeenCalledWith('devices/browser%20device%3F1');
});
