import { MAIN_TYPE_IDS } from '../../constants/catalogConstants';
import { ApiClient } from '../../services/apiClient';
import { CatalogService } from '../../services/catalogService';
import { EngagementService } from '../../services/engagementService';
import { CatalogItem, HomeBanner } from '../../types';
import type { RootState } from '../index';
import type { CatalogState } from '../slices/catalogSlice';
import { selectContinueWatchingSection, selectFilteredAllItems, selectFilteredContinueWatching, selectHeroBanners, selectHomeRails, selectIndianLanguagePills, selectPortalPills } from './catalogSelectors';

jest.mock('../../services/authService', () => ({ AuthService: {} }));

const movie: CatalogItem = { id: 11, name: 'Movie', typeId: 1, videoType: 1, contentTypeId: 3, contentType: 'MOVIE', originalLanguageCode: 'kn', thumbnail: 'movie.jpg' };
const short: CatalogItem = { ...movie, id: 12, name: 'Short', typeId: 3, contentTypeId: 8, contentType: 'SHORT_FILM' };
const documentary: CatalogItem = { ...movie, id: 13, name: 'Documentary', contentTypeId: 15 };
const types = [
  { id: 3, name: 'Films', slug: 'movie' },
  { id: 8, name: 'Short Films', slug: 'short_film' },
  { id: 15, name: 'Documentaries', slug: 'documentary' },
];

function makeState(catalog: Partial<CatalogState> = {}): RootState {
  return {
    catalog: {
      portalMode: 'kannada',
      selectedIndianLanguage: 'all',
      selectedTypeId: MAIN_TYPE_IDS.ALL,
      banners: [],
      sections: [],
      contentTypes: types,
      latest: [movie, short, documentary],
      languages: [],
      languageContent: {},
      loading: false,
      refreshing: false,
      loadingLanguage: false,
      languageRequests: {},
      error: null,
      ...catalog,
    },
    engagement: { continueWatching: [], watchlistMap: {}, loading: false },
  };
}

test('keeps backend content type IDs separate from legacy playback IDs', () => {
  const movies = makeState({ selectedTypeId: MAIN_TYPE_IDS.MOVIES });
  expect(selectFilteredAllItems(movies).map((item) => item.id)).toEqual([movie.id]);
  expect(selectHomeRails(movies, false).map((rail) => rail.title)).toEqual(['Films']);
  const shorts = makeState({ selectedTypeId: MAIN_TYPE_IDS.SHORTS });
  expect(selectFilteredAllItems(shorts).map((item) => item.id)).toEqual([short.id]);
  expect(selectHeroBanners(shorts, false).map((item) => item.id)).toEqual([short.id]);
});

test('builds a pill and rail for a new backend content type', () => {
  const state = makeState({ selectedTypeId: 'content-type:15' });
  expect(selectPortalPills(state).some((pill) => pill.label === 'Documentaries')).toBe(true);
  expect(selectHomeRails(state, false).map((rail) => rail.items.map((item) => item.id))).toEqual([[documentary.id]]);
});

test('uses linked content taxonomy for a mobile banner with only legacy type metadata', () => {
  const banner: HomeBanner = { ...documentary, contentTypeId: undefined, pageSlug: 'kannada:documentary', displayOrder: 1, landscape: 'mobile-doc.jpg' };
  const state = makeState({ banners: [banner], selectedTypeId: 'content-type:15' });
  expect(selectHeroBanners(state, false)).toEqual([banner]);
  expect(selectHeroBanners(makeState({ banners: [banner], selectedTypeId: MAIN_TYPE_IDS.MOVIES }), false)).toEqual([movie]);
});

test('honors CMS hero and rail configuration for the selected audience and portal', () => {
  const hindiShort = { ...short, id: 14, originalLanguageCode: 'hi' };
  const state = makeState({ sections: [
    { id: 1, title: 'Featured', videoType: 1, sectionType: 'HERO_BANNER', targetAudience: 'SUBSCRIBERS_ONLY', data: [movie, hindiShort] },
    { id: 2, title: 'Picked Shorts', videoType: 1, sectionType: 'TOP_10', landscape: true, data: [short, hindiShort] },
  ] });
  expect(selectHeroBanners(state, true)).toEqual([movie]);
  expect(selectHeroBanners(state, false)).toHaveLength(3);
  const rails = selectHomeRails(state, true);
  expect(rails[0]).toMatchObject({ title: 'Picked Shorts', ranked: true, landscape: true, items: [short] });
  expect(rails.map((rail) => rail.title)).toEqual(['Picked Shorts', 'Films', 'Documentaries']);
});

test('matches the Continue Watching CMS row and personal progress to the current portal', () => {
  const kannada = { id: 1, title: 'Continue Watching Kannada', slug: 'continue-watching-kannada-9679', videoType: 1, sectionType: 'CONTINUE_WATCHING', data: [] };
  const allIndian = { ...kannada, id: 2, title: 'Continue Watching All Indian Languages', slug: 'continue-watching-all-indian-languages-9695' };
  const tamilMovie = { ...movie, id: 15, originalLanguageCode: 'ta' };
  const state = makeState({ sections: [kannada, allIndian] });
  state.engagement.continueWatching = [movie, tamilMovie];
  const otherPortal = { ...state, catalog: { ...state.catalog, portalMode: 'all_indian' as const } };

  expect(selectContinueWatchingSection(state)).toEqual(kannada);
  expect(selectFilteredContinueWatching(state)).toEqual([movie]);
  expect(selectContinueWatchingSection(otherPortal)).toEqual(allIndian);
  expect(selectFilteredContinueWatching(otherPortal)).toEqual([tamilMovie]);
});

test('keeps the legacy home layout when backend types and CMS sections are unavailable', () => {
  const state = makeState({ contentTypes: [], selectedTypeId: MAIN_TYPE_IDS.SHORTS });
  expect(selectPortalPills(state).some((pill) => pill.label === 'Shorts')).toBe(true);
  expect(selectHomeRails(state, false)).toEqual([]);
  expect(selectHeroBanners(state, false)).toEqual([short]);
});

test('loads ordered backend types and usable mobile banners from the catalog API', async () => {
  const read = jest.spyOn(ApiClient, 'getApi').mockImplementation(async (path) => {
    switch (path) {
      case 'content-types':
        return { data: [
          { id: 8, title: 'Short Films', slug: 'short_film', display_order: 2 },
          { id: 3, name: 'Films', slug: 'movie', displayOrder: 1 },
          { id: 21, name: 'Disabled', is_active: false },
        ] };
      case 'cms/banners':
        return { banners: [
          { id: 1, content_id: 11, content_slug: 'film-11', content_type_id: 3, mobile_image_url: 'https://media.example.com/phone.jpg', image_url: 'https://media.example.com/desktop.jpg' },
          { id: 2, contentId: 12, imageUrl: 'https://media.example.com/web.jpg', placement: 'WEB' },
          { id: 3, contentId: 13, imageUrl: 'https://media.example.com/expired.jpg', end_time: '2000-01-01' },
          { id: 4, imageUrl: 'https://media.example.com/no-title.jpg' },
        ] };
      default:
        return [];
    }
  });
  try {
    const result = await CatalogService.getHomeCatalog('kannada');
    expect(result.types.map((type) => type.id)).toEqual([3, 8]);
    expect(result.banners).toHaveLength(1);
    expect(result.banners[0]).toMatchObject({ id: 11, slug: 'film-11', contentTypeId: 3, landscape: 'https://media.example.com/phone.jpg' });
    expect(read).toHaveBeenCalledWith('cms/banners', { anonymous: true, queryParams: { language: 'kannada', compact: '1', platform: 'MOBILE' } });
  } finally {
    read.mockRestore();
  }
});

test('uses active backend languages for pills and groups filtered All Indian rails by actual language', () => {
  const telugu = { ...movie, id: 21, originalLanguageCode: 'te', languageId: 11, description: 'Available with Hindi subtitles' };
  const urdu = { ...movie, id: 22, originalLanguageCode: 'ur' };
  const state = makeState({
    portalMode: 'all_indian',
    selectedTypeId: MAIN_TYPE_IDS.MOVIES,
    latest: [telugu, urdu, movie],
    languages: [
      { id: 6, code: 'kn', name: 'Kannada', isActive: true },
      { id: 4, code: 'hi', name: 'Hindi', isActive: true },
      { id: 11, code: 'te', name: 'Telugu', isActive: true },
      { id: 12, code: 'ml', name: 'Malayalam', isActive: false },
      { id: 13, code: 'ur', name: 'Urdu', isActive: true },
    ],
  });
  expect(selectIndianLanguagePills(state).map((pill) => pill.label)).toEqual(['All Indian', 'Hindi', 'Telugu', 'Urdu']);
  expect(selectPortalPills(state).map((pill) => pill.label)).toContain('Short Films');
  expect(selectHomeRails(state, false).map((rail) => [rail.title, rail.items.map((item) => item.id)])).toEqual([
    ['Telugu Films', [21]], ['Urdu Films', [22]],
  ]);
  const teluguView = makeState({ ...state.catalog, selectedIndianLanguage: 'te' });
  expect(selectFilteredAllItems(teluguView).map((item) => item.id)).toEqual([21]);
});

test('reads wishlist titles using their content IDs and keeps errors distinct from an empty list', async () => {
  const read = jest.spyOn(ApiClient, 'getApi').mockResolvedValue({ watchlist: [
    { id: 101, content_id: 21, title: 'Saved film' },
    { id: 102, contentId: 21, title: 'Duplicate row' },
  ] });
  try {
    const items = await EngagementService.getSavedTitles();
    expect(items).toHaveLength(1);
    expect(items[0]).toMatchObject({ id: 21, name: 'Saved film' });
    read.mockRejectedValueOnce(new Error('Network unavailable'));
    await expect(EngagementService.getSavedTitles()).rejects.toThrow('Network unavailable');
  } finally {
    read.mockRestore();
  }
});

test('places a published Odia title in the matching rail when the catalog and taxonomy codes differ', () => {
  const pencil = { ...short, id: 126, name: 'Pencil', originalLanguageCode: 'or' };
  const fallbackTitle = { ...short, id: 127, name: 'Another published short', originalLanguageCode: 'en' };
  const state = makeState({
    portalMode: 'all_indian',
    latest: [pencil, fallbackTitle, movie],
    languages: [
      { id: 6, code: 'kn', name: 'Kannada', isActive: true },
      { id: 19, code: 'od', name: 'Odia', isActive: true },
    ],
  });

  expect(selectHeroBanners(state, false)).toContain(pencil);
  expect(selectHomeRails(state, false).map(rail => [rail.title, rail.items.map(item => item.id)])).toEqual([
    ['Odia', [126]],
    ['More Titles', [127]],
  ]);
  expect(selectHomeRails(makeState({ ...state.catalog, selectedTypeId: MAIN_TYPE_IDS.SHORTS }), false)
    .flatMap(rail => rail.items)).toEqual([pencil, fallbackTitle]);
});

test('picks up Admin languages and keeps newly published Kannada titles beside curated rails', () => {
  const tulu = { ...movie, id: 128, name: 'Tulu feature', originalLanguageCode: 'Tulu' };
  const kannada = { ...movie, id: 129, name: 'Kannada feature', originalLanguageCode: 'kan', description: 'Hindi subtitles' };
  const state = makeState({
    latest: [tulu, kannada, movie],
    languages: [
      { id: 6, code: 'kan', name: 'Kannada', isActive: true },
      { id: 30, code: 'tcy', name: 'Tulu', isActive: true },
    ],
    sections: [{ id: 2, title: 'Curated films', videoType: 1, data: [movie] }],
  });

  expect(selectFilteredAllItems(state).map(item => item.id)).toEqual([movie.id, kannada.id]);
  expect(selectHomeRails(state, false).map(rail => [rail.title, rail.items.map(item => item.id)])).toEqual([
    ['Curated films', [movie.id]],
    ['More Titles', [kannada.id]],
  ]);
  expect(selectHomeRails(makeState({ ...state.catalog, selectedTypeId: MAIN_TYPE_IDS.MOVIES }), false)
    .flatMap(rail => rail.items)).toEqual([movie, kannada]);
  const allIndian = makeState({ ...state.catalog, portalMode: 'all_indian' });
  expect(selectHomeRails(allIndian, false).map(rail => [rail.title, rail.items.map(item => item.id)])).toEqual([
    ['Tulu', [tulu.id]],
  ]);
});

test('keeps explicitly assigned rails in their portal even with mixed or shared title data', () => {
  const telugu = { ...movie, id: 21, originalLanguageCode: 'te' };
  const sections = [
    { id: 1, title: 'Kannada picks', videoType: 1, portalScope: 'KANNADA', data: [movie, telugu] },
    { id: 2, title: 'Indian picks', videoType: 1, portalScope: 'ALL_INDIAN', data: [movie, telugu] },
    { id: 3, title: 'Shared picks', videoType: 1, portalScope: 'SHARED', data: [movie, telugu] },
  ];
  const kn = selectHomeRails(makeState({ sections }), false);
  expect(kn.slice(0, 2).map(r => r.title)).toEqual(['Kannada picks', 'Shared picks']);
  expect(kn.some(r => r.title === 'Indian picks')).toBe(false);
  const indian = selectHomeRails(makeState({ sections, portalMode: 'all_indian' }), false);
  expect(indian.slice(0, 2).map(r => r.title)).toEqual(['Indian picks', 'Shared picks']);
  expect(indian[0].items).toEqual([telugu]);
});
