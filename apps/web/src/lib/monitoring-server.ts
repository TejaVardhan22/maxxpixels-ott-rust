/** Sends only a normalized server event; no exception text, user or request data. */
export async function captureServerException(
  _err: unknown,
  context?: { tags?: Record<string, string> },
): Promise<void> {
  if (process.env.NEW_RELIC_LOGS_ENABLED?.trim().toLowerCase() !== 'true') return;
  const key = process.env.NEW_RELIC_LICENSE_KEY?.trim();
  if (!key) return;
  const region = (process.env.NEW_RELIC_REGION || 'US').trim().toUpperCase();
  if (region !== 'US' && region !== 'EU') return;
  const endpoint = region === 'EU' ? 'https://log-api.eu.newrelic.com/log/v1' : 'https://log-api.newrelic.com/log/v1';
  const mechanism = context?.tags?.mechanism;
  try {
    const response = await fetch(endpoint, {
      method: 'POST', redirect: 'error', signal: AbortSignal.timeout(3000),
      headers: { 'Content-Type': 'application/json', 'Api-Key': key },
      body: JSON.stringify({ timestamp: Date.now(), message: 'MaxxPixels WEB server reported ERROR', app: 'WEB', level: 'ERROR', 'service.name': 'maxx-web-server', mechanism: mechanism === 'uncaughtException' || mechanism === 'unhandledRejection' ? mechanism : 'server' }),
    });
    if (!response.ok) console.warn('New Relic web server log delivery failed:', response.status);
  } catch { console.warn('New Relic web server log delivery failed'); }
}
