import { OttApiError } from '@ott/shared';

export type PlaybackAccessAction = 'subscribe' | 'rent';

export function playbackAccessAction(code: unknown): PlaybackAccessAction | undefined {
  if (code === 'SUBSCRIPTION_REQUIRED') return 'subscribe';
  if (code === 'TVOD_RENTAL_REQUIRED') return 'rent';
}

export function playbackErrorAction(error: unknown): PlaybackAccessAction | undefined {
  if (!(error instanceof OttApiError) || error.status !== 403) return;
  const body = error.body as { code?: unknown } | undefined;
  return playbackAccessAction(body?.code);
}
