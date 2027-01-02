import { parseCatalogItem } from '../types';
import { filterPublishedSeries, selectSeriesHeroItems } from './seriesCatalog';

const items = [
  parseCatalogItem({ id: 136, title: 'Sunday Funday', contentType: 'SERIES', originalLanguageCode: 'kn', status: 'PUBLISHED' }),
  parseCatalogItem({ id: 137, title: 'Kannada movie', contentType: 'MOVIE', originalLanguageCode: 'kn', status: 'PUBLISHED' }),
  parseCatalogItem({ id: 138, title: 'Telugu series', contentType: 'WEB_SERIES', originalLanguageCode: 'te', status: 'PUBLISHED' }),
  parseCatalogItem({ id: 139, title: 'Kannada draft', contentType: 'SERIES', originalLanguageCode: 'kn', status: 'DRAFT' }),
  parseCatalogItem({ id: 140, title: 'Hindi series', contentType: 'SERIES', originalLanguageCode: 'hi', status: 'PUBLISHED' }),
];

test('shows published Kannada series even without CMS-assigned rails', () => {
  expect(filterPublishedSeries(items, 'kannada', 'all', []).map(item => item.id)).toEqual([136]);
});

test('keeps Kannada separate from other Indian languages and honors the selected language', () => {
  expect(filterPublishedSeries(items, 'all_indian', 'all', []).map(item => item.id)).toEqual([138, 140]);
  expect(filterPublishedSeries(items, 'all_indian', 'te', []).map(item => item.id)).toEqual([138]);
});


const sunday = parseCatalogItem({ id: 136, title: 'Sunday Funday', contentType: 'SERIES', originalLanguageCode: 'kn', status: 'PUBLISHED', bannerImageUrl: 'https://api.maxxpixels.com/api/v1/bunny/banners/sunday-funday.jpg' });
const telugu = parseCatalogItem({ id: 138, title: 'Telugu series', contentType: 'WEB_SERIES', originalLanguageCode: 'te', status: 'PUBLISHED', posterUrl: 'https://example.com/telugu.png' });

test('uses actual published series with artwork for the hero when no CMS hero is assigned', () => {
  expect(selectSeriesHeroItems([], [sunday, telugu, sunday], 'kannada', 'all', [])).toEqual([sunday]);
  expect(selectSeriesHeroItems([], [sunday, telugu], 'all_indian', 'te', [])).toEqual([telugu]);
});

test('keeps configured hero artwork and order in preference to the public list', () => {
  const configured = { ...sunday, landscape: 'https://example.com/custom-banner.jpg' };
  expect(selectSeriesHeroItems([configured], [sunday], 'kannada', 'all', [])).toEqual([configured]);
});

test('does not use other languages, drafts, movies or missing artwork in a series hero', () => {
  const draft = { ...sunday, status: 'DRAFT' };
  const movie = { ...sunday, contentType: 'MOVIE', typeId: 1, videoType: 1 };
  expect(selectSeriesHeroItems([telugu], [draft, movie, items[0]], 'kannada', 'all', [])).toEqual([]);
});


test('resolves artwork-only CMS banner metadata from the published web series', () => {
  const configured = parseCatalogItem({ id: 136, bannerImageUrl: 'https://example.com/admin-hero.png' });
  expect(selectSeriesHeroItems([configured], [sunday], 'kannada', 'all', [])).toMatchObject([{ id: 136, name: 'Sunday Funday', contentType: 'SERIES', landscape: 'https://example.com/admin-hero.png' }]);
});
