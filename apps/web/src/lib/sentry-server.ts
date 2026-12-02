function generateEventId(): string {
  if (typeof globalThis.crypto?.randomUUID === 'function') {
    return globalThis.crypto.randomUUID().replace(/-/g, '');
  }
  const hex = '0123456789abcdef';
  let out = '';
  for (let i = 0; i < 32; i++) {
    out += hex[Math.floor(Math.random() * 16)];
  }
  return out;
}

function parseDsn(raw: string): { publicKey: string; envelopeUrl: string } | null {
  try {
    const clean = raw.trim();
    if (!clean) return null;
    const u = new URL(clean);
    const projectId = u.pathname.replace(/^\/+|\/+$/g, '');
    const publicKey = u.username;
    if (!publicKey || !projectId) return null;
    const envelopeUrl = `${u.protocol}//${u.host}/api/${projectId}/envelope/`;
    return { publicKey, envelopeUrl };
  } catch {
    return null;
  }
}

export async function captureServerException(
  err: unknown,
  context?: { tags?: Record<string, string>; extra?: Record<string, unknown> },
): Promise<void> {
  const rawDsn =
    process.env.SENTRY_WEB_SERVER_DSN?.trim() ||
    process.env.NEXT_PUBLIC_SENTRY_DSN?.trim() ||
    '';
  const parsed = parseDsn(rawDsn);
  if (!parsed) return;

  const errorObj = err instanceof Error ? err : new Error(String(err || 'Server error'));
  const eventId = generateEventId();
  const environment =
    process.env.SENTRY_ENVIRONMENT?.trim() ||
    process.env.NEXT_PUBLIC_SENTRY_ENVIRONMENT?.trim() ||
    process.env.NODE_ENV ||
    'production';

  const header = JSON.stringify({
    event_id: eventId,
    sent_at: new Date().toISOString(),
    dsn: rawDsn,
    sdk: { name: 'maxx.web.server', version: '0.1.0' },
  });
  const itemHeader = JSON.stringify({ type: 'event' });
  const payload = JSON.stringify({
    event_id: eventId,
    timestamp: Date.now() / 1000,
    platform: 'node',
    level: 'error',
    environment,
    release: 'maxx-web@0.1.0',
    exception: {
      values: [
        {
          type: errorObj.name || 'Error',
          value: errorObj.message,
        },
      ],
    },
    tags: { runtime: 'nextjs-server', ...(context?.tags || {}) },
    extra: {
      ...(errorObj.stack ? { stack: errorObj.stack } : {}),
      ...(context?.extra || {}),
    },
  });

  try {
    await fetch(parsed.envelopeUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-sentry-envelope',
        'X-Sentry-Auth': `Sentry sentry_version=7, sentry_client=maxx.web.server/0.1.0, sentry_key=${parsed.publicKey}`,
      },
      body: `${header}\n${itemHeader}\n${payload}\n`,
    });
  } catch {
    // never crash server on telemetry failure
  }
}
