import UniversalWatchExperience from '@/components/player/UniversalWatchExperience';

export default async function ShowWatchWithIdPage(
  props: {
    params: Promise<{ slug: string; id: string }>;
  }
) {
  const params = await props.params;
  return (
    <UniversalWatchExperience
      slug={params.slug}
      contentId={Number(params.id)}
      contentType="series"
    />
  );
}
