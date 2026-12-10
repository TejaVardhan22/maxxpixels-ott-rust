'use client';

import { Suspense, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { useChannels, type Channel, getChannelUrl, resolveImageUrl } from '@ott/shared';
import { EmptyState, PageHero, PageShell } from '@/components/layout/PageChrome';
import { Play, Radio } from 'lucide-react';
import Link from 'next/link';

function isKannada(code?: string) {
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

function LiveTVChannels() {
  const section = useSearchParams().get('section') === 'all-indian' ? 'all-indian' : 'kannada';
  const channelsQuery = useChannels();
  const channels = channelsQuery.data?.result?.filter(ch => isKannada(ch.languageCode) === (section === 'kannada')) ?? [];
  return (
    <PageShell>
      <PageHero backHref="/" backLabel="Back to Home" title="Live TV" icon={Radio} />
      <nav aria-label="Live TV languages" className="mb-6 flex flex-wrap gap-3">
        {([['kannada', 'Kannada'], ['all-indian', 'All Indian Languages']] as const).map(([value, label]) => (
          <Link key={value} href={`/channels?section=${value}`} aria-current={section === value ? 'page' : undefined}
            className={`rounded-full px-4 py-2 text-sm font-semibold ${section === value ? 'bg-primary text-white' : 'border border-white/20 text-white/80'}`}>
            {label}
          </Link>
        ))}
      </nav>
      {channels.length > 0 ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {channels.map(ch => (
            <Link key={ch.id} href={`${getChannelUrl(ch)}?section=${section}`}
              aria-label={ch.isLive ? `Watch ${ch.name} live` : ch.name}
              className="group overflow-hidden rounded-xl border border-white/10 bg-white/[0.04] hover:border-primary/60">
              <ChannelArtwork channel={ch} />
              <div className="px-3 py-2.5">
                <p className="font-semibold text-white">{ch.name}</p>
                <p className="mt-1 text-xs text-white/65">{ch.isLive ? (ch.requiresSubscription ? 'Subscription required' : 'On air') : 'Off air'}</p>
              </div>
            </Link>
          ))}
        </div>
      ) : channelsQuery.isLoading ? <p>Loading live channels…</p> : (
        <EmptyState title={channelsQuery.isError ? 'Unable to load Live TV' : 'No channels in this section'}
          description={channelsQuery.isError ? 'Try refreshing the page.' : 'Check the other language section for more channels.'}
          actionHref={`/channels?section=${section === 'kannada' ? 'all-indian' : 'kannada'}`}
          actionLabel={section === 'kannada' ? 'All Indian Languages' : 'Kannada'} icon={Radio} />
      )}
    </PageShell>
  );
}

export default function ChannelsHubPage() {
  return <Suspense fallback={<PageShell><p>Loading live channels…</p></PageShell>}><LiveTVChannels /></Suspense>;
}
