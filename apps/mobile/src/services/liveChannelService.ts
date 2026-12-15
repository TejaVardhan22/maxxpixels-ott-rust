import { ApiClient } from './apiClient';

export type LiveChannel = {
  id: number;
  name: string;
  logoUrl?: string;
  posterUrl?: string;
  languageCode?: string;
  isLive: boolean;
  requiresSubscription: boolean;
};

export type LiveChannelSection = 'kannada' | 'all_indian';
export type LiveTVParams = { section?: LiveChannelSection; channelId?: number };

export function isKannadaLiveChannel(channel: LiveChannel): boolean {
  return /^(kn|kan|kannada)([-_]|$)/i.test(channel.languageCode?.trim() ?? '');
}

export async function listLiveChannels(): Promise<LiveChannel[]> {
  const result = await ApiClient.getApi('live/channels');
  const channels = Array.isArray(result) ? result : result?.channels;
  if (!Array.isArray(channels)) throw new Error('Could not load live channels.');
  return channels;
}
