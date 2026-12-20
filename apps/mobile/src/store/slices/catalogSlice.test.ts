import { configureStore } from '@reduxjs/toolkit';
import { CatalogService } from '../../services/catalogService';
import reducer, { fetchHomeCatalog, fetchLanguageContent, setPortalMode } from './catalogSlice';

jest.mock('../../services/catalogService', () => ({
  CatalogService: {
    getHomeSections: jest.fn(),
    getHomeBanners: jest.fn(),
    getHomeTypes: jest.fn(),
    getLanguages: jest.fn(),
    getContentByLanguage: jest.fn(),
    getContentNonKannada: jest.fn(),
  },
}));

const service = jest.mocked(CatalogService);
const emptyCore = { sections: [], latest: [], errors: [] };
const store = () => configureStore({ reducer: { catalog: reducer } });

beforeEach(() => {
  jest.resetAllMocks();
  service.getHomeSections.mockResolvedValue(emptyCore);
  service.getHomeBanners.mockResolvedValue([]);
  service.getHomeTypes.mockResolvedValue([]);
  service.getLanguages.mockResolvedValue([]);
  service.getContentByLanguage.mockResolvedValue([]);
  service.getContentNonKannada.mockResolvedValue([]);
});

test('home content finishes even while optional metadata requests are pending', async () => {
  const never = new Promise<never>(() => {});
  service.getHomeBanners.mockReturnValue(never);
  service.getHomeTypes.mockReturnValue(never);
  service.getLanguages.mockReturnValue(never);
  const s = store();
  await s.dispatch(fetchHomeCatalog({})).unwrap();
  expect(s.getState().catalog.loading).toBe(false);
});

test('reuses fresh home data, but refresh and portal changes fetch again', async () => {
  const s = store();
  await s.dispatch(fetchHomeCatalog({}));
  await s.dispatch(fetchHomeCatalog({}));
  expect(service.getHomeSections).toHaveBeenCalledTimes(1);
  await s.dispatch(fetchHomeCatalog({ isRefresh: true }));
  expect(service.getHomeSections).toHaveBeenCalledTimes(2);
  s.dispatch(setPortalMode('all_indian'));
  await s.dispatch(fetchHomeCatalog({}));
  expect(service.getHomeSections).toHaveBeenLastCalledWith('all-indian');
});

test('deduplicates in-flight requests and rejects stale responses after portal changes', async () => {
  let resolve!: (value: typeof emptyCore) => void;
  service.getHomeSections.mockReturnValueOnce(new Promise(r => { resolve = r; }));
  const s = store();
  const first = s.dispatch(fetchHomeCatalog({}));
  await s.dispatch(fetchHomeCatalog({}));
  expect(service.getHomeSections).toHaveBeenCalledTimes(1);
  s.dispatch(setPortalMode('all_indian'));
  await s.dispatch(fetchHomeCatalog({}));
  resolve(emptyCore);
  await first;
  expect(s.getState().catalog.homeLoadedPortal).toBe('all_indian');
});

test('caches even empty successful language results and allows explicit refresh', async () => {
  const s = store();
  await s.dispatch(fetchLanguageContent('all_indian'));
  await s.dispatch(fetchLanguageContent('all_indian'));
  expect(service.getContentNonKannada).toHaveBeenCalledTimes(1);
  await s.dispatch(fetchLanguageContent({ language: 'all_indian', force: true }));
  expect(service.getContentNonKannada).toHaveBeenCalledTimes(2);
});

test('does not cache failed language requests', async () => {
  service.getContentByLanguage.mockRejectedValueOnce(new Error('offline'));
  const s = store();
  await s.dispatch(fetchLanguageContent('kannada'));
  await s.dispatch(fetchLanguageContent('kannada'));
  expect(service.getContentByLanguage).toHaveBeenCalledTimes(2);
});
