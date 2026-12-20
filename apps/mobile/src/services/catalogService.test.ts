import { ApiClient } from './apiClient';
import { CatalogService } from './catalogService';

jest.mock('./apiClient', () => ({ ApiClient: { getApi: jest.fn() } }));
jest.mock('./authService', () => ({ AuthService: {} }));

it('loads published titles when CMS contains only a personal Continue Watching row', async () => {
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

  expect(ApiClient.getApi).toHaveBeenCalledWith('contents', {
    anonymous: true,
    queryParams: { language: 'kannada', size: 100, order_by: 'latest' },
  });
  expect(result.sections).toMatchObject([
    { sectionType: 'CONTINUE_WATCHING', slug: 'continue-watching-kannada-9679', data: [] },
    { title: 'Latest Releases', data: [{ id: 398, name: 'Flash Back Party' }] },
  ]);
  expect(result.latest).toEqual(result.sections[1].data);
});

it('reports a failed public catalog request when there are no CMS sections', async () => {
  jest.mocked(ApiClient.getApi).mockImplementation(async (path) => {
    if (path === 'contents') throw new Error('Catalog request timed out');
    return [];
  });

  await expect(CatalogService.getHomeCatalog('all-indian')).rejects.toThrow('Catalog request timed out');
});
