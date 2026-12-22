import { MAIN_TYPES, MAIN_TYPE_IDS, MainTypeItem } from '../constants/catalogConstants';
import type { CatalogContentType, CatalogItem, HomeTypeId } from '../types';
import { getItemMainType } from './contentUtils';

export interface HomeContentType extends Omit<MainTypeItem, 'id'> {
  id: HomeTypeId;
  slug: string;
  backendId?: number;
}

export function normalizeContentType(value: unknown): string {
  const slug = typeof value === 'string' ? value.trim().toLowerCase().replace(/[\s-]+/g, '_') : '';
  if (/^(movies?|films?)$/.test(slug)) return 'movie';
  if (/^(albums?|songs?|music|music_video|music_&_albums)$/.test(slug)) return 'album';
  if (/^(shorts?|short_films?)$/.test(slug)) return 'short_film';
  if (/^(micro|microdramas?|micro_dramas?)$/.test(slug)) return 'microdrama';
  if (/^(shows?|series|web_?series|tv_?series|tv_?shows?|web_?shows?)$/.test(slug)) return 'series';
  if (slug === 'podcasts') return 'podcast';
  if (slug === 'ai' || slug.startsWith('ai_')) return 'ai';
  return slug;
}

export function buildHomeContentTypes(types: CatalogContentType[]): HomeContentType[] {
  const legacy = MAIN_TYPES.map((type) => ({ ...type, slug: normalizeContentType(type.typeKey) }));
  const slugs = new Set<string>(['all']);
  const fromBackend: HomeContentType[] = [];
  for (const type of types) {
    const slug = normalizeContentType(type.slug || type.name);
    if (!slug || slugs.has(slug)) continue;
    const fallback = legacy.find((entry) => entry.slug === slug);
    slugs.add(slug);
    fromBackend.push({
      id: fallback?.id ?? `content-type:${type.id}`,
      slug,
      label: slug === 'series' ? 'Web Series' : type.name,
      icon: fallback?.icon ?? MAIN_TYPES[1].icon,
      typeKey: fallback?.typeKey ?? slug,
      backendId: type.id,
    });
  }
  return [legacy[0], ...fromBackend, ...legacy.filter((type) => !slugs.has(type.slug))];
}

export function getHomeContentTypeId(item: CatalogItem, types: HomeContentType[]): HomeTypeId {
  // A declared series must never be classified as a movie via a stale taxonomy ID.
  if (normalizeContentType(item.contentType) === 'series' || item.seasons?.length) return MAIN_TYPE_IDS.SERIES;
  if (item.contentTypeId) {
    const byId = types.find((type) => type.backendId === item.contentTypeId);
    if (byId) return byId.id;
  }
  const slug = normalizeContentType(item.contentType);
  const bySlug = slug && types.find((type) => type.slug === slug);
  return bySlug ? bySlug.id : getItemMainType(item);
}

export function matchesHomeContentType(item: CatalogItem, id: HomeTypeId, types: HomeContentType[]): boolean {
  return id === MAIN_TYPE_IDS.ALL || getHomeContentTypeId(item, types) === id;
}
