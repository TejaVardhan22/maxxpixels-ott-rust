'use client';

import { useEffect } from 'react';
import { setApiErrorReporter } from '@ott/shared';
import { captureWebException } from '@/lib/monitoring';

export function MonitoringProvider() {

  useEffect(() => {
    setApiErrorReporter((err, ctx) => {
      captureWebException(err, {
        tags: {
          source: 'web-api',
          kind: ctx.kind,
          method: ctx.method,
          ...(ctx.status ? { status: String(ctx.status) } : {}),
        },
        extra: {
          path: ctx.path,
          ...(ctx.responseBody !== undefined ? { responseBody: ctx.responseBody } : {}),
        },
      });
    });
    const onError = (event: ErrorEvent) => captureWebException(event.error || new Error('Window error'));
    const onRejection = (event: PromiseRejectionEvent) => captureWebException(event.reason);
    window.addEventListener('error', onError);
    window.addEventListener('unhandledrejection', onRejection);
    return () => {
      window.removeEventListener('error', onError);
      window.removeEventListener('unhandledrejection', onRejection);
      setApiErrorReporter(null);
    };
  }, []);

  return null;
}
