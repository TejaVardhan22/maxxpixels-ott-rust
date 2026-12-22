import { AppConfig } from '../core/config';

export interface User {
  id?: number;
  fullName?: string;
  userName?: string;
  email?: string;
  mobileNumber?: string;
  phoneNumber?: string;
  dateOfBirth?: string;
  dob?: string;
  profession?: string;
  pincode?: string;
  image?: string;
  isBuy?: number;
  packageName?: string;
  expiryDate?: string;
  walletAmount?: any;
  referenceCode?: string;
  createdAt?: string;
  authToken?: string;
}

export function parseUser(json: any): User {
  let pkgName: string | undefined;
  if (json.package_name) {
    pkgName = String(json.package_name);
  } else if (json.packageName) {
    pkgName = String(json.packageName);
  } else if (json.package_title) {
    pkgName = String(json.package_title);
  } else if (json.packageTitle) {
    pkgName = String(json.packageTitle);
  } else if (json.plan_name) {
    pkgName = String(json.plan_name);
  } else if (json.planName) {
    pkgName = String(json.planName);
  } else if (json.subscription?.planName) {
    pkgName = String(json.subscription.planName);
  } else if (json.subscription?.plan?.name) {
    pkgName = String(json.subscription.plan.name);
  } else if (json.current_package) {
    pkgName = String(json.current_package);
  } else if (json.package) {
    if (typeof json.package === 'string' && json.package) {
      pkgName = json.package;
    } else if (typeof json.package === 'object' && json.package.name) {
      pkgName = String(json.package.name);
    }
  }

  let isBuyVal: number | undefined;
  const rawIsBuy =
    json.isBuy ??
    json.is_buy ??
    json.is_buy_package ??
    json.isSubscribed ??
    json.is_subscribed ??
    json.subscribed ??
    (json.subscription?.status === 'ACTIVE' ? 1 : undefined);

  if (rawIsBuy !== undefined && rawIsBuy !== null) {
    if (typeof rawIsBuy === 'boolean') {
      isBuyVal = rawIsBuy ? 1 : 0;
    } else if (typeof rawIsBuy === 'number') {
      isBuyVal = rawIsBuy;
    } else if (typeof rawIsBuy === 'string') {
      isBuyVal = parseInt(rawIsBuy, 10) || (rawIsBuy.toLowerCase() === 'true' ? 1 : 0);
    }
  }

  const expDate =
    json.expiryDate ??
    json.expiry_date ??
    json.expire_date ??
    json.end_date ??
    json.endDate ??
    json.subscription?.endDate ??
    json.subscription?.end_date ??
    json.package_expiry_date ??
    json.exp_date ??
    json.user_expiry_date;

  const dob = json.date_of_birth || json.dateOfBirth || json.dob || undefined;
  const prof = json.profession || undefined;
  const pincodeVal = json.pincode || json.pin_code || json.postal_code || undefined;

  return {
    id: json.id ? parseInt(String(json.id), 10) : undefined,
    fullName: json.full_name || json.fullName || json.name || undefined,
    userName: json.user_name || undefined,
    email: json.email || undefined,
    mobileNumber: json.mobile_number || json.mobile || json.phoneNumber || json.phone_number || json.phone || undefined,
    phoneNumber: json.phoneNumber || json.phone_number || json.mobile_number || json.mobile || json.phone || undefined,
    dateOfBirth: dob,
    dob: dob,
    profession: prof,
    pincode: pincodeVal,
    image: AppConfig.normalizeMediaUrl(json.image || json.avatarUrl || json.avatar_url),
    isBuy: isBuyVal !== undefined ? isBuyVal : 0,
    packageName: pkgName,
    expiryDate: expDate ? String(expDate) : undefined,
    walletAmount: json.wallet_amount,
    referenceCode: json.reference_code || json.referenceCode || undefined,
    createdAt: json.created_at || json.createdAt || undefined,
    authToken: json.auth_token || json.authToken || json.token || undefined,
  };
}

export interface CatalogCastMember {
  id?: number;
  name?: string;
  image?: string;
  type?: string;
  personalInfo?: string;
}

export interface CatalogEpisode {
  id: number;
  title: string;
  episodeNumber: number;
  rentPrice?: number;
  validityHours?: number;
  thumbnailUrl?: string;
  description?: string;
  durationSeconds?: number;
}
export interface CatalogSeason {
  id: number;
  title: string;
  seasonNumber: number;
  episodes: CatalogEpisode[];
}

export interface CatalogItem {
  episodeId?: number;
  seasons?: CatalogSeason[];
  id: number | string;
  slug?: string;
  typeId: number;
  videoType: number;
  contentTypeId?: number;
  contentType?: string;
  subVideoType?: number;
  name: string;
  thumbnail?: string;
  landscape?: string;
  image?: string;
  description?: string;
  releaseDate?: string;
  releaseYear?: string;
  maturityRating?: string;
  language?: string;
  originalLanguageCode?: string;
  languageName?: string;
  languageId?: number;
  language_id?: number;
  genres?: string[];
  logoImage?: string;
  categoryName?: any;
  videoDuration?: number;
  stopTime?: number;
  percentage?: number;
  isPremium?: number;
  isRent?: number;
  is_rent?: number;
  isRented?: number;
  is_rented?: number;
  rentPrice?: number;
  rentDay?: number;
  rentValidityHours?: number;
  rentCurrency?: string;
  rentBuy?: number;
  rentExpiryDate?: string;
  monetization?: string;
  cast?: CatalogCastMember[];
  videoUrl?: string;
  streamUrl?: string;
  masterPlaylistUrl?: string;
  videoAssetId?: string;
  video320Url?: string;
  video480Url?: string;
  video720Url?: string;
  video1080Url?: string;
  video2kUrl?: string;
  video4kUrl?: string;
  trailerUrl?: string;
  viewCount?: number;
  isTrending?: boolean;
  createdAt?: string;
  scheduledPublishAt?: string;
  status?: string;
}

// Keep one shared series discriminator for details, filters and legacy API rows.
export function isSeriesCatalogItem(value: any): boolean {
  if (!value) return false;
  const normalized = (raw: any) => String(typeof raw === 'object' && raw !== null ? raw.slug || raw.code || raw.name || '' : raw ?? '').toUpperCase().replace(/[\s_-]+/g, '');
  const series = new Set(['SERIES','WEBSERIES','TVSERIES','SHOW','SHOWS','TVSHOW','TVSHOWS','WEBSHOW','WEBSHOWS']);
  if (value.isSeries === true || value.is_series === true || Number(value.isSeries ?? value.is_series) === 1 ||
      [value.contentType, value.content_type, value.type].some(raw => series.has(normalized(raw))) ||
      (Array.isArray(value.seasons) && value.seasons.length > 0) || (Array.isArray(value.season) && value.season.length > 0)) return true;
  if ([value.contentType, value.content_type, value.type].some(raw => /^[A-Z]+$/.test(normalized(raw)))) return false;
  // Legacy typeId 6 identifies shows; videoType alone is not authoritative (2 is music on mobile).
  return Number(value.typeId ?? value.type_id ?? value.videoType ?? value.video_type) === 6;
}

export function parseCatalogEpisodes(raw: any): CatalogEpisode[] {
  const rows = Array.isArray(raw) ? raw : [raw?.episodes, raw?.items, raw?.data, raw?.result].find(Array.isArray) || [];
  const seen = new Set<number>();
  return rows.filter((episode: any) => episode && (!episode.status || String(episode.status).toUpperCase() === 'PUBLISHED')).map((episode: any) => ({
    id: Number(episode.id ?? episode.episodeId ?? episode.episode_id),
    title: String(episode.title || episode.name || ''),
    episodeNumber: Number(episode.episodeNumber ?? episode.episode_number ?? 1),
    rentPrice: Number(episode.rentPrice ?? episode.rent_price ?? 0),
    validityHours: Number(episode.validityHours ?? episode.validity_hours ?? 0),
    thumbnailUrl: AppConfig.normalizeMediaUrl(episode.thumbnailUrl || episode.thumbnail_url || episode.stillImageUrl || episode.still_image_url || episode.landscape || episode.image),
    description: episode.description || episode.synopsis,
    durationSeconds: Number(episode.durationSeconds ?? episode.duration_seconds ?? (Number(episode.durationMinutes ?? episode.duration_minutes ?? 0) * 60)),
  })).filter((episode: CatalogEpisode) => Number.isSafeInteger(episode.id) && episode.id > 0 && !seen.has(episode.id) && Boolean(seen.add(episode.id)))
    .sort((a: CatalogEpisode, b: CatalogEpisode) => a.episodeNumber - b.episodeNumber || a.id - b.id);
}

export function parseCatalogItem(json: any): CatalogItem {
  let castList: CatalogCastMember[] | undefined;
  if (Array.isArray(json.cast)) {
    castList = json.cast.map((c: any) => ({
      id: c.id ? parseInt(String(c.id), 10) : undefined,
      name: c.name,
      image: AppConfig.normalizeMediaUrl(c.image || c.imageUrl || c.image_url, c.updatedAt || c.updated_at),
      type: c.type,
      personalInfo: c.personal_info || c.personalInfo,
    }));
  }

  const rawThumb =
    json.thumbnail ||
    json.posterUrl ||
    json.poster_url ||
    json.poster ||
    json.image ||
    json.imageUrl ||
    json.image_url;
  const rawLand =
    json.landscape ||
    json.backdropUrl ||
    json.backdrop_url ||
    json.landscapeUrl ||
    json.landscape_url ||
    json.landscapeImageUrl ||
    json.landscape_image_url ||
    json.bannerUrl ||
    json.banner_url ||
    json.bannerImageUrl ||
    json.banner_image_url ||
    json.banner;
  const rawImg =
    json.image ||
    json.imageUrl ||
    json.image_url ||
    json.posterUrl ||
    json.poster_url ||
    json.poster ||
    json.thumbnail;
  const versionKey = json.updatedAt || json.updated_at || json.version;

  const rawStream =
    json.streamUrl ||
    json.stream_url ||
    json.videoUrl ||
    json.video_url ||
    json.movie?.videoAssetId ||
    json.movie?.video_asset_id ||
    json.movie?.videoUrl ||
    json.movie?.video_url ||
    json.movie?.streamUrl ||
    json.movie?.stream_url ||
    json.movie?.masterPlaylistUrl ||
    json.movie?.master_playlist_url ||
    json.episodes?.[0]?.videoAssetId ||
    json.episodes?.[0]?.videoUrl ||
    json.episodes?.[0]?.streamUrl ||
    json.seasons?.[0]?.episodes?.[0]?.videoAssetId ||
    json.seasons?.[0]?.episodes?.[0]?.videoUrl ||
    json.video4kUrl ||
    json.video_4k_url ||
    json.video_4k ||
    json.video2kUrl ||
    json.video_2k_url ||
    json.video_2k ||
    json.video1080Url ||
    json.video_1080_url ||
    json.video_1080 ||
    json.video720Url ||
    json.video_720_url ||
    json.video_720 ||
    json.video480Url ||
    json.video_480_url ||
    json.video_480 ||
    json.video320Url ||
    json.video_320_url ||
    json.video320 ||
    json.masterPlaylistUrl ||
    json.master_playlist_url ||
    json.videoAssetId ||
    json.video_asset_id ||
    json.rawVideoUrl ||
    json.raw_video_url ||
    json.trailerUrl ||
    json.trailer_url;

  let parsedTypeId = parseInt(String(json.type_id || json.typeId || 0), 10);
  const rawContentType = json.contentType ?? json.content_type ?? json.type ?? json.video_type;
  let ctUpper = String(typeof rawContentType === 'object' && rawContentType
    ? rawContentType.slug || rawContentType.code || rawContentType.name || ''
    : rawContentType || '').toUpperCase().trim();
  const isSeries = isSeriesCatalogItem(json);
  if (isSeries) ctUpper = 'SERIES';

  if (ctUpper === 'MOVIE' || ctUpper === 'FILM') {
    parsedTypeId = 1;
  } else if (ctUpper === 'ALBUM' || ctUpper === 'SONG' || ctUpper === 'MUSIC' || ctUpper === 'MUSIC_VIDEO') {
    parsedTypeId = 2;
  } else if (ctUpper === 'SHORT_FILM' || ctUpper === 'SHORT' || ctUpper === 'SHORTS') {
    parsedTypeId = 3;
  } else if (ctUpper === 'MICRODRAMA' || ctUpper === 'MICRO_DRAMA') {
    parsedTypeId = 4;
  } else if (ctUpper === 'PODCAST' || ctUpper === 'PODCASTS') {
    parsedTypeId = 5;
  } else if (ctUpper === 'SERIES' || ctUpper === 'SHOW' || ctUpper === 'SHOWS') {
    parsedTypeId = 6;
  } else if (/^AI(?:[_\s-]|$)/.test(ctUpper)) {
    parsedTypeId = 7;
  } else if (!parsedTypeId || parsedTypeId === 0) {
    parsedTypeId = 1;
  }

  const rawId = json.id ?? json.video_id ?? json.videoId ?? json.content_id ?? json.contentId ?? json.resource_id ?? json.show_id;
  let parsedId: number | string = 0;
  if (typeof rawId === 'number' && Number.isFinite(rawId)) {
    parsedId = rawId;
  } else if (typeof rawId === 'string' && rawId.trim() !== '' && rawId !== 'NaN' && rawId !== 'undefined') {
    const n = Number(rawId);
    parsedId = Number.isFinite(n) && n > 0 && !rawId.includes('-') ? n : rawId.trim();
  }

  const rawVideoType = json.video_type ?? json.videoType;
  let parsedVideoType = typeof rawVideoType === 'number' && Number.isFinite(rawVideoType) ? rawVideoType : parseInt(String(rawVideoType ?? 1), 10);
  if (ctUpper === 'MOVIE' || ctUpper === 'FILM') {
    parsedVideoType = 1;
  } else if (parsedTypeId > 0) {
    parsedVideoType = parsedTypeId;
  }
  if (!Number.isFinite(parsedVideoType) || parsedVideoType <= 0) parsedVideoType = 1;

  const rawSlug = json.slug || (typeof rawId === 'string' && isNaN(Number(rawId)) ? rawId : undefined);

  const rawReleaseDate = String(json.release_date || json.releaseDate || '').trim();
  const cleanReleaseDate =
    rawReleaseDate && !/^\d{4}$/.test(rawReleaseDate) ? rawReleaseDate : undefined;

  const rawDesc = String(json.description || json.synopsis || json.shortDescription || json.short_description || '').trim();
  const cleanDesc =
    rawDesc && !/^(description here\.{0,3}|enter description\.{0,3})$/i.test(rawDesc)
      ? rawDesc
      : undefined;

  const mode = String(json.monetization || json.accessType || json.access_type || (json.is_rent || json.isRent ? 'TVOD' : (json.is_premium || json.isPremium ? 'SVOD' : 'AVOD'))).trim().toUpperCase();
  const rentPrice = json.rentPrice ?? json.rent_price ?? json.price;
  return {
    id: parsedId,
    seasons: (Array.isArray(json.seasons) && json.seasons.length ? json.seasons : Array.isArray(json.season) ? json.season : []).filter((season: any) => season && (!season.status || String(season.status).toUpperCase() === 'PUBLISHED')).map((season: any) => ({
      id: Number(season.id ?? season.seasonId ?? season.season_id), title: String(season.title || season.name || ''), seasonNumber: Number(season.seasonNumber ?? season.season_number ?? 1),
      episodes: parseCatalogEpisodes(season.episodes ?? season.episode ?? season.items),
    })).filter((season: CatalogSeason) => Number.isSafeInteger(season.id) && season.id > 0).sort((a: CatalogSeason,b: CatalogSeason) => a.seasonNumber-b.seasonNumber || a.id-b.id),
    slug: rawSlug,
    typeId: parsedTypeId || 1,
    videoType: parsedVideoType,
    contentTypeId: Number(json.contentTypeId ?? json.content_type_id ?? rawContentType?.id) || undefined,
    contentType: ctUpper || undefined,
    subVideoType: json.sub_video_type || json.subVideoType ? parseInt(String(json.sub_video_type || json.subVideoType), 10) : undefined,
    name: json.name || json.title || '',
    thumbnail: AppConfig.normalizeMediaUrl(rawThumb, versionKey),
    landscape: AppConfig.normalizeMediaUrl(rawLand, versionKey),
    image: AppConfig.normalizeMediaUrl(rawImg, versionKey),
    description: cleanDesc,
    releaseDate: cleanReleaseDate,
    releaseYear: String(json.release_year || json.releaseYear || '').trim() || undefined,
    maturityRating: json.maturity_rating || json.age_rating || json.ageRating,
    language: typeof json.language === 'string' ? json.language : (json.language?.name || json.language_name || json.original_language_code || json.originalLanguageCode),
    originalLanguageCode: json.originalLanguageCode || json.original_language_code || (typeof json.language === 'object' ? json.language?.code : undefined),
    languageName: json.language_name || json.languageName || (typeof json.language === 'object' ? json.language?.name : (typeof json.language === 'string' ? json.language : undefined)),
    languageId: json.language_id || json.languageId || (typeof json.language === 'object' ? json.language?.id : undefined) ? parseInt(String(json.language_id || json.languageId || json.language?.id), 10) : undefined,
    language_id: json.language_id || json.languageId || (typeof json.language === 'object' ? json.language?.id : undefined) ? parseInt(String(json.language_id || json.languageId || json.language?.id), 10) : undefined,
    genres: Array.isArray(json.genres) ? json.genres.map((genre: any) => typeof genre === 'string' ? genre : genre.name).filter(Boolean) : [],
    logoImage: AppConfig.normalizeMediaUrl(json.logo_image || json.logoImageUrl),
    categoryName: json.category_name || json.categoryName || json.category?.name,
    videoDuration: json.duration_seconds || json.durationSeconds || json.video_duration ? parseInt(String(json.duration_seconds || json.durationSeconds || json.video_duration), 10) : undefined,
    stopTime: json.stop_time || json.stopTime || json.position_seconds || json.positionSeconds ? parseInt(String(json.stop_time || json.stopTime || json.position_seconds || json.positionSeconds), 10) : undefined,
    percentage: json.percentage !== undefined && json.percentage !== null ? parseFloat(String(json.percentage)) : undefined,
    isPremium: json.is_premium || json.isPremium || json.premium ? 1 : 0,
    isRent: mode === 'TVOD' ? 1 : 0,
    is_rent: mode === 'TVOD' ? 1 : 0,
    isRented: (json.is_rented === 1 || json.isRented === 1 || json.is_rented === true || json.isRented === true || json.rent_buy === 1 || json.rentBuy === 1 || json.rent_buy === true || json.rentBuy === true) ? 1 : 0,
    is_rented: (json.is_rented === 1 || json.isRented === 1 || json.is_rented === true || json.isRented === true || json.rent_buy === 1 || json.rentBuy === 1 || json.rent_buy === true || json.rentBuy === true) ? 1 : 0,
    rentBuy: (json.is_rented === 1 || json.isRented === 1 || json.is_rented === true || json.isRented === true || json.rent_buy === 1 || json.rentBuy === 1 || json.rent_buy === true || json.rentBuy === true) ? 1 : 0,
    rentExpiryDate: json.rent_expiry_date || json.rentExpiryDate || json.expiresAt || json.validUntil ? String(json.rent_expiry_date || json.rentExpiryDate || json.expiresAt || json.validUntil) : undefined,
    monetization: mode,
    rentPrice: mode === 'TVOD' && rentPrice != null && Number.isFinite(Number(rentPrice)) ? Number(rentPrice) : undefined,
    rentDay: Number(json.rentDay ?? json.rent_day) || undefined,
    rentValidityHours: Number(json.validityHours ?? json.validity_hours ?? json.rentalDurationHours ??
      json.rental_duration_hours ?? json.rentValidityHours) || undefined,
    rentCurrency: typeof json.currency === 'string' ? json.currency : undefined,
    cast: castList,
    videoUrl: rawStream ? AppConfig.normalizeMediaUrl(rawStream) : undefined,
    streamUrl: rawStream ? AppConfig.normalizeMediaUrl(rawStream) : undefined,
    masterPlaylistUrl: json.masterPlaylistUrl || json.master_playlist_url,
    videoAssetId: json.videoAssetId || json.video_asset_id || json.movie?.videoAssetId || json.movie?.video_asset_id,
    video320Url: json.video320Url || json.video_320_url,
    video480Url: json.video480Url || json.video_480_url,
    video720Url: json.video720Url || json.video_720_url,
    video1080Url: json.video1080Url || json.video_1080_url,
    video2kUrl: json.video2kUrl || json.video_2k_url,
    video4kUrl: json.video4kUrl || json.video_4k_url,
    trailerUrl: json.trailerUrl || json.trailer_url,
    viewCount: Number(json.view_count ?? json.viewCount ?? 0) || 0,
    isTrending: Boolean(json.is_trending === true || json.isTrending === true || json.is_trending === 1 || json.isTrending === 1),
    createdAt: json.created_at || json.createdAt ? String(json.created_at || json.createdAt) : undefined,
    scheduledPublishAt:
      json.scheduled_publish_at || json.scheduledPublishAt
        ? String(json.scheduled_publish_at || json.scheduledPublishAt)
        : undefined,
    status: json.status ? String(json.status) : undefined,
  };
}

export function getPosterUrl(item: CatalogItem): string {
  if (!item) return '';
  const raw =
    item.thumbnail ||
    (item as any).posterUrl ||
    (item as any).poster_url ||
    (item as any).poster ||
    item.image ||
    (item as any).imageUrl ||
    (item as any).image_url ||
    item.landscape ||
    (item as any).landscapeImageUrl ||
    (item as any).backdropUrl;
  return AppConfig.normalizeMediaUrl(raw) || '';
}

export function getBackgroundUrl(item: CatalogItem): string {
  if (!item) return '';
  const raw =
    item.landscape ||
    (item as any).landscapeImageUrl ||
    (item as any).landscape_image_url ||
    (item as any).backdropUrl ||
    (item as any).backdrop_url ||
    (item as any).bannerUrl ||
    (item as any).banner_url ||
    (item as any).banner ||
    item.thumbnail ||
    (item as any).posterUrl ||
    (item as any).poster ||
    item.image;
  return AppConfig.normalizeMediaUrl(raw) || '';
}

export interface CatalogContentType {
  id: number;
  name: string;
  slug: string;
  displayOrder?: number;
}

export type HomeTypeId = number | `content-type:${number}`;

export interface HomeBanner extends CatalogItem {
  pageSlug: string;
  displayOrder: number;
}

export interface CatalogCategory {
  id: number;
  typeId: number;
  name: string;
  image?: string;
}

export interface CatalogLanguage {
  id: number;
  name: string;
  code?: string;
  image?: string;
  isActive?: boolean;
}

export interface HomeSection {
  portalScope?: string;
  slug?: string;
  landscape?: boolean;
  square?: boolean;
  sectionType?: string;
  targetAudience?: string;
  id: number;
  videoType: number;
  title: string;
  data: CatalogItem[];
}

export interface SubscriptionPlan {
  id: string;
  name: string;
  description?: string;
  priceInPaise: number;
  currency: string;
  billingCycle: string;
  maxScreens: number;
  maxResolution: string;
  offlineDownloads: boolean;
  autopayEnabled: boolean;
  isAutopayEligible: boolean;
  razorpayPlanId?: string;
  singleUseOnly: boolean;
  alreadyUsed?: boolean;
  isActive: boolean;
  sortOrder: number;
}

export function parseSubscriptionPlan(json: any): SubscriptionPlan {
  const calculatedPaise = json.price_in_paise != null ? Math.round(Number(json.price_in_paise)) : Math.round(Number(json.price || 0) * 100);

  let nameVal = json.name || json.title || json.package_title || 'VIP Membership';

  let desc = json.description as string | undefined;
  if (typeof desc === 'string' && /updated\s+from\s+admin\s+portal/i.test(desc)) {
    desc = undefined;
  }
  if ((!desc || desc.length === 0) && Array.isArray(json.data)) {
    const features = json.data
      .map((e: any) => (typeof e === 'object' && e ? (e.package_title || e.title || e.name || '') : ''))
      .filter((s: string) => s.length > 0 && !/updated\s+from\s+admin\s+portal/i.test(s))
      .join(' • ');
    if (features) desc = features;
  }

  const isAutopay = Boolean(
    json.isAutopayEligible === true ||
    json.is_autopay_eligible === true ||
    json.autopayEnabled === true ||
    json.autopay_enabled === true ||
    json.isAutopay === true ||
    json.is_autopay === true ||
    json.autopay === true ||
    json.is_autopay_eligible === 1 ||
    json.autopay_enabled === 1 ||
    json.is_autopay === 1
  );

  return {
    id: String(json.id ?? ''),
    name: String(nameVal),
    description: desc,
    priceInPaise: Number.isFinite(calculatedPaise) ? calculatedPaise : 0,
    currency: json.currency ? String(json.currency) : 'INR',
    billingCycle: String(
      json.billing_period ||
      json.billingPeriod ||
      json.billing_cycle ||
      json.billingCycle ||
      (json.time && (json.type || json.time_type) ? `${json.time} ${json.type || json.time_type}` : '') ||
      json.type ||
      json.time_type ||
      (json.time ? `${json.time} month` : '') ||
      'MONTHLY'
    ),
    maxScreens: Number(json.maxConcurrentStreams || json.maxDevices || json.max_screens || 1),
    maxResolution: String(json.maxResolution || json.max_resolution || ''),
    offlineDownloads: json.downloadsEnabled === true || json.offline_downloads === true || json.offline_downloads === 1,
    autopayEnabled: isAutopay,
    isAutopayEligible: isAutopay,
    razorpayPlanId: json.razorpayPlanId || json.razorpay_plan_id || undefined,
    singleUseOnly: Boolean(
      json.singleUseOnly === true ||
      json.single_use_only === true ||
      json.singleUseOnly === 1 ||
      json.single_use_only === 1 ||
      String(json.singleUseOnly ?? json.single_use_only ?? '').toLowerCase() === 'true'
    ),
    alreadyUsed: Boolean(
      json.alreadyUsed === true ||
      json.already_used === true ||
      json.alreadyUsed === 1 ||
      json.already_used === 1
    ),
    isActive: json.is_active === true || json.status === 1 || json.is_active === undefined,
    sortOrder: json.sort_order ? parseInt(String(json.sort_order), 10) : 0,
  };
}

export function formatBillingCycle(cycle: any): string {
  if (cycle === null || cycle === undefined || cycle === '') return 'month';
  const str = String(cycle).trim();
  if (!str) return 'month';
  const clean = str.toUpperCase().replace(/\s+/g, '_');
  if (clean.includes('ANNUAL') || clean.includes('YEAR') || clean === '12' || clean === '365') return 'year';
  if (clean === 'MONTHLY' || clean === 'MONTH_1' || clean === '1_MONTH' || clean === '1MONTH' || clean === 'MONTH') return 'month';
  if (clean === 'QUARTERLY' || clean === 'MONTH_3' || clean === '3_MONTHS' || clean === '3MONTHS' || clean === '3' || clean === '90') return '3 months';
  if (
    clean === 'HALF_YEARLY' ||
    clean === 'SEMI_ANNUAL' ||
    clean === 'BIANNUAL' ||
    clean === 'BI_ANNUAL' ||
    clean === 'MONTH_6' ||
    clean === '6_MONTHS' ||
    clean === '6MONTHS' ||
    clean === '6_MONTH' ||
    clean === 'SIX_MONTHS' ||
    clean === '6' ||
    clean === '180'
  ) return '6 months';
  if (clean === 'WEEKLY' || clean === 'DAY_7' || clean === '7_DAYS' || clean === '7DAYS' || clean === '7') return 'week';
  if (clean === 'DAILY' || clean === 'DAY_1' || clean === '1_DAY' || clean === '1DAY' || clean === '1') return 'day';
  if (clean === 'ONE_TIME' || clean === 'LIFETIME') return 'lifetime';

  const m = clean.match(/^MONTH_?(\d+)$/) || clean.match(/^(\d+)_?MONTHS?$/);
  if (m) return `${m[1]} months`;
  const d = clean.match(/^DAY_?(\d+)$/) || clean.match(/^(\d+)_?DAYS?$/);
  if (d) return `${d[1]} days`;
  const y = clean.match(/^YEAR_?(\d+)$/) || clean.match(/^(\d+)_?YEARS?$/);
  if (y) return `${y[1]} years`;

  return str.toLowerCase().replace(/_/g, ' ');
}

export interface AdminPage {
  id: number;
  title: string;
  subtitle: string;
  description: string;
  icon?: string;
}

export interface PlaybackConfig {
  ads: import('../services/adPlayback').PlaybackAd[];
  streamUrl: string;
  adSessionId?: string;
  adMarkers: number[];
  isHls: boolean;
  /** Authorized playback session token from POST /video/play (heartbeat/stop). */
  sessionToken?: string;
  /** Catalogue id the session was authorized for. */
  contentId?: number | string;
  episodeId?: number;
  showAds?: boolean;
}
