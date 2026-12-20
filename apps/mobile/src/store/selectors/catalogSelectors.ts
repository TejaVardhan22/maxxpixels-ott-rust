import { createSelector } from '@reduxjs/toolkit';
import { RootState } from '../index';
import { CatalogItem } from '../../types';
import {
  INDIAN_LANGUAGES_EXCLUDING_KANNADA,
  MAIN_TYPES,
  MAIN_TYPE_IDS,
  PortalPill,
} from '../../constants/catalogConstants';
import {
  getItemMainType,
  isKannadaCatalogItem,
  isNonKannadaCatalogItem,
  matchesIndianSubLanguage,
  resolveCatalogLanguage,
} from '../../utils/contentUtils';
import {
  buildHomeContentTypes,
  getHomeContentTypeId,
  matchesHomeContentType,
  normalizeContentType,
} from '../../utils/homeContentTypes';

// Base Selectors
export const selectCatalogState = (state: RootState) => state.catalog;
export const selectEngagementState = (state: RootState) => state.engagement;

export const selectPortalMode = (state: RootState) => state.catalog.portalMode;
export const selectSelectedTypeId = (state: RootState) => state.catalog.selectedTypeId;
export const selectSelectedIndianLanguage = (state: RootState) => state.catalog.selectedIndianLanguage;
export const selectContentTypes = (state: RootState) => state.catalog.contentTypes;
export const selectHomeContentTypes = createSelector([selectContentTypes], buildHomeContentTypes);
export const selectBanners = (state: RootState) => state.catalog.banners;
export const selectSections = (state: RootState) => state.catalog.sections;
export const selectLatest = (state: RootState) => state.catalog.latest;
export const selectLanguages = (state: RootState) => state.catalog.languages;
export const selectLanguageContent = (state: RootState) => state.catalog.languageContent;
export const selectCatalogLoading = (state: RootState) => state.catalog.loading;
export const selectCatalogRefreshing = (state: RootState) => state.catalog.refreshing;
export const selectLoadingLanguage = (state: RootState) => state.catalog.loadingLanguage;
export const selectCatalogError = (state: RootState) => state.catalog.error;

export const selectWatchlistMap = (state: RootState) => state.engagement.watchlistMap;
export const selectRawContinueWatching = (state: RootState) => state.engagement.continueWatching;

// 1. Raw Combined Pool
export const selectAllRawItems = createSelector(
  [selectBanners, selectLatest, selectSections, selectLanguageContent, selectPortalMode, selectSelectedIndianLanguage],
  (banners, latest, sections, languageContent, portalMode, selectedIndianLanguage) => {
    const langKey = portalMode === 'kannada' ? 'kannada' : (selectedIndianLanguage !== 'all' ? selectedIndianLanguage : '');
    const fetched = langKey ? (languageContent[langKey] || []) : [];
    const all = [
      ...sections.flatMap((s) => s.data),
      ...latest,
      ...fetched,
      ...(portalMode === 'all_indian' ? Object.values(languageContent).flat() : []),
      ...banners,
    ];
    const unique = new Map<string, CatalogItem>();
    all.forEach((item) => {
      if (item?.id && !unique.has(String(item.id))) {
        unique.set(String(item.id), item);
      }
    });
    return Array.from(unique.values());
  }
);

// 2. Strict Portal Items (Filtered by Portal Mode + Active Language)
export const selectPortalItems = createSelector(
  [selectAllRawItems, selectPortalMode, selectSelectedIndianLanguage, selectLanguages],
  (allRawItems, portalMode, selectedIndianLanguage, languages) => {
    if (portalMode === 'kannada') {
      return allRawItems.filter((item) => isKannadaCatalogItem(item, languages));
    }
    return allRawItems
      .filter((item) => isNonKannadaCatalogItem(item, languages))
      .filter((item) => matchesIndianSubLanguage(item, selectedIndianLanguage, languages));
  }
);

// 3. All Indian Portal Items (Unfiltered by selected Indian sub-language, strictly non-Kannada)
export const selectAllIndianPortalItems = createSelector(
  [selectAllRawItems, selectLanguages],
  (allRawItems, languages) => allRawItems.filter((item) => isNonKannadaCatalogItem(item, languages))
);

// Helper: sort content by latest releases (newest date or ID first)
export function sortByLatest(a: CatalogItem, b: CatalogItem): number {
  if (!a && !b) return 0;
  if (!a) return 1;
  if (!b) return -1;

  const dateA = a.releaseDate ? new Date(a.releaseDate).getTime() : 0;
  const dateB = b.releaseDate ? new Date(b.releaseDate).getTime() : 0;
  if (dateA !== dateB && !isNaN(dateA) && !isNaN(dateB) && dateA > 0 && dateB > 0) {
    return dateB - dateA;
  }

  const yearA = a.releaseYear ? parseInt(String(a.releaseYear), 10) : 0;
  const yearB = b.releaseYear ? parseInt(String(b.releaseYear), 10) : 0;
  if (yearA !== yearB && !isNaN(yearA) && !isNaN(yearB) && yearA > 0 && yearB > 0) {
    return yearB - yearA;
  }

  const numIdA = typeof a.id === 'number' ? a.id : parseInt(String(a.id), 10) || 0;
  const numIdB = typeof b.id === 'number' ? b.id : parseInt(String(b.id), 10) || 0;
  return numIdB - numIdA;
}

// 4. Pools per Main Type (Sorted by Latest)
export const selectMoviesPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);

export const selectPodcastsPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.PODCASTS).sort(sortByLatest)
);

export const selectSongsPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS).sort(sortByLatest)
);

export const selectSeriesPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SERIES).sort(sortByLatest)
);

export const selectMicroDramaPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MICRO_DRAMA).sort(sortByLatest)
);

export const selectShortsPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SHORTS).sort(sortByLatest)
);

export const selectAiCinemaPool = createSelector([selectPortalItems], (portalItems) =>
  portalItems.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.AI_CINEMA).sort(sortByLatest)
);

// 5. Dedicated Indian Language Pools (Strictly Non-Kannada)
export const selectTeluguPool = createSelector(
  [selectAllIndianPortalItems, selectLanguages],
  (items, languages) => items.filter((item) => matchesIndianSubLanguage(item, 'telugu', languages))
);

export const selectTamilPool = createSelector(
  [selectAllIndianPortalItems, selectLanguages],
  (items, languages) => items.filter((item) => matchesIndianSubLanguage(item, 'tamil', languages))
);

export const selectHindiPool = createSelector(
  [selectAllIndianPortalItems, selectLanguages],
  (items, languages) => items.filter((item) => matchesIndianSubLanguage(item, 'hindi', languages))
);

export const selectMalayalamPool = createSelector(
  [selectAllIndianPortalItems, selectLanguages],
  (items, languages) => items.filter((item) => matchesIndianSubLanguage(item, 'malayalam', languages))
);

export const selectOtherIndianPool = createSelector(
  [selectAllIndianPortalItems, selectLanguages],
  (items, languages) =>
    items.filter(
      (item) =>
        !matchesIndianSubLanguage(item, 'telugu', languages) &&
        !matchesIndianSubLanguage(item, 'tamil', languages) &&
        !matchesIndianSubLanguage(item, 'hindi', languages) &&
        !matchesIndianSubLanguage(item, 'malayalam', languages)
    )
);

// 6. Language Pools per Main Type (Strictly Non-Kannada, Sorted by Latest)
export const selectTeluguMovies = createSelector([selectTeluguPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);
export const selectTamilMovies = createSelector([selectTamilPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);
export const selectHindiMovies = createSelector([selectHindiPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);
export const selectMalayalamMovies = createSelector([selectMalayalamPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);
export const selectOtherIndianMovies = createSelector([selectOtherIndianPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.MOVIES).sort(sortByLatest)
);

export const selectTeluguSongs = createSelector([selectTeluguPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS)
);
export const selectTamilSongs = createSelector([selectTamilPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS)
);
export const selectHindiSongs = createSelector([selectHindiPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS)
);
export const selectMalayalamSongs = createSelector([selectMalayalamPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS)
);
export const selectOtherIndianSongs = createSelector([selectOtherIndianPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SONGS)
);

export const selectTeluguSeries = createSelector([selectTeluguPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SERIES)
);
export const selectTamilSeries = createSelector([selectTamilPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SERIES)
);
export const selectHindiSeries = createSelector([selectHindiPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SERIES)
);
export const selectMalayalamSeries = createSelector([selectMalayalamPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.SERIES)
);

export const selectTeluguPodcasts = createSelector([selectTeluguPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.PODCASTS)
);
export const selectTamilPodcasts = createSelector([selectTamilPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.PODCASTS)
);
export const selectHindiPodcasts = createSelector([selectHindiPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.PODCASTS)
);
export const selectMalayalamPodcasts = createSelector([selectMalayalamPool], (items) =>
  items.filter((item) => getItemMainType(item) === MAIN_TYPE_IDS.PODCASTS)
);

// 7. Dynamic Main Types List (Hiding Empty Categories)
export const selectAvailableMainTypes = createSelector(
  [selectHomeContentTypes, selectPortalItems],
  (types, portalItems) => {
    const available = new Set(portalItems.map((item) => getHomeContentTypeId(item, types)));
    return types.filter((type) => type.id === MAIN_TYPE_IDS.ALL || type.backendId !== undefined || available.has(type.id));
  }
);

export const selectActiveHomeType = createSelector(
  [selectHomeContentTypes, selectSelectedTypeId],
  (types, selectedTypeId) => types.find((type) => type.id === selectedTypeId) ?? types[0]
);

export const selectIndianLanguagePills = createSelector(
  [selectLanguages],
  (languages): PortalPill[] => {
    const visible = languages.length > 0
      ? languages.filter((language) => language.isActive !== false)
      : INDIAN_LANGUAGES_EXCLUDING_KANNADA;
    const excluded = new Set(['all', 'kn', 'en', '']);
    const pills: PortalPill[] = [{ id: 'lang_all', label: 'All Indian', kind: 'language', langKey: 'all' }];
    for (const language of visible) {
      const name = language.name.trim();
      const key = (language.code || name).trim().toLowerCase();
      const canonical = resolveCatalogLanguage(key, languages);
      if (excluded.has(canonical)) continue;
      excluded.add(canonical);
      pills.push({ id: `lang_${key}`, label: name, kind: 'language', langKey: key });
    }
    return pills;
  }
);

export const selectPortalPills = createSelector(
  [selectAvailableMainTypes],
  (types): PortalPill[] => types.map((type) => ({
    id: type.id === MAIN_TYPE_IDS.ALL ? 'all' : `type_${type.id}`,
    label: type.label,
    kind: type.id === MAIN_TYPE_IDS.ALL ? 'all' : 'main_type',
    mainTypeId: type.id,
    icon: type.icon,
    typeKey: type.typeKey,
  }))
);

// Filter by backend taxonomy before using legacy type rules.
export const selectFilteredAllItems = createSelector(
  [selectPortalItems, selectSelectedTypeId, selectHomeContentTypes],
  (portalItems, selectedTypeId, types) => portalItems.filter((item) => matchesHomeContentType(item, selectedTypeId, types))
);

export const selectFilteredContinueWatching = createSelector(
  [selectRawContinueWatching, selectPortalMode, selectSelectedIndianLanguage, selectLanguages, selectSelectedTypeId, selectHomeContentTypes],
  (continueWatching, portalMode, selectedIndianLanguage, languages, selectedTypeId, types) => {
    const base = portalMode === 'kannada'
      ? continueWatching.filter((item) => isKannadaCatalogItem(item, languages))
      : continueWatching.filter((item) => isNonKannadaCatalogItem(item, languages)).filter((i) => matchesIndianSubLanguage(i, selectedIndianLanguage, languages));

    return base.filter((item) => matchesHomeContentType(item, selectedTypeId, types));
  }
);

function sectionPortal(section: { portalScope?: string; slug?: string }): string {
  if (section.portalScope) return section.portalScope;
  if (/^(cms-kannada-|continue-watching-kannada)/.test(section.slug ?? '')) return 'KANNADA';
  if (/^(cms-all-indian-|continue-watching-all-indian-languages)/.test(section.slug ?? '')) return 'ALL_INDIAN';
  return 'SHARED';
}

function sectionMatchesPortal(section: { portalScope?: string; slug?: string }, portal: string): boolean {
  const scope = sectionPortal(section);
  return scope === 'SHARED' || scope === portal.toUpperCase();
}

export const selectContinueWatchingSection = createSelector(
  [selectSections, selectPortalMode],
  (sections, portalMode) => {
    const resumeSections = sections.filter(section => section.sectionType === 'CONTINUE_WATCHING');
    return resumeSections.find(section => sectionPortal(section) === portalMode.toUpperCase())
      ?? resumeSections.find(section => sectionPortal(section) === 'SHARED');
  }
);

const selectSubscriber = (_: RootState, isSubscriber: boolean) => isSubscriber;
const selectScopedSections = createSelector(
  [selectSections, selectPortalMode, selectSelectedIndianLanguage, selectLanguages, selectSelectedTypeId, selectHomeContentTypes, selectSubscriber],
  (sections, portalMode, selectedIndianLanguage, languages, selectedTypeId, types, isSubscriber) =>
    sections
      .filter((section) => {
        if (!sectionMatchesPortal(section, portalMode)) return false;
        if (section.targetAudience === 'SUBSCRIBERS_ONLY') return isSubscriber;
        if (section.targetAudience === 'FREE_TIER') return !isSubscriber;
        return true;
      })
      .map((section) => ({
        ...section,
        data: section.data
          .filter((item) =>
            portalMode === 'kannada'
              ? isKannadaCatalogItem(item, languages)
              : isNonKannadaCatalogItem(item, languages) && matchesIndianSubLanguage(item, selectedIndianLanguage, languages)
          )
          .filter((item) => matchesHomeContentType(item, selectedTypeId, types)),
      }))
      .filter((section) => section.data.length > 0)
);

export const selectFilteredSections = createSelector(
  [selectScopedSections],
  (sections) => sections.filter((section) => section.sectionType !== 'HERO_BANNER')
);

export const selectHeroBanners = createSelector(
  [selectBanners, selectAllRawItems, selectPortalMode, selectSelectedIndianLanguage, selectLanguages, selectActiveHomeType, selectHomeContentTypes, selectFilteredAllItems, selectScopedSections],
  (banners, catalog, portalMode, selectedIndianLanguage, languages, activeType, types, filteredAllItems, sections): CatalogItem[] => {
    const byId = new Map(catalog.map((item) => [String(item.id), item]));
    const bySlug = new Map(catalog.filter((item) => item.slug).map((item) => [item.slug, item]));
    const inView = (item: CatalogItem) => portalMode === 'kannada'
      ? isKannadaCatalogItem(item, languages)
      : isNonKannadaCatalogItem(item, languages) && matchesIndianSubLanguage(item, selectedIndianLanguage, languages);
    const matchingBanners = banners.filter((banner) => {
      const item = byId.get(String(banner.id)) ?? bySlug.get(banner.slug) ?? banner;
      const page = banner.pageSlug.trim().toLowerCase();
      const [scope, slot] = page.split(':', 2);
      const isAllIndianScope = ['all-indian', 'all_indian', 'non-kannada'].includes(scope);
      const scopedLanguage = languages.find((language) => language.code === scope || language.name.toLowerCase() === scope);
      const canonicalScope = resolveCatalogLanguage(scope, languages);
      if (slot !== undefined || canonicalScope === 'kn' || isAllIndianScope || scopedLanguage) {
        const portalMatches = scope === 'all' ||
          (canonicalScope === 'kn' && portalMode === 'kannada') ||
          (isAllIndianScope && portalMode === 'all_indian') ||
          (portalMode === 'all_indian' && canonicalScope === resolveCatalogLanguage(selectedIndianLanguage, languages));
        const typeMatches = normalizeContentType(slot || 'all') === activeType.slug;
        if (!portalMatches || !typeMatches) return false;
      } else if (page !== 'all' && normalizeContentType(page) !== activeType.slug) {
        return false;
      }
      return inView(item) && matchesHomeContentType(item, activeType.id, types);
    }).sort((a, b) => a.displayOrder - b.displayOrder);

    const featured = matchingBanners.length > 0 ? matchingBanners : sections
      .filter((section) => section.sectionType === 'HERO_BANNER')
      .flatMap((section) => section.data)
      .filter((item) => item.landscape || item.thumbnail || item.image);
    if (featured.length > 0) {
      const seen = new Set<string>();
      return featured.filter((item) => {
        const id = String(item.id);
        if (seen.has(id)) return false;
        seen.add(id);
        return true;
      }).slice(0, 8);
    }

    const latest = [...filteredAllItems].sort(sortByLatest);
    const withArtwork = latest.filter((item) => item.landscape || item.thumbnail || item.image);
    return (withArtwork.length ? withArtwork : latest).slice(0, 8);
  }
);

export const selectHomeRails = createSelector(
  [selectFilteredSections, selectFilteredAllItems, selectHomeContentTypes, selectActiveHomeType, selectPortalMode, selectSelectedIndianLanguage, selectIndianLanguagePills, selectLanguages],
  (sections, items, types, activeType, portal, selectedLanguage, languagePills, languages) => {
    const rails = sections.map((section) => ({
      key: `section-${section.id}`,
      title: section.title,
      items: section.sectionType === 'TOP_10' ? section.data.slice(0, 10) : section.data,
      landscape: section.landscape,
      square: section.square,
      ranked: section.sectionType === 'TOP_10',
    }));
    const allTypes = activeType.id === MAIN_TYPE_IDS.ALL;
    const shown = new Set(sections.flatMap((section) => section.data.map((item) => String(item.id))));
    if (portal === 'all_indian' && selectedLanguage === 'all') {
      for (const language of languagePills) {
        if (!language.langKey || language.langKey === 'all') continue;
        const group = items.filter((item) =>
          !shown.has(String(item.id)) && matchesIndianSubLanguage(item, language.langKey!, languages)
        ).sort(sortByLatest);
        if (!group.length) continue;
        group.forEach((item) => shown.add(String(item.id)));
        rails.push({
          key: language.id.toString(),
          title: allTypes ? language.label : `${language.label} ${activeType.label}`,
          items: group,
          landscape: undefined,
          square: undefined,
          ranked: false,
        });
      }
      const otherTitles = items.filter((item) => !shown.has(String(item.id))).sort(sortByLatest);
      if (otherTitles.length > 0) {
        rails.push({
          key: 'other-indian-titles',
          title: allTypes ? 'More Titles' : `More ${activeType.label}`,
          items: otherTitles,
          landscape: undefined,
          square: undefined,
          ranked: false,
        });
      }
      return rails;
    }
    if (!allTypes) {
      const remaining = items.filter((item) => !shown.has(String(item.id))).sort(sortByLatest);
      if ((activeType.backendId || rails.length > 0) && remaining.length > 0) {
        rails.push({ key: `type-${activeType.id}`, title: rails.length ? `More ${activeType.label}` : activeType.label, items: remaining, landscape: undefined, square: undefined, ranked: false });
      }
      return rails;
    }

    const hasBackendTypes = types.some((type) => type.backendId);
    if (!hasBackendTypes && rails.length === 0) return rails;
    const curatedTypes = new Set(sections.flatMap((section) =>
      section.data.map((item) => getHomeContentTypeId(item, types))
    ));
    const itemsByType = new Map<typeof activeType.id, CatalogItem[]>();
    const remaining: CatalogItem[] = [];
    for (const item of items) {
      if (shown.has(String(item.id))) continue;
      const typeId = getHomeContentTypeId(item, types);
      if (!hasBackendTypes || curatedTypes.has(typeId)) {
        remaining.push(item);
        continue;
      }
      const group = itemsByType.get(typeId) ?? [];
      group.push(item);
      itemsByType.set(typeId, group);
    }
    for (const type of types) {
      const group = itemsByType.get(type.id);
      if (group?.length) {
        rails.push({ key: `type-${type.id}`, title: type.label, items: group.sort(sortByLatest), landscape: undefined, square: undefined, ranked: false });
      }
    }
    if (remaining.length > 0) {
      rails.push({
        key: 'more-portal-titles',
        title: 'More Titles',
        items: remaining.sort((a, b) => {
          const dateA = Date.parse(a.createdAt ?? '') || 0;
          const dateB = Date.parse(b.createdAt ?? '') || 0;
          return dateB - dateA || sortByLatest(a, b);
        }),
        landscape: undefined,
        square: undefined,
        ranked: false,
      });
    }
    return rails;
  }
);
