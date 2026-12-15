'use client';

import { useState } from 'react';
import { type Channel, getChannelUrl, resolveImageUrl } from '@ott/shared';
import { Play, Radio } from 'lucide-react';
import Link from 'next/link';

export function isKannadaLiveChannel({ languageCode: code }: Channel) {
  return /^(kn|kan|kannada)([-_]|$)/i.test(code?.trim() ?? '');
}

function ChannelArtwork({ channel }: { channel: Channel }) {
  const [failed, setFailed] = useState<string[]>([]);
  const poster = channel.posterUrl ? resolveImageUrl(channel.posterUrl) : undefined;
  const logo = channel.logoUrl ? resolveImageUrl(channel.logoUrl) : undefined;
  const image = [poster, logo].find(url => url && !failed.includes(url));
  return (
    <div className="relative flex aspect-video items-center justify-center overflow-hidden bg-[#1B1B1B]">
      {image ? (
        <img src={image} alt="" loading="lazy" onError={() => setFailed(previous => [...previous, image])}
          className={`h-full w-full ${image === poster ? 'object-cover' : 'object-contain p-6'}`} />
      ) : <Radio size={32} className="text-primary-light" />}
      {channel.isLive && (
        <span className="absolute right-2.5 top-2.5 rounded bg-red-700 px-2 py-1 text-xs font-bold text-white">LIVE</span>
      )}
      {channel.isLive && (
        <span className="absolute bottom-2.5 left-2.5 grid h-10 w-10 place-items-center rounded-full bg-black/70 text-white">
          <Play size={17} fill="currentColor" />
        </span>
      )}
    </div>
  );
}

export type LiveChannelSection = 'kannada' | 'all-indian';

export function LiveChannelCard({ channel, section, rail = false }: {
  channel: Channel;
  section: LiveChannelSection;
  rail?: boolean;
}) {
  return (
    <Link
      href={`${getChannelUrl(channel)}?section=${section}`}
      aria-label={channel.isLive ? `Watch ${channel.name} live` : channel.name}
      className={`group block overflow-hidden rounded-xl border border-white/10 bg-white/[0.04] hover:border-primary/60 ${rail ? 'w-[184px] sm:w-[220px]' : ''}`}
    >
      <ChannelArtwork channel={channel} />
      <div className="px-3 py-2.5">
        <p className="truncate font-semibold text-white">{channel.name}</p>
        <p className="mt-1 text-xs text-white/65">{channel.isLive ? (channel.requiresSubscription ? 'Subscription required' : 'On air') : 'Off air'}</p>
      </div>
    </Link>
  );
}
