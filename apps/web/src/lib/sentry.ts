import * as Sentry from '@sentry/browser';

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
