import { test } from 'node:test';
import assert from 'node:assert/strict';
import { isPublicCatalogPath } from './publicCatalogRoutes.ts';

test('public catalogue and title metadata are visible to guests', () => {
  for (const path of ['/', '/movies', '/movies/example', '/shows/example/12', '/kannada/movie', '/all-indian', '/about', '/search', '/genres/action', '/details/1/1/12/test']) {
    assert.equal(isPublicCatalogPath(path), true, path);
  }
});

test('playback, purchases, private and ambiguous routes stay gated', () => {
  for (const path of ['/watch/12', '/movies/example/watch', '/movies/example/12/watch', '/movies/watch/12', '/shows/example/%77atch', '/stream/watch/12', '/player/12', '/paymentsuccess', '/subscription', '/wallet', '/kannada/subscription', '/kannada/watchlist', '/profile', '/alice/myspace', '/channels/live', '/unknown', '/movies/%2fwatch', '/%zz']) {
    assert.equal(isPublicCatalogPath(path), false, path);
  }
});
