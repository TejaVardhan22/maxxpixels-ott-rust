import ContentDetailPage from '@/components/detail/ContentDetailPage';

export default async function MovieSlugPage(props: { params: Promise<{ slug: string }> }) {
  const params = await props.params;
  return <ContentDetailPage slug={params.slug} contentType="movie" videoType={1} />;
}
