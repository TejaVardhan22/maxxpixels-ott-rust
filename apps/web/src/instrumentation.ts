export async function register() {
  if (process.env.NEXT_RUNTIME !== 'nodejs') return;

  const g = globalThis as typeof globalThis & { __maxxMonitoringServerRegistered?: boolean };
  if (g.__maxxMonitoringServerRegistered) return;
  g.__maxxMonitoringServerRegistered = true;

  const { captureServerException } = await import('@/lib/monitoring-server');

  process.on('unhandledRejection', (reason) => {
    void captureServerException(reason, { tags: { mechanism: 'unhandledRejection' } });
  });

  process.on('uncaughtExceptionMonitor', (err) => {
    void captureServerException(err, { tags: { mechanism: 'uncaughtException' } });
  });
}
