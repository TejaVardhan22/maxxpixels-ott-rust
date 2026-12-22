import { parseCatalogItem } from '../types';
import { getItemMainType } from './contentUtils';
import { getHomeContentTypeId, buildHomeContentTypes } from './homeContentTypes';
import { getRentalOffer } from './rentalOffer';

const detail = {
  id: 136, title: 'Sunday Funday', contentType: 'SERIES', monetization: 'TVOD',
  rentPrice: 20, validityHours: 48, currency: 'INR',
  seasons: [{ id: 3, seasonNumber: 1, episodes: [{ id: 1, episodeNumber: 1 }, { id: 2, episodeNumber: 2 }] }],
};

it('uses authoritative series rental terms and nested episodes from catalog detail', () => {
  const item = parseCatalogItem(detail);
  expect(item.contentType).toBe('SERIES');
  expect(item.seasons?.[0]?.episodes).toHaveLength(2);
  expect(getRentalOffer(item)).toMatchObject({ price: 20, hours: 48, currency: 'INR' });
});

it('does not invent a duration if the catalog terms are missing', () => {
  expect(getRentalOffer(parseCatalogItem({ ...detail, validityHours: null }))).toBeNull();
});

it('preserves explicit zero as episode-only while retaining paid episode terms', () => {
  const item = parseCatalogItem({...detail, rentPrice: 0, validityHours: 0, seasons: [{id: 3, episodes: [{ id: 1, rentPrice: 10, validityHours: 48 }]}]});
  expect(item.rentPrice).toBe(0);
  expect(getRentalOffer(item)).toBeNull();
  expect(item.seasons?.[0].episodes[0]).toMatchObject({ rentPrice: 10, validityHours: 48 });
});

it('prioritizes declared series even with stale taxonomy and podcast-like text', () => {
  const item = parseCatalogItem({ ...detail, contentType: 'WEB_SERIES', typeId: 1, contentTypeId: 1, description: 'Episode 1 with music and podcast guests' });
  expect(item.contentType).toBe('SERIES');
  expect(getItemMainType(item)).toBe(6);
  expect(getHomeContentTypeId(item, buildHomeContentTypes([]))).toBe(6);
  expect(getItemMainType(parseCatalogItem({ id: 7, content_type: 'MOVIE', typeId: 6 }))).toBe(1);
});

it('normalizes legacy episode and season fields, sorts and excludes unpublished rows', () => {
  const item = parseCatalogItem({ id: 136, type_id: 6, season: [{ season_id: 3, season_number: 1, items: [
    { episode_id: 2, episode_number: 2, title: 'Second', rent_price: 10, validity_hours: 48, duration_minutes: 5 },
    { episodeId: 1, episodeNumber: 1, status: 'PUBLISHED' },
    { id: 3, episode_number: 3, status: 'DRAFT' },
  ] }] });
  expect(item.contentType).toBe('SERIES');
  expect(item.seasons?.[0]).toMatchObject({ id: 3, seasonNumber: 1, episodes: [{ id: 1 }, { id: 2, rentPrice: 10, validityHours: 48, durationSeconds: 300 }] });
});

it('uses the authoritative access mode instead of stale rental flags', () => {
  const item = parseCatalogItem({ id: 136, content_type: 'SERIES', access_type: 'AVOD', is_rent: 1, rent_price: 20 });
  expect(item).toMatchObject({ monetization: 'AVOD', isRent: 0, is_rent: 0 });
  expect(getRentalOffer(item)).toBeNull();
  expect(parseCatalogItem({ id: 136, content_type: 'SERIES', accessType: 'TVOD', rent_price: 0 })).toMatchObject({ monetization: 'TVOD', isRent: 1, rentPrice: 0 });
});
