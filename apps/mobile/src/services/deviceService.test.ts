import { ApiClient } from './apiClient';
import { listActiveDevices, revokeDevice, linkTv } from './deviceService';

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

it('normalizes a TV code and approves pairing using the authenticated API', async () => {
  const post = jest.spyOn(ApiClient, 'postApi').mockResolvedValue({ status: 200 });
  await linkTv('ab-cd23');
  expect(post).toHaveBeenCalledWith('auth/tv/activate', { code: 'ABCD23' });
});

it('rejects invalid codes without requesting activation', async () => {
  const post = jest.spyOn(ApiClient, 'postApi').mockResolvedValue({});
  await expect(linkTv('123')).rejects.toThrow('six-character');
  expect(post).not.toHaveBeenCalled();
});
