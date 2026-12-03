import * as Sentry from '@sentry/browser';
import { getUserToken } from '@ott/shared';

let initialized = false;

export function initWebSentry(): boolean {
  if (typeof window === 'undefined') return false;
  if (initialized) return true;

  const dsn = (process.env.NEXT_PUBLIC_SENTRY_DSN || '').trim();
  if (!dsn) return false;

  Sentry.init({
    dsn,
    environment:
      (process.env.NEXT_PUBLIC_SENTRY_ENVIRONMENT || '').trim() ||
      process.env.NODE_ENV ||
      'development',
    release: 'maxx-web@0.1.0',
    integrations: [Sentry.browserTracingIntegration()],
    tracesSampleRate: 0.1,
    ignoreErrors: [
      'ResizeObserver loop limit exceeded',
      'ResizeObserver loop completed with undelivered notifications',
      'AbortError',
      'Non-Error promise rejection captured',
    ],
  });

  initialized = true;
  return true;
}

export function captureWebException(
  error: unknown,
  context?: {
    tags?: Record<string, string>;
    extra?: Record<string, unknown>;
  },
): void {
  if (typeof window !== 'undefined') {
    const rawPath = String(context?.extra?.path || window.location.pathname || '');
    if (!rawPath.includes('logs/client-error')) {
      const token = getUserToken();
      const errMsg = error instanceof Error ? error.message : String(error || 'Web error');
      const errStack = error instanceof Error ? error.stack || '' : '';
      const statusCode =
        typeof (error as { status?: unknown })?.status === 'number'
          ? (error as { status: number }).status
          : Number(context?.extra?.status || 0);
      void fetch('/api/v1/logs/client-error', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: token.startsWith('Bearer ') ? token : `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({
          app: 'WEB',
          level: 'ERROR',
          method: typeof context?.extra?.method === 'string' ? context.extra.method : undefined,
          path: rawPath,
          statusCode: Number.isFinite(statusCode) ? statusCode : 0,
          message: errMsg,
          rawError: errMsg,
          stackTrace: errStack,
          extra: { ...(context?.tags ? { tags: context.tags } : {}), ...(context?.extra || {}) },
        }),
      }).catch(() => {});
    }
  }
  if (!initWebSentry()) return;
  Sentry.withScope((scope) => {
    if (context?.tags) {
      for (const [k, v] of Object.entries(context.tags)) {
        scope.setTag(k, v);
      }
    }
    if (context?.extra) {
      for (const [k, v] of Object.entries(context.extra)) {
        scope.setExtra(k, v);
      }
    }
    Sentry.captureException(error);
  });
}

export function setWebSentryUser(
  user: { id?: string | number; email?: string; username?: string } | null,
): void {
  if (!initWebSentry()) return;
  if (!user || !user.id) {
    Sentry.setUser(null);
    return;
  }
  Sentry.setUser({
    id: String(user.id),
    email: user.email || undefined,
    username: user.username || undefined,
  });
}
