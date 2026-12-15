'use client';

import { useChannels } from '@ott/shared';
import { RailLayout } from './ContentRail';
import { isKannadaLiveChannel, LiveChannelCard, type LiveChannelSection } from './LiveChannelCard';

export default function LiveChannelRail({ section }: { section: LiveChannelSection }) {
  const { data } = useChannels();
  const channels = (data?.result ?? [])
    .filter(channel => isKannadaLiveChannel(channel) === (section === 'kannada'))
    .sort((a, b) => Number(Boolean(b.isLive)) - Number(Boolean(a.isLive)));

  return (
    <RailLayout
      title={section === 'kannada' ? 'Kannada Live TV' : 'All Indian Languages Live TV'}
      seeAllHref={`/channels?section=${section}`}
      cardWidth={220}
      cards={channels.map(channel => (
        <div className="snap-start" key={channel.id ?? channel.slug}>
          <LiveChannelCard channel={channel} section={section} rail />
        </div>
      ))}
    />
  );
}
