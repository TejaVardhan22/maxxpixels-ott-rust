'use client';

import { useState } from 'react';
import { Clock } from 'lucide-react';
import clsx from 'clsx';
import { useEpisodes, resolveImageUrl, formatDuration } from '@ott/shared';
import type { Season, Episode, SessionContext, LoginUserResult } from '@ott/shared';
import { useQuery } from '@tanstack/react-query';
import RentButton from '@/components/payment/RentButton';
import { getRentalOffer } from '@/lib/rentalOffer';
import { getRentalStatus, rentalStatusKey } from '@/lib/rentalAccess';
import PlayButtonGuard from '@/components/play/PlayButtonGuard';

function firstText(value: unknown): string {
  if (typeof value === 'string') return value;
  if (typeof value === 'number') return String(value);
  if (Array.isArray(value)) return value.map(firstText).filter(Boolean).join(', ');
  if (value && typeof value === 'object') {
    const record = value as Record<string, unknown>;
    return firstText(record.name ?? record.title ?? record.value ?? '');
  }
  return '';
}

interface Props {
  seasons: Season[];
  showId: number;
  isTvod?: boolean;
  seriesRented?: boolean;
  episodeOnly?: boolean;
  session?: SessionContext;
  user: LoginUserResult | null;
  onPlayEpisode: (ep: Episode) => void | Promise<void>;
}

function EpisodeRentalAction({ep, showId, user, seriesRented, episodeOnly, onPlayEpisode}: {
  ep: Episode; showId: number; user: LoginUserResult | null; seriesRented: boolean; episodeOnly: boolean; onPlayEpisode: Props['onPlayEpisode'];
}) {
  const episodeId = Number(ep.id);
  const offer = getRentalOffer(ep);
  const rentalQuery = useQuery({
    queryKey: rentalStatusKey(user?.id, showId, episodeId),
    queryFn: ({signal}) => getRentalStatus(showId, user?.auth_token, signal, episodeId),
    enabled: !seriesRented && Boolean(user?.id) && episodeId > 0,
    retry: false,
  });
  const expiresAt = rentalQuery.data?.expiresAt;
  if (seriesRented || (rentalQuery.data?.active && (!expiresAt || Date.parse(expiresAt) > Date.now()))) {
    return <button type="button" onClick={() => onPlayEpisode(ep)} className="rounded-md bg-white/15 px-4 py-2 text-sm font-bold text-white">Play</button>;
  }
  if (user?.id && (rentalQuery.isFetching || !rentalQuery.data || rentalQuery.isError)) {
    return <button type="button" onClick={() => void rentalQuery.refetch()} disabled={rentalQuery.isFetching} className="text-xs text-white">{rentalQuery.isFetching ? 'Checking rental…' : 'Retry rental check'}</button>;
  }
  if (!offer) return <span className="text-xs text-white/65">{episodeOnly ? "Episode rental unavailable" : "Rent complete series"}</span>;
  return <RentButton videoId={showId} episodeId={episodeId} rentalLabel="Rent episode" title={firstText(ep.name || ep.title)} offer={offer} />;
}

export default function EpisodeList({ seasons, showId, session, user, onPlayEpisode, isTvod = false, seriesRented = false, episodeOnly = false }: Props) {
  const [active, setActive] = useState(0);
  const seasonId = seasons[active]?.id ?? 0;
  const episodesQ = useEpisodes(seasonId, session, showId);
  const embedded = seasons[active]?.episodes;
  const episodes = ((episodesQ.data?.result ?? (Array.isArray(embedded) ? embedded : [])) as Episode[])
    .slice().sort((a, b) => Number(a.episodeNumber ?? a.episode_number ?? 0) - Number(b.episodeNumber ?? b.episode_number ?? 0));

  if (seasons.length === 0) return <section id="series-episodes" className="rounded-lg border border-white/10 p-6"><h3 className="text-xl font-bold text-white">Episodes</h3><p className="mt-2 text-sm text-white/60">Episodes are not available yet.</p></section>;

  return (
    <section id="series-episodes">
      <div className="mb-5 flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div><h3 className="text-xl font-bold tracking-tight text-white">Episodes</h3><p className="mt-1 text-sm text-white/55">{seasons.length} {seasons.length === 1 ? "season" : "seasons"} · {episodes.length} episodes in this season</p></div>

        {seasons.length > 0 && (
          <div className="flex gap-2 overflow-x-auto pb-1 scrollbar-hide">
            {seasons.map((s, i) => (
              <button
                key={s.id}
                type="button"
                onClick={() => setActive(i)}
                className={clsx(
                  'flex-shrink-0 whitespace-nowrap rounded-md px-4 py-1.5 text-xs font-bold transition-all duration-200',
                  i === active
                    ? 'bg-gradient-to-r from-[#FF6D2E] to-[#FF5500] text-white shadow-[0_6px_18px_rgba(255,109,46,0.35)]'
                    : 'border border-white/10 bg-[#141414] text-white/70 hover:border-white/25 hover:text-white',
                )}
              >
                {firstText(s.name || s.title) || `Season ${i + 1}`}
              </button>
            ))}
          </div>
        )}
      </div>

      <div className="space-y-2.5">
        {episodesQ.isLoading &&
          Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="flex animate-pulse gap-4 rounded-xl bg-[#141414] p-3">
              <div className="aspect-video w-40 flex-shrink-0 rounded-lg bg-white/[0.06]" />
              <div className="flex-1 space-y-2 pt-1">
                <div className="h-4 w-2/3 rounded bg-white/[0.06]" />
                <div className="h-3 w-1/4 rounded bg-white/[0.06]" />
                <div className="h-3 w-full rounded bg-white/[0.06]" />
              </div>
            </div>
          ))}

        {episodesQ.isError && !episodes.length && <button type="button" onClick={() => void episodesQ.refetch()} className="rounded-md border border-white/20 px-4 py-2 text-sm text-white">Could not load episodes · Retry</button>}
        {!episodesQ.isLoading && !episodesQ.isError && !episodes.length && <p className="rounded-lg bg-white/5 p-5 text-sm text-white/60">No published episodes in this season.</p>}
        {episodes.map((ep, idx) => (
          <div
            key={ep.id}
            className="group flex flex-wrap items-center gap-4 rounded-xl border border-white/[0.08] bg-[#141414] p-3 transition-colors duration-200 hover:bg-[#1A1A1A]"
          >
            <div className="hidden w-7 flex-shrink-0 items-center justify-center text-sm font-bold text-white/40 sm:flex">
              {firstText(ep.episodeNumber ?? ep.episode_number ?? idx + 1)}
            </div>

            <div className="relative aspect-video w-32 flex-shrink-0 overflow-hidden rounded-lg bg-[#0A0A0A] sm:w-56 lg:w-64">
              <img
                src={resolveImageUrl(ep.landscape || ep.image || ep.thumbnail || firstText(ep.thumbnailUrl || ep.stillImageUrl))}
                alt={firstText(ep.name || ep.title)}
                className="h-full w-full object-cover"
                loading="lazy"
              />
              {ep.is_premium === 1 && (
                <span className="absolute left-1.5 top-1.5 rounded bg-gradient-to-r from-[#FF6D2E] to-[#FF5500] px-1.5 py-0.5 text-[8px] font-black uppercase tracking-wider text-white">
                  VIP
                </span>
              )}
            </div>

            <div className="min-w-0 flex-1 py-0.5">
              <div className="flex items-start justify-between gap-2">
                <h4 className="text-sm font-semibold text-white sm:text-base">
                  {firstText(ep.name || ep.title)}
                </h4>
                {Boolean(ep.video_duration || ep.durationSeconds || ep.duration_seconds) && (
                  <span className="mt-0.5 flex flex-shrink-0 items-center gap-1 text-[11px] font-medium text-white/45">
                    <Clock size={11} strokeWidth={2} />
                    {formatDuration(Number(ep.video_duration || ep.durationSeconds || ep.duration_seconds))}
                  </span>
                )}
              </div>
              <p className="mt-1 line-clamp-2 text-xs leading-relaxed text-white/55">
                {firstText(ep.description)}
              </p>
            </div>

            <div className="flex flex-shrink-0 items-center">
              {isTvod ? <EpisodeRentalAction ep={ep} showId={showId} user={user} seriesRented={seriesRented} episodeOnly={episodeOnly} onPlayEpisode={onPlayEpisode} /> : <PlayButtonGuard
                user={user}
                isPremium={ep.is_premium === 1}
                contentTitle={firstText(ep.name || ep.title)}
                onPlay={() => onPlayEpisode(ep)}
                compact
              />}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
