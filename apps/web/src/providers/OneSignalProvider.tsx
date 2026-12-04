'use client';

import { useCallback, useEffect, useRef } from 'react';
import { getMessaging, getToken, isSupported, onMessage } from 'firebase/messaging';
import { getUserToken, postJson } from '@ott/shared';
import { getFirebaseApp } from '@/lib/firebase';
import { getStoredUser, useStoredUser } from '@/lib/auth';
import { detectWebDeviceInfo, getWebDeviceId } from '@/lib/device';

async function registerToken(token: string): Promise<void> {
  const user = getStoredUser();
  if (!user?.id) throw new Error('Sign in before enabling browser notifications.');

  const info = detectWebDeviceInfo();
  await postJson('update_device_token', {
    user_id: user.id,
    device_id: getWebDeviceId(user.id),
    device_name: info.deviceName,
    device_brand: info.deviceBrand,
    device_model: info.deviceModel,
    device_type: info.deviceType,
    platform: info.platform,
    browser_name: info.browserName,
    browser_version: info.browserVersion,
    os_name: info.osName,
    os_version: info.osVersion,
    app_version: info.appVersion,
    app_source: info.appSource,
    user_agent: info.userAgent,
    is_tablet: info.isTablet,
    device_token: token,
  });
}

export async function enableWebPushNotifications(): Promise<boolean> {
  if (typeof window === 'undefined' || !('serviceWorker' in navigator)) return false;
  if (!(await isSupported())) throw new Error('This browser does not support Firebase push notifications.');

  const permission = await Notification.requestPermission();
  if (permission !== 'granted') return false;

  const vapidKey = process.env.NEXT_PUBLIC_FIREBASE_VAPID_KEY;
  if (!vapidKey) throw new Error('Firebase web push is not configured. Add NEXT_PUBLIC_FIREBASE_VAPID_KEY.');

  const registration = await navigator.serviceWorker.register('/firebase-messaging-sw.js', { scope: '/' });
  const app = getFirebaseApp();
  if (!app) return false;
  const token = await getToken(getMessaging(app), {
    vapidKey,
    serviceWorkerRegistration: registration,
  });
  if (!token) throw new Error('Firebase did not return a browser notification token.');
  await registerToken(token);
  return true;
}

/** Kept under the existing provider name to avoid changing application composition. */
export function OneSignalProvider() {
  const { user, isLoggedIn } = useStoredUser();
  const registeredUserRef = useRef<string | null>(null);

  useEffect(() => {
    if (!isLoggedIn || !user?.id) {
      registeredUserRef.current = null;
      return;
    }
    const uidKey = String(user.id);
    if (registeredUserRef.current === uidKey) return;
    const token = getUserToken() || user.auth_token;
    if (!token) return;

    const sessionKey = `maxxpixels.device-reg.${uidKey}`;
    try {
      if (typeof window !== 'undefined' && window.sessionStorage.getItem(sessionKey) === '1') {
        registeredUserRef.current = uidKey;
        return;
      }
    } catch {}

    registeredUserRef.current = uidKey;
    const info = detectWebDeviceInfo();
    const deviceId = getWebDeviceId(user.id);
    fetch('/api/v1/devices/register', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        deviceId,
        deviceName: info.deviceName,
        deviceBrand: info.deviceBrand,
        deviceModel: info.deviceModel,
        deviceType: info.deviceType,
        platform: info.platform,
        browserName: info.browserName,
        browserVersion: info.browserVersion,
        osName: info.osName,
        osVersion: info.osVersion,
        appVersion: info.appVersion,
        appSource: info.appSource,
        userAgent: info.userAgent,
        isTablet: info.isTablet,
      }),
    })
      .then(async (res) => {
        if (res.ok && typeof window !== 'undefined') {
          try {
            window.sessionStorage.setItem(sessionKey, '1');
          } catch {}
        } else if (res.status === 403 && typeof window !== 'undefined') {
          try {
            const payload = await res.json();
            if (payload?.code === 'DEVICE_LIMIT_REACHED') {
              window.dispatchEvent(new CustomEvent('ott:device-limit-reached', { detail: payload }));
            }
          } catch {}
        }
      })
      .catch(() => {
        registeredUserRef.current = null;
      });
  }, [isLoggedIn, user?.id, user?.auth_token]);

  const showForegroundNotification = useCallback((payload: { notification?: { title?: string; body?: string; image?: string }; data?: Record<string, string> }) => {
    if (Notification.permission !== 'granted') return;
    const notification = new Notification(payload.notification?.title || 'MaxxPixels', {
      body: payload.notification?.body,
      icon: payload.notification?.image || '/favicon.ico',
      data: payload.data,
    });
    notification.onclick = () => {
      window.focus();
      const link = payload.data?.link || payload.data?.url || '/notifications';
      window.location.assign(link.startsWith('/') && !link.startsWith('//') && !/[\\\x00-\x20\x7f]/.test(link) ? link : '/notifications');
    };
  }, []);

  useEffect(() => {
    if (!isLoggedIn || Notification.permission !== 'granted') return;
    let unsubscribe: (() => void) | undefined;
    isSupported().then((supported) => {
      const app = getFirebaseApp();
      if (supported && app) unsubscribe = onMessage(getMessaging(app), showForegroundNotification);
    });
    return () => unsubscribe?.();
  }, [isLoggedIn, showForegroundNotification]);

  return null;
}
