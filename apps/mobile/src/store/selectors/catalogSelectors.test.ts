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
  expect(selectHomeRails(movies, false)).toEqual([]);
  const shorts = makeState({ selectedTypeId: MAIN_TYPE_IDS.SHORTS });
  expect(selectFilteredAllItems(shorts).map((item) => item.id)).toEqual([short.id]);
  expect(selectHeroBanners(shorts, false)).toEqual([short]);
});

test('builds a pill for a new backend content type but requires a CMS rail', () => {
  const state = makeState({ selectedTypeId: 'content-type:15' });
  expect(selectPortalPills(state).some((pill) => pill.label === 'Documentaries')).toBe(true);
  expect(selectHomeRails(state, false)).toEqual([]);
  const curated = makeState({
    ...state.catalog,
    sections: [{ id: 1, title: 'Documentaries', videoType: 1, data: [documentary, movie] }],
  });
  expect(selectHomeRails(curated, false).map((rail) => rail.items.map((item) => item.id))).toEqual([[documentary.id]]);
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
  expect(selectHeroBanners(state, false)).toEqual([short]);
  const rails = selectHomeRails(state, true);
  expect(rails[0]).toMatchObject({ title: 'Picked Shorts', ranked: true, landscape: true, items: [short] });
  expect(rails.map((rail) => rail.title)).toEqual(['Picked Shorts']);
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

test('preserves hero and filters without fabricating rails when CMS sections are unavailable', () => {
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

test('uses active backend languages for pills but does not generate language rails', () => {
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
  expect(selectHomeRails(state, false)).toEqual([]);
  const curated = makeState({ ...state.catalog, sections: [
    { id: 1, title: 'Indian picks', portalScope: 'ALL_INDIAN', videoType: 1, data: [telugu, urdu, movie] },
  ] });
  expect(selectHomeRails(curated, false).map((rail) => [rail.title, rail.items.map((item) => item.id)])).toEqual([
    ['Indian picks', [21, 22]],
  ]);
  expect(selectHomeRails(makeState({ ...curated.catalog, selectedIndianLanguage: 'te' }), false)[0].items).toEqual([telugu]);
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
    sections: [{ id: 1, title: 'Odia', videoType: 1, data: [pencil] }],
    languages: [
      { id: 6, code: 'kn', name: 'Kannada', isActive: true },
      { id: 19, code: 'od', name: 'Odia', isActive: true },
    ],
  });

  expect(selectHeroBanners(state, false)).toEqual([pencil]);
  expect(selectHomeRails(state, false).map(rail => [rail.title, rail.items.map(item => item.id)])).toEqual([
    ['Odia', [126]],
  ]);
  expect(selectHomeRails(makeState({ ...state.catalog, selectedTypeId: MAIN_TYPE_IDS.SHORTS }), false)
    .flatMap(rail => rail.items)).toEqual([pencil]);
});

test('picks up Admin languages without adding unassigned titles to curated rails', () => {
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
  ]);
  expect(selectHomeRails(makeState({ ...state.catalog, selectedTypeId: MAIN_TYPE_IDS.MOVIES }), false)
    .flatMap(rail => rail.items)).toEqual([movie]);
  const allIndian = makeState({ ...state.catalog, portalMode: 'all_indian' });
  expect(selectHomeRails(allIndian, false)).toEqual([]);
});

test('keeps explicitly assigned rails in their portal even with mixed or shared title data', () => {
  const telugu = { ...movie, id: 21, originalLanguageCode: 'te' };
  const sections = [
    { id: 1, title: 'Kannada picks', videoType: 1, portalScope: 'KANNADA', data: [movie, telugu] },
    { id: 2, title: 'Indian picks', videoType: 1, portalScope: 'ALL_INDIAN', data: [movie, telugu] },
    { id: 3, title: 'Shared picks', videoType: 1, portalScope: 'SHARED', data: [movie, telugu] },
  ];
  const kn = selectHomeRails(makeState({ sections }), false);
  expect(kn.map(r => r.title)).toEqual(['Kannada picks', 'Shared picks']);
  expect(kn.some(r => r.title === 'Indian picks')).toBe(false);
  const indian = selectHomeRails(makeState({ sections, portalMode: 'all_indian' }), false);
  expect(indian.map(r => r.title)).toEqual(['Indian picks', 'Shared picks']);
  expect(indian[0].items).toEqual([telugu]);
});


test('hides retired CMS rails and synthetic IDs in both portals, but keeps new CMS rails', () => {
  const tamil = { ...movie, id: 21, originalLanguageCode: 'ta' };
  const sections = [
    { id: 11, slug: 'top-10-most-watched-9086', title: 'Top 10 Most Watched', sectionType: 'TOP_10', videoType: 1, data: [movie, tamil] },
    { id: 14, slug: 'latest-releases-kannada-9957', title: 'Latest Releases Kannada', videoType: 1, data: [movie] },
    { id: 15, slug: 'latest-releases-all-indian-languages-9980', title: 'Latest Releases All Indian Languages', videoType: 1, data: [tamil] },
    { id: -1, title: 'Synthetic fallback', videoType: 1, data: [movie, tamil] },
    { id: 16, title: 'Kannada Movies', portalScope: 'KANNADA', videoType: 1, data: [movie] },
    { id: 22, title: 'Tamil Movies', portalScope: 'ALL_INDIAN', videoType: 1, data: [tamil] },
    { id: 23, title: 'Empty', videoType: 1, data: [] },
    { id: 24, slug: 'new-top-10', title: 'New Top 10', sectionType: 'TOP_10', videoType: 1, data: [movie, tamil] },
  ];
  expect(selectHomeRails(makeState({ sections }), false).map(r => r.title)).toEqual(['Kannada Movies', 'New Top 10']);
  expect(selectHomeRails(makeState({ sections, portalMode: 'all_indian' }), false).map(r => r.title)).toEqual(['Tamil Movies', 'New Top 10']);
});

test('uses only CMS-authorized dynamic rows in CMS order and with CMS titles', () => {
  const state = makeState();
  state.engagement.continueWatching = [movie];
  expect(selectHomeRails(state, false)).toEqual([]);
  const configured = makeState({ sections: [
    { id: 30, title: 'Picks', videoType: 1, data: [short] },
    { id: 31, title: 'Channels', sectionType: 'LIVE_TV', videoType: 1, data: [] },
    { id: 32, title: 'Resume', sectionType: 'CONTINUE_WATCHING', targetAudience: 'SUBSCRIBERS_ONLY', videoType: 1, data: [] },
  ] });
  configured.engagement.continueWatching = [movie];
  expect(selectHomeRails(configured, false).map(r => r.title)).toEqual(['Picks', 'Channels']);
  expect(selectHomeRails(configured, true)).toMatchObject([
    { title: 'Picks' }, { title: 'Channels', live: true }, { title: 'Resume', showProgress: true, items: [movie] },
  ]);
});


test('restores hero from CMS rows without generating extra rails or crossing portals', () => {
  const tamil = { ...movie, id: 21, originalLanguageCode: 'ta', landscape: 'tamil.jpg' };
  const sections = [
    { id: 31, title: 'Kannada Picks', portalScope: 'KANNADA', videoType: 1, data: [movie, movie] },
    { id: 32, title: 'Tamil Picks', portalScope: 'ALL_INDIAN', videoType: 1, data: [tamil] },
  ];
  const kn = makeState({ sections, latest: [movie, short, tamil] });
  expect(selectHeroBanners(kn, false)).toEqual([movie]);
  expect(selectHomeRails(kn, false).map(r => r.title)).toEqual(['Kannada Picks']);
  const indian = makeState({ ...kn.catalog, portalMode: 'all_indian' });
  expect(selectHeroBanners(indian, false)).toEqual([tamil]);
  expect(selectHomeRails(indian, false).map(r => r.title)).toEqual(['Tamil Picks']);
});
