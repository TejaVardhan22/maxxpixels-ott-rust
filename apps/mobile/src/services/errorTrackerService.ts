import { Platform } from 'react-native';
import { AppConfig } from '../core/config';
import { AuthService } from './authService';
import {
  generateSentryEventId,
  parseStackFrames,
  sendSentryEnvelope,
  SentryBreadcrumb,
} from './sentryTransport';

export interface ErrorContext {
  screen?: string;
  action?: string;
  userId?: number | string;
  extra?: Record<string, any>;
}

const MAX_BREADCRUMBS = 30;

class ErrorTrackerService {
  private initialized = false;
  private breadcrumbs: SentryBreadcrumb[] = [];
  private currentScreen: string | undefined;

  public setCurrentScreen(screenName?: string) {
    if (!screenName || screenName === this.currentScreen) return;
    this.currentScreen = screenName;
    this.breadcrumbs.push({
      timestamp: Date.now() / 1000,
      category: 'navigation',
      message: `Navigated to ${screenName}`,
      level: 'info',
      data: { screen: screenName },
    });
    if (this.breadcrumbs.length > MAX_BREADCRUMBS) {
      this.breadcrumbs.shift();
    }
  }

  public init() {
    if (this.initialized) return;
    this.initialized = true;

    const g = globalThis as any;
    // 1. Global JS Exception Handler
    const defaultHandler = g.ErrorUtils?.getGlobalHandler?.();
    if (g.ErrorUtils) {
      g.ErrorUtils.setGlobalHandler((error: any, isFatal?: boolean) => {
        this.recordError(error, {
          action: isFatal ? 'FATAL_GLOBAL_ERROR' : 'NON_FATAL_GLOBAL_ERROR',
        });
        if (defaultHandler) {
          defaultHandler(error, isFatal);
        }
      });
    }

    // 2. Global Unhandled Promise Rejection Handler
    if (typeof g.addEventListener === 'function') {
      g.addEventListener('unhandledrejection', (event: any) => {
        const reason = event?.reason || event;
        this.recordError(reason, { action: 'UNHANDLED_PROMISE_REJECTION' });
      });
    }

    console.log('[ErrorTracker] Initialized Mobile Error Monitoring Pipeline.');
  }

  public setDsn(dsn: string) {
    AppConfig.setCustomSentryDsn(dsn);
  }

  public recordError(error: any, context?: ErrorContext) {
    const errorMsg = error instanceof Error ? error.message : String(error || 'Unknown Error');
    const errorType = error instanceof Error ? error.name || 'Error' : 'Error';
    const stack = error instanceof Error ? error.stack : undefined;
    const userId = context?.userId || AuthService.user?.id || 'guest';
    const timestamp = new Date().toISOString();

    const report = {
      timestamp,
      userId,
      message: errorMsg,
      stack,
      screen: context?.screen,
      action: context?.action,
      extra: context?.extra,
    };

    const activeScreen = context?.screen || this.currentScreen;
    if (__DEV__) {
      console.warn('🔴 [MOBILE ERROR TRACKER]', JSON.stringify(report, null, 2));
    } else {
      try {
        console.error('[PROD ERROR REPORT]', JSON.stringify(report));
      } catch (e) {}
    }

    const reqPath = String(context?.extra?.path || activeScreen || '');
    if (!reqPath.includes('logs/client-error')) {
      const baseUrl = AppConfig.apiBaseUrl.replace(/\/+$/, '');
      const token = AuthService.authToken;
      void fetch(`${baseUrl}/logs/client-error`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: token.startsWith('Bearer ') ? token : `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({
          app: 'MOBILE',
          level: 'ERROR',
          method: typeof context?.extra?.method === 'string' ? context.extra.method : undefined,
          path: reqPath,
          statusCode: Number(context?.extra?.status || 0) || 0,
          userEmail: AuthService.user?.email || undefined,
          message: errorMsg,
          rawError: errorMsg,
          stackTrace: stack || '',
          extra: { screen: activeScreen, action: context?.action, ...(context?.extra || {}) },
        }),
      }).catch(() => {});
    }

    const dsn = AppConfig.sentryDsn;
    if (dsn) {
      const frames = parseStackFrames(stack);
      const isFatal = context?.action === 'FATAL_GLOBAL_ERROR';
      const tags: Record<string, string> = {
        os: Platform.OS,
        os_version: String(Platform.Version),
      };
      if (activeScreen) tags.screen = activeScreen;
      if (context?.action) tags.action = context.action;

      void sendSentryEnvelope(dsn, {
        event_id: generateSentryEventId(),
        timestamp: Date.now() / 1000,
        platform: 'javascript',
        level: isFatal ? 'fatal' : 'error',
        environment: AppConfig.sentryEnvironment,
        release: `MaxxPixelsMobile@${AppConfig.appVersion}`,
        exception: {
          values: [
            {
              type: errorType,
              value: errorMsg,
              ...(frames.length > 0 ? { stacktrace: { frames } } : {}),
            },
          ],
        },
        user: {
          id: String(userId),
          email: AuthService.user?.email || undefined,
        },
        tags,
        extra: context?.extra,
        breadcrumbs: this.breadcrumbs.length > 0 ? { values: [...this.breadcrumbs] } : undefined,
      });
    }
  }

  public captureMessage(
    message: string,
    level: 'info' | 'warning' | 'error' = 'error',
    context?: ErrorContext,
  ) {
    const dsn = AppConfig.sentryDsn;
    if (!dsn) return;
    const userId = context?.userId || AuthService.user?.id || 'guest';
    const activeScreen = context?.screen || this.currentScreen;
    const tags: Record<string, string> = {
      os: Platform.OS,
      os_version: String(Platform.Version),
    };
    if (activeScreen) tags.screen = activeScreen;
    if (context?.action) tags.action = context.action;

    void sendSentryEnvelope(dsn, {
      event_id: generateSentryEventId(),
      timestamp: Date.now() / 1000,
      platform: 'javascript',
      level,
      environment: AppConfig.sentryEnvironment,
      release: `MaxxPixelsMobile@${AppConfig.appVersion}`,
      message: { formatted: message },
      user: {
        id: String(userId),
        email: AuthService.user?.email || undefined,
      },
      tags,
      extra: context?.extra,
      breadcrumbs: this.breadcrumbs.length > 0 ? { values: [...this.breadcrumbs] } : undefined,
    });
  }

  public logEvent(eventName: string, params?: Record<string, any>) {
    const userId = AuthService.user?.id || 'guest';
    const payload = {
      eventName,
      userId,
      timestamp: new Date().toISOString(),
      ...params,
    };

    this.breadcrumbs.push({
      timestamp: Date.now() / 1000,
      category: 'rum.event',
      message: eventName,
      level: 'info',
      data: params,
    });
    if (this.breadcrumbs.length > MAX_BREADCRUMBS) {
      this.breadcrumbs.shift();
    }

    if (__DEV__) {
      console.log('📊 [MOBILE RUM EVENT]', payload);
    }
  }
}

export const ErrorTracker = new ErrorTrackerService();
