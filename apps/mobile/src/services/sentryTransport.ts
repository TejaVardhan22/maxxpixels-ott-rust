export interface ParsedSentryDsn {
  protocol: string;
  publicKey: string;
  host: string;
  pathPrefix: string;
  projectId: string;
  envelopeUrl: string;
}

export interface SentryBreadcrumb {
  timestamp: number;
  category: string;
  message: string;
  level?: 'info' | 'warning' | 'error';
  data?: Record<string, any>;
}

export interface SentryEventPayload {
  event_id: string;
  timestamp: number;
  platform: 'javascript';
  level: 'fatal' | 'error' | 'warning' | 'info' | 'debug';
  environment?: string;
  release?: string;
  message?: { formatted: string };
  exception?: {
    values: Array<{
      type: string;
      value: string;
      stacktrace?: {
        frames: Array<{
          filename: string;
          function?: string;
          lineno?: number;
          colno?: number;
          in_app?: boolean;
        }>;
      };
    }>;
  };
  user?: {
    id?: string;
    email?: string;
    username?: string;
  };
  tags?: Record<string, string>;
  extra?: Record<string, any>;
  breadcrumbs?: { values: SentryBreadcrumb[] };
}

let windowStartMs = 0;
let sentInWindow = 0;
const MAX_EVENTS_PER_MINUTE = 20;

export function generateSentryEventId(): string {
  const hex = '0123456789abcdef';
  let out = '';
  for (let i = 0; i < 32; i++) {
    out += hex[Math.floor(Math.random() * 16)];
  }
  return out;
}

export function parseSentryDsn(rawDsn: string): ParsedSentryDsn | null {
  try {
    const clean = rawDsn.trim();
    if (!clean) return null;
    const match = clean.match(/^(https?):\/\/([^@/?#]+)@([^/?#]+)(\/.*)?\/(\d+)(?:[?#].*)?$/i);
    if (!match) return null;
    const protocol = match[1].toLowerCase();
    const publicKey = match[2].split(':')[0];
    const host = match[3];
    const pathPrefix = (match[4] || '').replace(/\/+$/, '');
    const projectId = match[5];
    const envelopeUrl = `${protocol}://${host}${pathPrefix}/api/${projectId}/envelope/`;
    return { protocol, publicKey, host, pathPrefix, projectId, envelopeUrl };
  } catch {
    return null;
  }
}

export function parseStackFrames(stack?: string) {
  if (!stack) return [];
  const lines = stack.split('\n').map((l) => l.trim()).filter(Boolean);
  const frames: Array<{
    filename: string;
    function?: string;
    lineno?: number;
    colno?: number;
    in_app: boolean;
  }> = [];

  for (const line of lines) {
    // Match V8/Chrome/Hermes: "at fn (file:line:col)" or "at file:line:col" or "fn@file:line:col"
    let fn = '<anonymous>';
    let loc = '';
    const v8Match = line.match(/^at\s+(?:(.+?)\s+\((.+)\)|(.+))$/);
    if (v8Match) {
      if (v8Match[2]) {
        fn = v8Match[1];
        loc = v8Match[2];
      } else if (v8Match[3]) {
        loc = v8Match[3];
      }
    } else {
      const hermesMatch = line.match(/^([^@]*)@(.+)$/);
      if (hermesMatch) {
        fn = hermesMatch[1] || '<anonymous>';
        loc = hermesMatch[2];
      }
    }
    if (!loc) continue;

    const lineColMatch = loc.match(/^(.*?):(\d+):(\d+)$/);
    if (lineColMatch) {
      frames.push({
        filename: lineColMatch[1],
        function: fn,
        lineno: Number(lineColMatch[2]),
        colno: Number(lineColMatch[3]),
        in_app: !lineColMatch[1].includes('node_modules'),
      });
    } else {
      frames.push({
        filename: loc,
        function: fn,
        in_app: !loc.includes('node_modules'),
      });
    }
  }

  // Sentry expects oldest call frame first, innermost frame last.
  return frames.reverse();
}

export async function sendSentryEnvelope(dsn: string, event: SentryEventPayload): Promise<boolean> {
  const parsed = parseSentryDsn(dsn);
  if (!parsed) return false;

  const now = Date.now();
  if (now - windowStartMs > 60_000) {
    windowStartMs = now;
    sentInWindow = 0;
  }
  if (sentInWindow >= MAX_EVENTS_PER_MINUTE) {
    return false;
  }
  sentInWindow += 1;

  try {
    const header = JSON.stringify({
      event_id: event.event_id,
      sent_at: new Date().toISOString(),
      dsn: dsn.trim(),
      sdk: { name: 'maxx.mobile.sentry', version: '1.0.37' },
    });
    const itemHeader = JSON.stringify({ type: 'event' });
    const itemPayload = JSON.stringify(event);
    const body = `${header}\n${itemHeader}\n${itemPayload}\n`;

    const res = await fetch(parsed.envelopeUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-sentry-envelope',
        'X-Sentry-Auth': `Sentry sentry_version=7, sentry_client=maxx.mobile.sentry/1.0.37, sentry_key=${parsed.publicKey}`,
      },
      body,
    });
    return res.ok;
  } catch {
    return false;
  }
}
