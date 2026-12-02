'use client';

import { useEffect } from 'react';
import { setApiErrorReporter } from '@ott/shared';
import { useStoredUser } from '@/lib/auth';
import { captureWebException, initWebSentry, setWebSentryUser } from '@/lib/sentry';

export function SentryProvider() {
  const { user, isReady } = useStoredUser();

  useEffect(() => {
    initWebSentry();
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
    return () => {
      setApiErrorReporter(null);
    };
  }, []);

  useEffect(() => {
    if (!isReady) return;
    if (user?.id) {
      setWebSentryUser({
        id: user.id,
        email: user.email || undefined,
        username: user.full_name || undefined,
      });
    } else {
      setWebSentryUser(null);
    }
  }, [isReady, user?.id, user?.email, user?.full_name]);

  return null;
}
