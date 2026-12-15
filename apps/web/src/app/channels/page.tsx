'use client';

import { Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { useChannels } from '@ott/shared';
import { EmptyState, PageHero, PageShell } from '@/components/layout/PageChrome';
import { Radio } from 'lucide-react';
import Link from 'next/link';
import { isKannadaLiveChannel, LiveChannelCard } from '@/components/home/LiveChannelCard';

function LiveTVChannels() {
  const section = useSearchParams().get('section') === 'all-indian' ? 'all-indian' : 'kannada';
  const channelsQuery = useChannels();
  const channels = channelsQuery.data?.result?.filter(ch => isKannadaLiveChannel(ch) === (section === 'kannada')) ?? [];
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
          {channels.map(channel => <LiveChannelCard key={channel.id ?? channel.slug} channel={channel} section={section} />)}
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
