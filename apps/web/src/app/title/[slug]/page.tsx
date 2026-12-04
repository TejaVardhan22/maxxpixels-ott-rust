import ContentDetailPage from '@/components/detail/ContentDetailPage';

export default async function UniversalTitlePage(props: { params: Promise<{ slug: string }> }) {
  const params = await props.params;
  return <ContentDetailPage slug={params.slug} contentType="title" />;
}
