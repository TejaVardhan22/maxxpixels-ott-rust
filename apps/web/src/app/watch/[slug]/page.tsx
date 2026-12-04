import UniversalWatchExperience from '@/components/player/UniversalWatchExperience';

export default async function WatchSlugPage(props: { params: Promise<{ slug: string }> }) {
  const params = await props.params;
  return <UniversalWatchExperience slug={params.slug} />;
}
