import { parseCatalogItem } from '../types';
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
