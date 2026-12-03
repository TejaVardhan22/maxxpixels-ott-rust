import { UAParser } from 'ua-parser-js';

export const WEB_APP_VERSION = 'web-0.1.0';
export const WEB_DEVICE_ID_KEY = 'maxxpixels.web-device-id';

export interface WebDeviceInfo {
  deviceName: string;
  deviceBrand: string;
  deviceModel: string;
  deviceType: string;
  platform: string;
  browserName: string;
  browserVersion: string;
  osName: string;
  osVersion: string;
  appVersion: string;
  appSource: string;
  userAgent: string;
  isTablet: boolean;
}

export function getWebDeviceId(fallbackUserId?: number | string): string {
  if (typeof window === 'undefined') {
    return fallbackUserId ? `web-${fallbackUserId}` : 'web-ssr';
  }
  try {
    const existing = window.localStorage.getItem(WEB_DEVICE_ID_KEY);
    if (existing) return existing;
    const generated =
      typeof window.crypto?.randomUUID === 'function'
        ? `web-${window.crypto.randomUUID()}`
        : `web-${Date.now()}-${Math.floor(Math.random() * 1000000)}`;
    window.localStorage.setItem(WEB_DEVICE_ID_KEY, generated);
    return generated;
  } catch {
    return fallbackUserId ? `web-${fallbackUserId}` : `web-${Date.now()}`;
  }
}

export function detectWebDeviceInfo(): WebDeviceInfo {
  if (typeof navigator === 'undefined') {
    return {
      deviceName: 'Web Browser',
      deviceBrand: '',
      deviceModel: 'Desktop Web',
      deviceType: 'WEB',
      platform: 'WEB',
      browserName: '',
      browserVersion: '',
      osName: '',
      osVersion: '',
      appVersion: WEB_APP_VERSION,
      appSource: 'WEB',
      userAgent: '',
      isTablet: false,
    };
  }

  const ua = navigator.userAgent || '';
  const parsed = new UAParser(ua).getResult();
  const browserName = parsed.browser.name || 'Web Browser';
  const browserVersion = parsed.browser.version || '';
  const osName = parsed.os.name || 'Desktop';
  const osVersion = parsed.os.version || '';
  const deviceBrand = parsed.device.vendor || '';
  const rawType = (parsed.device.type || '').toLowerCase();
  const isTablet = rawType === 'tablet';

  let deviceType = 'DESKTOP';
  if (rawType === 'smarttv') deviceType = 'TV';
  else if (isTablet) deviceType = 'TABLET';
  else if (rawType === 'mobile' || rawType === 'wearable') deviceType = 'MOBILE';

  const deviceModel =
    parsed.device.model ||
    (deviceBrand ? `${deviceBrand} ${osName}`.trim() : `${browserName} (${osName})`);

  const osDisplay = osVersion ? `${osName} ${osVersion}` : osName;
  const deviceName =
    parsed.device.model && deviceBrand && !parsed.device.model.toLowerCase().startsWith(deviceBrand.toLowerCase())
      ? `${browserName} on ${deviceBrand} ${parsed.device.model}`
      : parsed.device.model
      ? `${browserName} on ${parsed.device.model}`
      : `${browserName} on ${osDisplay}`;

  return {
    deviceName,
    deviceBrand,
    deviceModel,
    deviceType,
    platform: 'WEB',
    browserName,
    browserVersion,
    osName,
    osVersion,
    appVersion: WEB_APP_VERSION,
    appSource: 'WEB',
    userAgent: ua,
    isTablet,
  };
}
