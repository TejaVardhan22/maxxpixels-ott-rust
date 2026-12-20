'use client';

import { useParams, useSearchParams } from 'next/navigation';
import { Suspense } from 'react';
import { useSectionDetail, useSections } from '@ott/shared';
import CatalogGrid from '@/components/browse/CatalogGrid';
import { EmptyState, PageHero, PageShell } from '@/components/layout/PageChrome';
import { Sparkles } from 'lucide-react';
import { useStoredUser } from '@/lib/auth';

export default function SectionDetailPage() {
  return <Suspense fallback={<PageShell><CatalogGrid items={[]} loading /></PageShell>}><SectionDetailContent /></Suspense>;
}

function SectionDetailContent() {
  const { id } = useParams();
  const { session, user } = useStoredUser();
  const searchParams = useSearchParams();
  const language = searchParams.get("language") ?? undefined;
  const sectionId = Number(id);
  const detailQ = useSectionDetail(sectionId, session, language);
  const sectionsQ = useSections(0, 1, session);
  const rawItems = detailQ.data?.pages?.flatMap((p) => p.result ?? []) ?? [];
  const section = sectionsQ.data?.pages
    ?.flatMap((page) => page.result ?? [])
    .find((item) => Number(item.id) === sectionId);
  const subscriber = Number(user?.is_buy ?? 0) === 1;
  const audience = String(section?.targetAudience ?? section?.target_audience ?? "ALL");
  const visible = Boolean(section) && (audience !== "SUBSCRIBERS_ONLY" || subscriber) && (audience !== "FREE_TIER" || !subscriber);
  const items = visible ? rawItems : [];

  if (!Number.isFinite(sectionId) || sectionId <= 0) {
    return (
      <PageShell>
        <EmptyState title="Invalid section selected" description="The collection link is not valid." actionHref="/" actionLabel="Back Home" />
      </PageShell>
    );
  }

  return (
    <PageShell>
      <PageHero backHref="/" backLabel="Back to Home" eyebrow="Curated collection" title={section?.title ?? section?.short_title ?? 'Collection'} description="Explore every title available in this collection." icon={Sparkles} />
      <CatalogGrid items={items} loading={detailQ.isLoading || sectionsQ.isLoading} hasMore={detailQ.hasNextPage} loadingMore={detailQ.isFetchingNextPage} onLoadMore={() => void detailQ.fetchNextPage()} />
      {items.length === 0 && !detailQ.isLoading && !sectionsQ.isLoading && (
        <EmptyState title="No content available" description="This shelf is empty right now." actionHref="/" actionLabel="Back Home" icon={Sparkles} />
      )}
    </PageShell>
  );
}
