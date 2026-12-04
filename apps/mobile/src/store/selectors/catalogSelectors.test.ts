import { MAIN_TYPE_IDS } from '../../constants/catalogConstants';
import { ApiClient } from '../../services/apiClient';
import { CatalogService } from '../../services/catalogService';
import { CatalogItem, HomeBanner } from '../../types';
import type { RootState } from '../index';
import type { CatalogState } from '../slices/catalogSlice';
import { selectFilteredAllItems, selectHeroBanners, selectHomeRails, selectPortalPills } from './catalogSelectors';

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
    expect(read).toHaveBeenCalledWith('cms/banners', { queryParams: { language: 'kannada', platform: 'MOBILE' } });
  } finally {
    read.mockRestore();
  }
});
