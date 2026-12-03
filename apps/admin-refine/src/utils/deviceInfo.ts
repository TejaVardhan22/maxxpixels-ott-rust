import { UAParser } from "ua-parser-js";
import { apiPost } from "../providers/api";

export const PORTAL_APP_VERSION = "portal-0.1.0";
export const PORTAL_DEVICE_ID_KEY = "maxxpixels.portal-device-id";

export interface PortalDeviceInfo {
  deviceId: string;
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
  appSource: "PRODUCER_DASHBOARD" | "ADMIN_PORTAL";
  userAgent: string;
  isTablet: boolean;
}

export function getPortalDeviceId(): string {
  if (typeof window === "undefined") return "portal-ssr";
  try {
    const existing = window.localStorage.getItem(PORTAL_DEVICE_ID_KEY);
    if (existing) return existing;
    const generated =
      typeof window.crypto?.randomUUID === "function"
        ? `portal-${window.crypto.randomUUID()}`
        : `portal-${Date.now()}-${Math.floor(Math.random() * 1000000)}`;
    window.localStorage.setItem(PORTAL_DEVICE_ID_KEY, generated);
    return generated;
  } catch {
    return `portal-${Date.now()}`;
  }
}

export function detectPortalDeviceInfo(
  appSource: "PRODUCER_DASHBOARD" | "ADMIN_PORTAL" = "PRODUCER_DASHBOARD",
): PortalDeviceInfo {
  const ua = typeof navigator !== "undefined" ? navigator.userAgent || "" : "";
  const parsed = new UAParser(ua).getResult();
  const browserName = parsed.browser.name || "Web Browser";
  const browserVersion = parsed.browser.version || "";
  const osName = parsed.os.name || "Desktop";
  const osVersion = parsed.os.version || "";
  const deviceBrand = parsed.device.vendor || "";
  const rawType = (parsed.device.type || "").toLowerCase();
  const isTablet = rawType === "tablet";

  let deviceType = "DESKTOP";
  if (isTablet) deviceType = "TABLET";
  else if (rawType === "mobile" || rawType === "wearable") deviceType = "MOBILE";
  else if (rawType === "smarttv") deviceType = "TV";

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
    deviceId: getPortalDeviceId(),
    deviceName,
    deviceBrand,
    deviceModel,
    deviceType,
    platform: "WEB",
    browserName,
    browserVersion,
    osName,
    osVersion,
    appVersion: PORTAL_APP_VERSION,
    appSource,
    userAgent: ua,
    isTablet,
  };
}

export async function registerPortalDevice(
  appSource: "PRODUCER_DASHBOARD" | "ADMIN_PORTAL" = "PRODUCER_DASHBOARD",
): Promise<void> {
  try {
    const info = detectPortalDeviceInfo(appSource);
    await apiPost("/devices/register", info);
  } catch {
    /* device telemetry registration must never block portal login or navigation */
  }
}
