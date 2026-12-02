export async function register() {
  if (process.env.NEXT_RUNTIME !== 'nodejs') return;

  const g = globalThis as typeof globalThis & { __maxxSentryServerRegistered?: boolean };
  if (g.__maxxSentryServerRegistered) return;
  g.__maxxSentryServerRegistered = true;

  const { captureServerException } = await import('@/lib/sentry-server');

  process.on('unhandledRejection', (reason) => {
    void captureServerException(reason, { tags: { mechanism: 'unhandledRejection' } });
  });

  process.on('uncaughtExceptionMonitor', (err) => {
    void captureServerException(err, { tags: { mechanism: 'uncaughtException' } });
  });
}
