'use client';

import { Suspense } from 'react';
import { useParams, usePathname, useSearchParams } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { catalogApi, getChannelUrl, OttApiError, resolveImageUrl, useChannels } from '@ott/shared';
import Link from 'next/link';
import { Radio } from 'lucide-react';
import VideoPlayer from '@/components/player/VideoPlayer';
import { EmptyState, PageHero, PageShell } from '@/components/layout/PageChrome';
import { useStoredUser } from '@/lib/auth';

function providerFrameURL(source: string): string | undefined {
  try {
    const url = new URL(source);
    if (url.protocol !== 'https:' || url.username || url.password ||
        !['www.youtube.com', 'player.twitch.tv', 'iframe.mediadelivery.net'].includes(url.host)) return;
    if (url.host === 'player.twitch.tv') {
      url.searchParams.set('parent', window.location.hostname);
    }
    if (url.host === 'www.youtube.com') url.searchParams.set('mute', '1');
    else url.searchParams.set('muted', 'true');
    return url.toString();
  } catch {
    return undefined;
  }
}

export default function ChannelSlugPage() {
  return <Suspense fallback={<PageShell><p>Opening live player…</p></PageShell>}><LiveChannelPlayer /></Suspense>;
}

function LiveChannelPlayer() {
  const { slug } = useParams<{ slug: string }>();
  const pathname = usePathname();
  const { user, isReady } = useStoredUser();
  const channels = useChannels();
  const channel = channels.data?.result?.find(item =>
    getChannelUrl(item) === pathname || String(item.id) === slug,
  );
  const params = useSearchParams();
  const group = params.get('section') === 'all-indian' ? 'all-indian' : 'kannada';
  const backHref = `/channels?section=${group}`;
  const canRequest = Boolean(channel?.id && channel.isLive && isReady && (!channel.requiresSubscription || user?.id));
  const playback = useQuery({
    queryKey: ['live-channel-playback', channel?.id, user?.id],
    queryFn: () => catalogApi.getLiveChannelPlayback(channel!.id!),
    enabled: canRequest,
    retry: false,
    staleTime: 0,
    gcTime: 0,
    refetchInterval: channel?.requiresSubscription ? 30_000 : false,
  });
  const failure = playback.error instanceof OttApiError ? playback.error : undefined;
  const needsPlan = (failure?.body as { code?: string } | undefined)?.code === 'SUBSCRIPTION_REQUIRED';
  const href = `/login?redirect=${encodeURIComponent(`${pathname}?section=${group}`)}`;
  const actionStyle = 'inline-flex rounded-lg bg-[#FF6D2E] px-4 py-2 text-sm font-bold text-white';
  const source = canRequest && !playback.isError ? playback.data : undefined;
  const frame = source?.kind === 'embed' ? providerFrameURL(source.streamUrl) : undefined;

  return (
    <PageShell>
      {channel ? (
        <>
          <PageHero backHref={backHref} backLabel="Live TV" title={channel.name || 'Live channel'}
            eyebrow={channel.isLive ? 'On air' : 'Off air'} description={channel.description || undefined} icon={Radio} />
          {frame ? (
            <div className="aspect-video min-h-[300px] overflow-hidden rounded-xl bg-black">
              <iframe
                title={channel.name || 'Live channel'}
                src={frame}
                className="h-full w-full border-0"
                referrerPolicy="strict-origin-when-cross-origin"
                sandbox="allow-scripts allow-same-origin allow-presentation"
                allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
                allowFullScreen
              />
            </div>
          ) : source && (source.kind === 'hls' || source.kind === 'video') ? (
            <div className="aspect-video overflow-hidden rounded-xl bg-black">
              <VideoPlayer src={source.streamUrl} title={channel.name} poster={resolveImageUrl(channel.posterUrl || channel.logoUrl)} forceHls={source.kind === 'hls'} autoPlay startMuted />
            </div>
          ) : (
            <div className="rounded-xl border border-white/10 bg-black/30 p-6 text-white">
              {!channel.isLive ? <p>This channel is currently off air.</p>
                : !isReady ? <p>Checking access…</p>
                : (channel.requiresSubscription && !user?.id) || failure?.status === 401
                  ? <Link href={href} className={actionStyle}>Sign in to watch</Link>
                : needsPlan ? (
                  <>
                    <p className="mb-3">{failure?.message}</p>
                    <Link href="/subscription" className={actionStyle}>View active plans</Link>
                  </>
                ) : source ? (
                  <p role="alert">This channel does not have a compatible in-app player.</p>
                ) : playback.isError ? (
                  <>
                    <p role="alert" className="mb-3">{playback.error.message}</p>
                    <button type="button" className={actionStyle} onClick={() => void playback.refetch()}>Try again</button>
                  </>
                ) : <p>Opening live stream…</p>}
            </div>
          )}
        </>
      ) : channels.isLoading ? <p>Loading live channels…</p> : (
        <EmptyState title={channels.isError ? 'Unable to load Live TV' : 'Live channel unavailable'}
          description="Return to Live TV to see available channels." actionHref={backHref} actionLabel="Browse Live TV" icon={Radio} />
      )}
    </PageShell>
  );
}
