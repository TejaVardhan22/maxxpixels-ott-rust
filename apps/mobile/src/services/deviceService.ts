import AsyncStorage from '@react-native-async-storage/async-storage';
import { Platform } from 'react-native';
import DeviceInfo from 'react-native-device-info';
import { AppConfig } from '../core/config';
import { ApiClient } from './apiClient';

export const MOBILE_DEVICE_ID_KEY = 'ott-mobile-device-id';

export interface MobileDeviceMetadata {
  deviceId: string;
  deviceName: string;
  deviceBrand: string;
  deviceModel: string;
  deviceType: string;
  platform: string;
  osName: string;
  osVersion: string;
  appVersion: string;
  appBuild: string;
  appSource: string;
  userAgent: string;
  isTablet: boolean;
  isEmulator: boolean;
}

let cachedDeviceId: string | null = null;

function formatBrandAndModel(brandRaw?: string, modelRaw?: string): { brand: string; model: string; label: string } {
  const b = (brandRaw || '').trim();
  const m = (modelRaw || '').trim();
  const prettyBrand = b ? b.charAt(0).toUpperCase() + b.slice(1) : '';

  let label = '';
  if (prettyBrand && m) {
    label = m.toLowerCase().startsWith(prettyBrand.toLowerCase()) ? m : `${prettyBrand} ${m}`;
  } else {
    label = m || prettyBrand;
  }

  return {
    brand: prettyBrand,
    model: m || prettyBrand,
    label: label || (Platform.OS === 'ios' ? 'iPhone' : 'Android Mobile'),
  };
}

export async function getPersistentDeviceId(): Promise<string> {
  if (cachedDeviceId) return cachedDeviceId;
  try {
    const stored = await AsyncStorage.getItem(MOBILE_DEVICE_ID_KEY);
    if (stored) {
      cachedDeviceId = stored;
      return stored;
    }
    let hardwareId = '';
    try {
      const uid = await DeviceInfo.getUniqueId();
      if (typeof uid === 'string' && uid.trim()) {
        hardwareId = uid.trim();
      }
    } catch {}
    const deviceId = hardwareId || `mobile-${Platform.OS}-${Date.now()}-${Math.floor(Math.random() * 1000000)}`;
    await AsyncStorage.setItem(MOBILE_DEVICE_ID_KEY, deviceId);
    cachedDeviceId = deviceId;
    return deviceId;
  } catch {
    return `mobile-${Platform.OS}-${Date.now()}`;
  }
}

export async function getMobileDeviceMetadata(): Promise<MobileDeviceMetadata> {
  const deviceId = await getPersistentDeviceId();
  const constants = (Platform.constants || {}) as Record<string, any>;
  const platformUpper = Platform.OS === 'ios' ? 'IOS' : 'ANDROID';
  const appSource = Platform.OS === 'ios' ? 'MOBILE_IOS' : 'MOBILE_ANDROID';

  let rawBrand = typeof constants.Brand === 'string' ? constants.Brand : typeof constants.Manufacturer === 'string' ? constants.Manufacturer : '';
  let rawModel = typeof constants.Model === 'string' ? constants.Model : '';
  let osName = Platform.OS === 'ios' ? 'iOS' : 'Android';
  let osVersion =
    Platform.OS === 'ios'
      ? String(constants.osVersion || Platform.Version || '')
      : typeof constants.Release === 'string' && constants.Release.trim()
      ? constants.Release.trim()
      : String(Platform.Version || '');
  let appVersion = AppConfig.appVersion;
  let appBuild = '';
  let deviceNameRaw = '';
  let rawType = '';
  let isTablet = Platform.OS === 'ios' && (constants.interfaceIdiom === 'pad' || Platform.isPad === true);
  let isEmulator = false;
  let userAgent = '';

  try {
    rawBrand = DeviceInfo.getBrand() || rawBrand;
  } catch {}
  try {
    rawModel = DeviceInfo.getModel() || rawModel;
  } catch {}
  try {
    osName = DeviceInfo.getSystemName() || osName;
  } catch {}
  try {
    osVersion = DeviceInfo.getSystemVersion() || osVersion;
  } catch {}
  try {
    appVersion = DeviceInfo.getVersion() || appVersion;
  } catch {}
  try {
    appBuild = DeviceInfo.getBuildNumber() || '';
  } catch {}
  try {
    rawType = String(DeviceInfo.getDeviceType() || '');
  } catch {}
  try {
    isTablet = DeviceInfo.isTablet();
  } catch {}
  try {
    deviceNameRaw = (await DeviceInfo.getDeviceName()) || '';
  } catch {}
  try {
    isEmulator = await DeviceInfo.isEmulator();
  } catch {}
  try {
    userAgent = (await DeviceInfo.getUserAgent()) || '';
  } catch {}

  const { brand, model, label } = formatBrandAndModel(rawBrand, rawModel);
  const typeLower = rawType.toLowerCase();
  const deviceType =
    typeLower === 'tablet' || isTablet
      ? 'TABLET'
      : typeLower === 'tv'
      ? 'TV'
      : platformUpper;

  return {
    deviceId,
    deviceName: deviceNameRaw.trim() || label,
    deviceBrand: brand,
    deviceModel: model || label,
    deviceType,
    platform: platformUpper,
    osName,
    osVersion,
    appVersion,
    appBuild,
    appSource,
    userAgent,
    isTablet,
    isEmulator,
  };
}

export async function registerCurrentDevice(authToken?: string, fcmToken?: string): Promise<void> {
  const token = authToken || ApiClient.getUserToken();
  if (!token) return;

  try {
    const meta = await getMobileDeviceMetadata();
    const payload: Record<string, any> = {
      ...meta,
      ...(fcmToken
        ? {
            fcmToken,
            deviceToken: fcmToken,
            token: fcmToken,
          }
        : {}),
    };
    await ApiClient.postApi('devices/register', payload, { userToken: token });
  } catch (err) {
    console.warn('[DeviceService] Device registration error (non-fatal):', err);
  }
}

export interface ActiveDevice {
  deviceId: string;
  deviceName?: string;
  deviceModel?: string;
  platform?: string;
  lastActiveAt?: string;
}

export async function listActiveDevices(): Promise<ActiveDevice[]> {
  const devices = await ApiClient.getApi('devices');
  if (!Array.isArray(devices)) throw new Error('Could not load signed-in devices.');
  return devices.filter(device => device?.isActive === true && typeof device.deviceId === 'string' && device.deviceId.trim());
}

export async function revokeDevice(deviceId: string): Promise<void> {
  await ApiClient.deleteApi(`devices/${encodeURIComponent(deviceId)}`);
}

export async function linkTv(rawCode: string): Promise<void> {
  const code = rawCode.toUpperCase().replace(/[^A-Z0-9]/g, '');
  if (!/^[A-HJ-NP-Z2-9]{6}$/.test(code)) throw new Error('Enter the six-character code displayed on your TV.');
  await ApiClient.postApi('auth/tv/activate', { code });
}
