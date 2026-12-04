import UniversalWatchExperience from '@/components/player/UniversalWatchExperience';
import { fetchContentDetailServer } from '@/lib/ott-api-server';
import type { Metadata } from 'next';

export const revalidate = 60;

export async function generateMetadata(
  props: {
    params: Promise<{ slug: string }>;
  }
): Promise<Metadata> {
  const params = await props.params;
  const content = (await fetchContentDetailServer(params.slug)) as any;
  const title = String(content?.title || content?.name || params.slug.replace(/[-_]+/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase()));
  const description = String(content?.shortDescription || content?.description || `Stream ${title} now in high quality video and sound on MaxxPixels.`);
  return {
    title: `Watch ${title} Full Movie Online | MaxxPixels`,
    description,
    alternates: {
      canonical: `/movies/${content?.slug || params.slug}`,
    },
  };
}

export default async function MovieWatchSlugPage(props: { params: Promise<{ slug: string }> }) {
  const params = await props.params;
  return <UniversalWatchExperience slug={params.slug} contentType="movie" />;
}
