import { MAIN_TYPE_IDS } from '../constants/catalogConstants';
import { buildHomeContentTypes, getHomeContentTypeId, matchesHomeContentType } from './homeContentTypes';
import type { CatalogItem } from '../types';

test('restored Web Series taxonomy remains distinct from backend IDs and stale movie assignments', () => {
  const types = buildHomeContentTypes([{id: 3, name:'Movies',slug:'movie'}, {id: 7,name:'Web Series',slug:'series'}]);
  expect(types.find(t => t.slug === 'series')).toMatchObject({id: MAIN_TYPE_IDS.SERIES, backendId:7,label:'Web Series'});
  const item: CatalogItem = {id:136,name:'Sunday Funday',typeId:1,videoType:1,contentType:'SERIES',contentTypeId:3};
  expect(getHomeContentTypeId(item,types)).toBe(MAIN_TYPE_IDS.SERIES);
  expect(matchesHomeContentType(item,MAIN_TYPE_IDS.MOVIES,types)).toBe(false);
});
