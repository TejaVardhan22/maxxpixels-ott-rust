const TECHNICAL_PATTERNS = [
  'sqlstate',
  'sql:',
  'sql ',
  'pq:',
  'gorm',
  'postgres',
  'pgx',
  'redis',
  'dial tcp',
  'connection refused',
  'econnrefused',
  'unexpected eof',
  'panic',
  'runtime error',
  'nil pointer',
  'goroutine',
  'stack trace',
  'bunny',
  'razorpay',
  'firebase',
  'fcm',
  'smtp',
  'jwt_secret',
  'secret_key',
  'client_secret',
  'signing method',
  'password_hash',
  'password=',
  'dsn=',
  '127.0.0.1',
  'localhost:',
  'maxxpixels-',
  '/opt/',
  '/var/',
  'unmarshal',
  'strconv',
  'invalid syntax',
  'no rows',
  'record not found',
  'duplicate key',
  'foreign key',
  'violates',
  'relation "',
  'column "',
  'syntax error',
  'context deadline',
  'i/o timeout',
  'bad gateway',
  'internal server error',
  'nginx',
  'cloudflare',
  'typeerror',
  'referenceerror',
  'syntaxerror',
  'unexpected token',
  '<!doctype',
  '<html',
  'golang',
];

const NETWORK_PATTERNS = [
  'failed to fetch',
  'networkerror',
  'network error',
  'load failed',
  'network request failed',
  'request timed out',
  'timeout',
  'aborted',
];

export function sanitizeUserFacingError(
  rawMessage: unknown,
  status?: number,
  referenceId?: string,
): string {
  const raw = typeof rawMessage === 'string' ? rawMessage.trim() : '';
  const lower = raw.toLowerCase();
  const refSuffix = referenceId ? ` (Ref: ${referenceId})` : '';

  if (NETWORK_PATTERNS.some((p) => lower.includes(p)) || status === 408) {
    return 'Unable to connect right now. Please check your internet connection and try again.';
  }

  if (typeof status === 'number' && status >= 500) {
    return `Something went wrong on our end. Please try again shortly.${refSuffix}`;
  }

  if (!raw || TECHNICAL_PATTERNS.some((p) => lower.includes(p))) {
    if (status === 401) return 'Please sign in to continue.';
    if (status === 403) return "You don't have permission to perform this action.";
    if (status === 404) return 'The requested item could not be found.';
    if (status === 409) return 'This action conflicts with existing data. Please refresh and try again.';
    if (status === 429) return 'Too many requests right now. Please wait a moment and try again.';
    return `Unable to complete your request right now. Please try again.${refSuffix}`;
  }

  return raw;
}
