import ContentDetailPage from '@/components/detail/ContentDetailPage';

export default async function SeriesSlugPage(props: { params: Promise<{ slug: string }> }) {
  const params = await props.params;
  return <ContentDetailPage slug={params.slug} contentType="series" videoType={2} />;
}
