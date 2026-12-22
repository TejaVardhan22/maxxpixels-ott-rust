import { CatalogItem, CatalogLanguage, isSeriesCatalogItem } from '../types';
import { BASE_INDIAN_LANGUAGES, MAIN_TYPE_IDS } from '../constants/catalogConstants';

/**
 * Determine the Main Type ID of any CatalogItem
 * 1: Movies, 2: Songs, 3: Shorts, 4: Micro-Drama, 5: Podcasts, 6: Series, 7: AI Cinema
 */
export function getItemMainType(item: CatalogItem): number {
  if (!item) return MAIN_TYPE_IDS.MOVIES;
  if (isSeriesCatalogItem(item)) return MAIN_TYPE_IDS.SERIES;
  const tId = Number((item as any).type_id || item.typeId || (item as any).type || (item as any).video_type || item.videoType || 0);
  const cType = String((item as any).contentType || (item as any).content_type || '').toUpperCase().trim();
  const name = String(item.name || (item as any).title || '').toLowerCase();
  const genres = (item.genres || []).map((g: any) => String(g).toLowerCase());
  const categoryName = String((item as any).category_name || item.categoryName || '').toLowerCase();
  const desc = String(item.description || '').toLowerCase();

  // 0. Explicit Movies (type 1) - prioritize explicit MOVIE content types
  if (cType === 'MOVIE' || cType === 'FILM') {
    return MAIN_TYPE_IDS.MOVIES;
  }

  // 1. AI Cinema (type 7)
  if (
    tId === MAIN_TYPE_IDS.AI_CINEMA ||
    /^AI(?:[_\s-]|$)/.test(cType) ||
    name.startsWith('ai ') ||
    name.includes('ai cinema') ||
    genres.some((g: string) => g.includes('ai cinema') || g === 'ai')
  ) {
    return MAIN_TYPE_IDS.AI_CINEMA;
  }

  // 2. Podcasts (type 5)
  if (
    tId === MAIN_TYPE_IDS.PODCASTS ||
    cType === 'PODCAST' ||
    name.includes('podcast') ||
    categoryName.includes('podcast') ||
    genres.some((g: string) => g.includes('podcast')) ||
    desc.includes('podcast')
  ) {
    return MAIN_TYPE_IDS.PODCASTS;
  }

  // 3. Micro-Drama (type 4)
  if (
    tId === MAIN_TYPE_IDS.MICRO_DRAMA ||
    cType === 'MICRODRAMA' ||
    cType === 'MICRO_DRAMA' ||
    name.includes('micro') ||
    categoryName.includes('micro') ||
    genres.some((g: string) => g.includes('micro')) ||
    desc.includes('micro drama') ||
    desc.includes('micro-drama')
  ) {
    return MAIN_TYPE_IDS.MICRO_DRAMA;
  }

  // 4. Shorts (type 3)
  if (
    tId === MAIN_TYPE_IDS.SHORTS ||
    cType === 'SHORT' ||
    cType === 'SHORT_FILM' ||
    name.includes('short') ||
    categoryName.includes('short') ||
    genres.some((g: string) => g.includes('short')) ||
    desc.includes('short film')
  ) {
    return MAIN_TYPE_IDS.SHORTS;
  }

  // 5. Songs / Music / Albums (type 2)
  if (
    tId === MAIN_TYPE_IDS.SONGS ||
    cType === 'SONG' ||
    cType === 'ALBUM' ||
    cType === 'MUSIC' ||
    cType === 'MUSIC_VIDEO' ||
    name.includes('song') ||
    name.includes('album') ||
    name.includes('audio') ||
    name.includes('jukebox') ||
    categoryName.includes('music') ||
    categoryName.includes('song') ||
    genres.some((g: string) => g.includes('music') || g.includes('song') || g.includes('album'))
  ) {
    return MAIN_TYPE_IDS.SONGS;
  }

  // 6. Series / Shows (type 6)
  if (
    tId === MAIN_TYPE_IDS.SERIES ||
    cType === 'SERIES' ||
    cType === 'SHOW' ||
    name.includes('series') ||
    name.includes('show') ||
    name.includes('season') ||
    categoryName.includes('series') ||
    categoryName.includes('show') ||
    genres.some((g: string) => g.includes('series') || g.includes('show'))
  ) {
    return MAIN_TYPE_IDS.SERIES;
  }

  // 7. Movies (type 1 - default)
  return MAIN_TYPE_IDS.MOVIES;
}

/**
 * Checks if item matches the target Main Type (0 means all types)
 */
export function matchesMainType(item: CatalogItem, targetTypeId: number): boolean {
  if (targetTypeId === MAIN_TYPE_IDS.ALL) return true;
  return getItemMainType(item) === targetTypeId;
}

/**
 * Extracts language name / string from CatalogItem
 */
export function extractLanguageString(item: CatalogItem): string {
  if (!item) return '';
  let lang =
    (item as any).language_name ||
    item.languageName ||
    item.language ||
    item.originalLanguageCode ||
    (item as any).original_language_code ||
    (item as any).originalLanguage ||
    (item as any).original_language ||
    '';
  if (Array.isArray((item as any).languages) && (item as any).languages.length > 0) {
    const primary = (item as any).languages[0];
    if (typeof primary === 'string') lang = primary;
    else if (primary?.name || primary?.code) lang = primary.name || primary.code;
  }
  if (typeof lang === 'object' && lang !== null) {
    lang = lang.name || lang.code || lang.language || '';
  }
  return String(lang || '').toLowerCase().trim();
}

const NON_KANNADA_LANG_IDS = new Set([2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 99]);
const KANNADA_LANG_IDS = new Set([1, 6]);
const catalogLanguageAliases = new Map(
  BASE_INDIAN_LANGUAGES.flatMap(({ code, name }) => [[code, code], [name.toLowerCase(), code]])
);
for (const [alias, code] of [
  ['kan', 'kn'], ['od', 'or'], ['oriya', 'or'], ['ori', 'or'],
  ['english', 'en'], ['urdu', 'ur'], ['bhojpuri', 'bho'],
]) {
  catalogLanguageAliases.set(alias, code);
}

export function resolveCatalogLanguage(value: string, languages: CatalogLanguage[] = []): string {
  const key = value.trim().toLowerCase();
  if (!key) return '';
  const entry = languages.find((language) =>
    [language.code, language.name].some((label) => label?.trim().toLowerCase() === key)
  );
  const name = entry?.name.trim().toLowerCase() ?? '';
  const code = entry?.code?.trim().toLowerCase() ?? '';
  return catalogLanguageAliases.get(name) || catalogLanguageAliases.get(code) ||
    catalogLanguageAliases.get(key) || code || key;
}

function getItemLanguageKey(item: CatalogItem, languages: CatalogLanguage[]): string {
  const explicit = String(item.originalLanguageCode || (item as any).original_language_code ||
    (item as any).language_code || extractLanguageString(item)).trim().toLowerCase();
  if (explicit && !['unknown', 'und', 'n/a', 'null'].includes(explicit) && !/^\d+$/.test(explicit)) {
    return resolveCatalogLanguage(explicit, languages);
  }
  const id = Number(item.languageId || item.language_id || (item as any).language?.id || explicit);
  const entry = id ? languages.find((language) => language.id === id) : undefined;
  return entry ? resolveCatalogLanguage(entry.code || entry.name, languages) : '';
}

// Descriptive metadata remains a fallback for older content without a language.
const NON_KANNADA_WORD_REGEX = /\b(telugu|tamil|hindi|malayalam|bengali|marathi|punjabi|gujarati|odia|oriya|assamese|english)\b/i;

export function isKannadaCatalogItem(item: CatalogItem, languages: CatalogLanguage[] = []): boolean {
  if (!item) return false;
  const key = getItemLanguageKey(item, languages);
  if (key) return key === 'kn';

  const id = Number(item.languageId || item.language_id || (item as any).language?.id || extractLanguageString(item));
  if (KANNADA_LANG_IDS.has(id)) return true;
  if (NON_KANNADA_LANG_IDS.has(id)) return false;

  const metadata = `${item.name || ''} ${item.description || ''} ${item.categoryName || ''} ${(item.genres || []).join(' ')}`;
  return !NON_KANNADA_WORD_REGEX.test(metadata);
}

export function isNonKannadaCatalogItem(item: CatalogItem, languages: CatalogLanguage[] = []): boolean {
  return Boolean(item) && !isKannadaCatalogItem(item, languages);
}

export function matchesIndianSubLanguage(
  item: CatalogItem,
  targetLang: string,
  languages: CatalogLanguage[] = []
): boolean {
  const target = targetLang.trim().toLowerCase();
  if (!target || ['all', 'all_indian', 'all-indian'].includes(target)) {
    return isNonKannadaCatalogItem(item, languages);
  }
  return getItemLanguageKey(item, languages) === resolveCatalogLanguage(target, languages);
}

/**
 * Returns formatted release year string for UI badges/metadata
 */
export function formatReleaseYear(item: CatalogItem): string {
  if (!item) return '';
  if (item.releaseYear) return String(item.releaseYear).trim();
  if (typeof item.releaseDate === 'string') {
    const match = item.releaseDate.match(/\b(19|20)\d{2}\b/);
    if (match) return match[0];
  }
  return '';
}

/**
 * Formats duration seconds to e.g. "124 min" or "2h 4m"
 */
export function formatDurationMinutes(seconds?: number): string {
  if (!seconds || seconds <= 0) return '';
  const mins = Math.floor(seconds / 60);
  return `${mins} min`;
}
