import { getUserToken } from '@ott/shared';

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
}
