import ContentDetailPage from '@/components/detail/ContentDetailPage';
import { fetchContentDetailServer } from '@/lib/ott-api-server';
import type { Metadata } from 'next';

export const revalidate = 60;

export async function generateMetadata(
  props: {
    params: Promise<{ slug: string; id: string }>;
  }
): Promise<Metadata> {
  const params = await props.params;
  const content = (await fetchContentDetailServer(params.slug || params.id)) as any;
  const title = String(content?.title || content?.name || params.slug);
  const description = String(content?.shortDescription || content?.description || `Watch ${title} on MaxxPixels.`);
  const canonicalUrl = `/movies/${content?.slug || params.slug}`;

  return {
    title: `${title} - Watch Full Movie Online | MaxxPixels`,
    description,
    alternates: {
      canonical: canonicalUrl,
    },
  };
}

export default async function MovieDetailWithIdPage(
  props: {
    params: Promise<{ slug: string; id: string }>;
  }
) {
  const params = await props.params;
  return (
    <ContentDetailPage
      slug={params.slug}
      videoId={Number(params.id)}
      contentType="movie"
      videoType={1}
    />
  );
}
