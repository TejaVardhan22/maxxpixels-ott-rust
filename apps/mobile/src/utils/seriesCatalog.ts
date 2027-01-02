import { CatalogItem, CatalogLanguage, getBackgroundUrl, isSeriesCatalogItem } from '../types';
import { isKannadaCatalogItem, isNonKannadaCatalogItem, matchesIndianSubLanguage } from './contentUtils';

export function filterPublishedSeries(items: CatalogItem[], portal: 'kannada' | 'all_indian', language: string, languages: CatalogLanguage[]): CatalogItem[] {
  return items.filter(item => isSeriesCatalogItem(item) && (!item.status || item.status.toUpperCase() === 'PUBLISHED') && (
    portal === 'kannada' ? isKannadaCatalogItem(item, languages) :
      isNonKannadaCatalogItem(item, languages) && matchesIndianSubLanguage(item, language, languages)
  ));
}

// The regular CMS hero result has priority, including its configured artwork.
// When no eligible CMS hero exists, the typed public catalog supplies the hero.
// This does not create or change CMS rails.
export function selectSeriesHeroItems(configured: CatalogItem[], published: CatalogItem[], portal: 'kannada' | 'all_indian', language: string, languages: CatalogLanguage[]): CatalogItem[] {
  const eligible = (items: CatalogItem[]) => {
    const seen = new Set<string>();
    return filterPublishedSeries(items, portal, language, languages).filter(item => {
      const id = String(item.id);
      if (!item.id || seen.has(id) || !getBackgroundUrl(item)) return false;
      seen.add(id);
      return true;
    }).slice(0, 8);
  };
  const available = filterPublishedSeries(published, portal, language, languages);
  const byId = new Map(available.map(item => [String(item.id), item]));
  const bySlug = new Map(available.filter(item => item.slug).map(item => [item.slug, item]));
  const curated = eligible(configured.map(banner => {
    // A CMS banner can contain only a linked title ID and its artwork. Resolve
    // the series metadata from the published row without losing custom art.
    if (banner.status && banner.status.toUpperCase() !== 'PUBLISHED') return banner;
    const linked = byId.get(String(banner.id)) ?? (banner.slug ? bySlug.get(banner.slug) : undefined);
    if (!linked) return banner;
    return { ...banner, ...linked, landscape: getBackgroundUrl(banner) || linked.landscape };
  }));
  return curated.length > 0 ? curated : eligible(available);
}
