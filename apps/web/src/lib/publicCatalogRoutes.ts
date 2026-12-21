// Public editorial/catalogue routes allow ordinary visitors and ad crawlers
// to see the same titles. Playback, billing and user-scoped pages stay gated.
const LANGUAGES = new Set([
  'all', 'all-indian', 'non-kannada', 'ai', 'kannada', 'hindi', 'telugu',
  'tamil', 'malayalam', 'marathi', 'bengali', 'punjabi', 'gujarati',
  'odia', 'oriya', 'assamese', 'urdu', 'bhojpuri', 'tulu', 'konkani',
  'english', 'sanskrit', 'manipuri', 'nepali', 'kashmiri', 'sindhi',
  'santali', 'maithili', 'dogri', 'bodo', 'khasi', 'kodava',
  'kn', 'hi', 'te', 'ta', 'ml', 'mr', 'bn', 'pa', 'gu', 'or', 'as', 'ur', 'en',
]);
const CONTENT_TYPES = new Set([
  'movie', 'movies', 'album', 'albums', 'music', 'songs', 'short_film',
  'short-films', 'shorts', 'microdrama', 'micro-drama', 'podcast',
  'podcasts', 'series', 'web-series', 'shows',
]);

export function isPublicCatalogPath(pathname: string | null): boolean {
  if (!pathname) return false;
  if (pathname === '/') return true;
  let segments: string[];
  try {
    segments = pathname.split('/').filter(Boolean).map(decodeURIComponent);
  } catch {
    return false;
  }
  // These segments can resolve to a watch route even under a title prefix.
  if (segments.some(s => !s || s.includes('/') || s === 'watch' || s === 'player' || s === 'stream')) return false;
  const [root, child] = segments;
  const count = segments.length;
  if (['about', 'search', 'genres', 'languages', 'cast', 'movies', 'shows'].includes(root) && count === 1) return true;
  if (['movie', 'series', 'title', 'genres', 'languages', 'cast', 'category', 'sections'].includes(root) && count === 2) return true;
  if (['movies', 'shows'].includes(root) && (count === 2 || (count === 3 && /^\d+$/.test(segments[2])))) return true;
  if (root === 'details' && (count === 4 || count === 5)) return true;
  return LANGUAGES.has(root) && (count === 1 || (count === 2 && CONTENT_TYPES.has(child)));
}
