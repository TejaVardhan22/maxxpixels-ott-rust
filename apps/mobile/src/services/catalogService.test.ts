import { ApiClient } from './apiClient';
import { CatalogService } from './catalogService';

jest.mock('./apiClient', () => ({ ApiClient: { getApi: jest.fn() } }));
jest.mock('./authService', () => ({ AuthService: {} }));

it('does not manufacture a rail when CMS contains only a personal Continue Watching row', async () => {
  jest.mocked(ApiClient.getApi).mockImplementation(async (path) => {
    if (path === 'cms/sections') return [{ id: 1, title: 'Continue Watching Kannada', slug: 'continue-watching-kannada-9679', section_type: 'CONTINUE_WATCHING' }];
    if (path === 'contents') return [{
      id: 398,
      title: 'Flash Back Party',
      poster_url: 'https://api.maxxpixels.com/api/v1/bunny/posters/flash-back-party.png',
    }];
    return [];
  });

  const result = await CatalogService.getHomeCatalog('kannada');

  expect(ApiClient.getApi).not.toHaveBeenCalledWith('contents', expect.anything());
  expect(result.sections).toMatchObject([
    { sectionType: 'CONTINUE_WATCHING', slug: 'continue-watching-kannada-9679', data: [] },
  ]);
  expect(result.latest).toEqual([]);
});

it('reports a failed CMS request rather than fabricating rails', async () => {
  jest.mocked(ApiClient.getApi).mockImplementation(async (path) => {
    if (path === 'cms/sections') throw new Error('Catalog request timed out');
    return [];
  });

  await expect(CatalogService.getHomeCatalog('all-indian')).rejects.toThrow('Catalog request timed out');
});


it('accepts genuine active CMS sections and rejects disabled, empty or synthetic sections', async () => {
  const items = [{ id: 398, title: 'Flash Back Party' }];
  jest.mocked(ApiClient.getApi).mockResolvedValue([
    { id: 1, title: 'New CMS rail', items },
    { id: 2, active: false, title: 'Disabled', items },
    { id: 3, title: 'Empty', items: [] },
    { id: -1, title: 'Synthetic', items },
    { title: 'Missing ID', items },
  ]);
  const result = await CatalogService.getHomeSections('kannada');
  expect(result.sections.map(s => s.title)).toEqual(['New CMS rail']);
});

it('uses the CMS row type even when a curated title resembles a system row', async () => {
  jest.mocked(ApiClient.getApi).mockResolvedValue({ data: [
    { id: 999, title: 'Continue Watching Picks', sectionType: 'CURATED', items: [{ id: 10, title: 'Movie' }] },
    { id: 45, title: 'Live Channels', section_type: 'LIVE_TV', items: [] },
    { id: 46, title: 'Resume Here', sectionType: 'CONTINUE_WATCHING', items: [] },
  ] });
  const result = await CatalogService.getHomeSections('all-indian');
  expect(result.sections).toMatchObject([
    { sectionType: 'CURATED', data: [{ id: 10 }] },
    { sectionType: 'LIVE_TV', title: 'Live Channels', data: [] },
    { sectionType: 'CONTINUE_WATCHING', title: 'Resume Here', data: [] },
  ]);
});
