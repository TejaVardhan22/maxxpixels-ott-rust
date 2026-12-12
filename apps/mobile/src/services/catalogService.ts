import {
  CatalogCategory,
  CatalogContentType,
  CatalogItem,
  CatalogLanguage,
  getBackgroundUrl,
  HomeBanner,
  HomeSection,
  parseCatalogItem,
} from '../types';
import { ApiClient } from './apiClient';
import { AuthService } from './authService';
import { AppConfig } from '../core/config';

export interface HomeCatalogResult {
  banners: HomeBanner[];
  sections: HomeSection[];
  latest: CatalogItem[];
  types: CatalogContentType[];
  categories: CatalogCategory[];
  errors: string[];
}

export class CatalogService {
  public static async getHomeCatalog(lang?: string): Promise<HomeCatalogResult> {
    const errors: string[] = [];
    const queryParams: Record<string, any> = {};
    if (lang) {
      queryParams.language = lang;
    }
    const read = async (path: string, extraParams?: Record<string, any>): Promise<any[]> => {
      try {
        const result = await ApiClient.getApi(path, {
          anonymous: true,
          queryParams: { ...queryParams, ...(extraParams || {}) },
        });
        if (Array.isArray(result)) return result;
        if (result && typeof result === 'object') {
          for (const k of ['result','data','items','banners','sections','categories','genres','languages','contentTypes','content_types']) {
            if (Array.isArray((result as any)[k])) return (result as any)[k];
          }
        }
        throw new Error('Invalid catalog response');
      } catch (error: any) {
        errors.push(error.message || 'Failed to load catalog');
        return [];
      }
    };

    const [bannerRows, sectionRows, categoryRows, typeRows] = await Promise.all([
      read('cms/banners', { platform: 'MOBILE' }),
      read('cms/sections'),
      read('categories'),
      read('content-types'),
    ]);
    const now = Date.now();
    const banners: HomeBanner[] = bannerRows
      .filter((row) => {
        const platform = String(row?.platform || row?.placement || 'ALL').toUpperCase().trim();
        const startsAt = Date.parse(row?.startTime ?? row?.start_time ?? '');
        const endsAt = Date.parse(row?.endTime ?? row?.end_time ?? '');
        return row && row.isActive !== false && row.is_active !== false &&
          (row.platform ? ['ALL', 'MOBILE'].includes(platform) : platform !== 'WEB') &&
          !(startsAt > now) && !(endsAt <= now);
      })
      .map((row) => {
        const mobileArt = row.mobileImageUrl || row.mobile_image_url || row.imageUrl || row.image_url || row.bannerUrl || row.landscapeImageUrl;
        const mapped = this.mapContentToCatalogItem({
          ...row,
          id: row.contentId || row.content_id || row.contentSlug || row.content_slug || 0,
          slug: row.contentSlug || row.content_slug || row.slug,
          landscape: mobileArt,
          landscapeImageUrl: mobileArt,
          bannerUrl: mobileArt,
          thumbnail: mobileArt || row.posterUrl,
          image: mobileArt || row.posterUrl,
        });
        return {
          ...mapped,
          pageSlug: String(row.pageSlug || row.page_slug || 'all'),
          displayOrder: Number(row.displayOrder ?? row.display_order ?? 0),
        };
      })
      .filter((banner) => Boolean(banner.id && getBackgroundUrl(banner)));

    const isContinueWatchingSection = (s: any) => {
      const title = String(s.title || s.name || '').toLowerCase();
      const type = String(s.sectionType || s.section_type || s.type || '').toUpperCase();
      return (
        title.includes('continue watching') ||
        title.includes('continue listening') ||
        type === 'CONTINUE_WATCHING' ||
        s.id === 999
      );
    };

    const sections: HomeSection[] = sectionRows
      .filter((s: any) => s && s.isActive !== false && s.is_active !== false && !isContinueWatchingSection(s))
      .map((section: any, index: number) => {
        const rawItems = Array.isArray(section.items)
          ? section.items
          : Array.isArray(section.data)
          ? section.data
          : [];
        const layout = String(section.layout ?? section.screenLayout ?? section.screen_layout ?? '').trim().toUpperCase();
        return {
          id: Number(section.id || index + 1),
          videoType: Number(section.videoType || 1),
          title: String(section.title || section.name || '').trim(),
          landscape: ['HORIZONTAL', 'LANDSCAPE', 'BANNER'].includes(layout),
          square: layout === 'SQUARE',
          sectionType: String(section.sectionType ?? section.section_type ?? section.type ?? '').trim().toUpperCase(),
          targetAudience: String(section.targetAudience ?? section.target_audience ?? '').trim().toUpperCase(),
          data: rawItems
            .map((item: any) => this.mapContentToCatalogItem(item))
            .filter((item: CatalogItem) => Boolean(item.id && item.name)),
        };
      })
      .filter((section) => section.title && section.data.length > 0);

    const categories = categoryRows.map((category: any) => ({
      id: Number(category.id),
      typeId: Number(category.typeId || 0),
      name: category.name || '',
      image: AppConfig.normalizeMediaUrl(category.imageUrl || category.image),
    }));
    const types = this.parseContentTypes(typeRows);

    // Latest content: prefer sections with "recent" or "new" in title,
    // fallback to first section with data, then try "latest" or "trending"
    const latestItems = (() => {
      const byTitle = sections.find((section) => /recent|new/i.test(section.title))?.data;
      if (byTitle && byTitle.length > 0) return byTitle;
      const firstWithData = sections.find((section) => section.data && section.data.length > 0);
      if (firstWithData?.data && firstWithData.data.length > 0) return firstWithData.data;
      // Also try sections with "latest" or "trending" as alternative
      const altLatest = sections
        .filter((section) => /latest|trending|newly/i.test(section.title))
        .flatMap((section) => section.data);
      if (altLatest && altLatest.length > 0) return altLatest;
      return [];
    })();

    return {
      banners,
      sections,
      categories,
      errors,
      latest: latestItems,
      types,
    };
  }

  public static async getTypeList(): Promise<CatalogContentType[]> {
    try {
      const result = await ApiClient.getApi('content-types');
      return this.parseContentTypes(this.unwrapContentList(result));
    } catch (e) {
      console.warn('getTypeList error:', e);
      return [];
    }
  }

  private static parseContentTypes(rows: any[]): CatalogContentType[] {
    const unique = new Map<number, CatalogContentType>();
    for (const row of rows) {
      const id = Number(row?.id);
      const name = String(row?.name || row?.title || '').trim();
      if (!Number.isSafeInteger(id) || id <= 0 || !name || row.isActive === false || row.is_active === false || unique.has(id)) continue;
      const order = row.displayOrder ?? row.display_order;
      const displayOrder = order == null ? undefined : Number(order);
      unique.set(id, { id, name, slug: String(row.slug || row.code || name), displayOrder: Number.isFinite(displayOrder) ? displayOrder : undefined });
    }
    return Array.from(unique.values()).sort((a, b) =>
      (a.displayOrder ?? Number.MAX_SAFE_INTEGER) - (b.displayOrder ?? Number.MAX_SAFE_INTEGER)
    );
  }

  public static async getContentDetail(itemOrId: any): Promise<CatalogItem | null> {
    const rawId =
      typeof itemOrId === 'object' && itemOrId
        ? itemOrId.id || itemOrId.videoId || itemOrId.contentId || itemOrId.slug
        : itemOrId;
    const cleanId = String(rawId ?? '').trim();

    // REST API fetch
    try {
      if (cleanId && cleanId !== '0' && cleanId !== 'NaN' && cleanId !== 'undefined') {
        const result = await ApiClient.getApi(`catalog/${encodeURIComponent(cleanId)}`, {
          userToken: AuthService.authToken || undefined,
        });
        if (result && typeof result === 'object') {
          const itemData = (result as any).data || (result as any).result || result;
          return this.mapContentToCatalogItem(Array.isArray(itemData) ? itemData[0] : itemData);
        }
      }
    } catch (e) {
      console.warn('getContentDetail error:', e);
    }

    if (typeof itemOrId === 'object' && itemOrId) {
      return parseCatalogItem(itemOrId);
    }
    return null;
  }

  public static async searchContent(query: string): Promise<CatalogItem[]> {
    if (!query || query.trim().length === 0) return [];

    // REST catalog search
    try {
      const results = await ApiClient.getApi('search', { queryParams: { q: query.trim() } });
      if (Array.isArray(results)) {
        return results.map((r: any) => this.mapContentToCatalogItem(r));
      }
    } catch (e) {
      console.warn('searchContent error:', e);
    }
    return [];
  }

  private static unwrapContentList(results: any): any[] {
    if (Array.isArray(results)) return results;
    if (results && typeof results === 'object') {
      for (const k of ['content', 'data', 'result', 'items']) {
        if (Array.isArray(results[k])) return results[k];
      }
    }
    return [];
  }

  public static async getNewAndHot(): Promise<CatalogItem[]> {
    try {
      const [trendingRaw, popularRaw] = await Promise.all([
        ApiClient.getApi('content/trending', { queryParams: { size: 20 } }).catch(() => []),
        ApiClient.getApi('contents', { queryParams: { size: 20, order_by: 'popular' } }).catch(() => []),
      ]);
      const trending = this.unwrapContentList(trendingRaw).map((r: any) => this.mapContentToCatalogItem(r));
      const popular = this.unwrapContentList(popularRaw).map((r: any) => this.mapContentToCatalogItem(r));

      const seen = new Set<string>();
      const merged: CatalogItem[] = [];
      for (const item of [...trending, ...popular]) {
        const key = String(item?.id ?? '').trim();
        if (!key || key === '0' || !item.name || item.name === 'Untitled' || seen.has(key)) continue;
        seen.add(key);
        merged.push(item);
      }
      return merged.sort((a, b) => {
        const trendDiff = Number(Boolean(b.isTrending)) - Number(Boolean(a.isTrending));
        if (trendDiff !== 0) return trendDiff;
        return Number(b.viewCount || 0) - Number(a.viewCount || 0);
      });
    } catch {}
    return [];
  }

  public static async getLatestReleases(size: number = 30): Promise<CatalogItem[]> {
    try {
      const raw = await ApiClient.getApi('contents', {
        queryParams: { size, order_by: 'latest' },
      });
      return this.unwrapContentList(raw)
        .map((r: any) => this.mapContentToCatalogItem(r))
        .filter((item) => item.id && item.name && item.name !== 'Untitled');
    } catch {}
    return [];
  }

  public static async getComingSoon(size: number = 20): Promise<CatalogItem[]> {
    try {
      const raw = await ApiClient.getApi('contents', {
        queryParams: { status: 'SCHEDULED', size, order_by: 'upcoming' },
      });
      return this.unwrapContentList(raw)
        .map((r: any) => this.mapContentToCatalogItem(r))
        .filter((item) => item.id && item.name && item.name !== 'Untitled');
    } catch {}
    return [];
  }

  public static async getContentByCategory(categorySlugOrId: any): Promise<CatalogItem[]> {
    try {
      const res = await ApiClient.getApi(`categories/${encodeURIComponent(String(categorySlugOrId))}/content`);
      const list = Array.isArray(res?.data)
        ? res.data
        : Array.isArray(res?.content)
        ? res.content
        : Array.isArray(res)
        ? res
        : [];
      if (list.length > 0) {
        return list.map((r: any) => this.mapContentToCatalogItem(r));
      }
    } catch {}
    return [];
  }

  public static async getCategories(): Promise<CatalogCategory[]> {
    try {
      const result = await ApiClient.getApi('genres').catch(() => ApiClient.getApi('categories'));
      if (Array.isArray(result)) {
        return result.map((c: any) => ({
          id: c.id || 0,
          typeId: c.displayOrder || 1,
          name: c.name || '',
          image: AppConfig.normalizeMediaUrl(c.imageUrl || c.image),
        }));
      }
    } catch {}
    return [];
  }

  public static async getContentByLanguage(language: string | number): Promise<CatalogItem[]> {
    const raw = String(language ?? '').toLowerCase().trim();
    if (raw === 'all' || raw === 'all_indian' || raw === 'non-kannada' || raw === 'except-kannada') {
      return this.getContentNonKannada();
    }
    try {
      const modernRes = await ApiClient.getApi(`content/by-language/${encodeURIComponent(String(language))}`);
      return this.unwrapContentList(modernRes).map((item: any) => this.mapContentToCatalogItem(item));
    } catch {
      return [];
    }
  }

  public static async getContentNonKannada(): Promise<CatalogItem[]> {
    try {
      const res = await ApiClient.getApi('content/non-kannada');
      return this.unwrapContentList(res).map((item: any) => this.mapContentToCatalogItem(item));
    } catch {
      return [];
    }
  }

  public static async getLanguages(): Promise<CatalogLanguage[]> {
    try {
      const result = await ApiClient.getApi('languages', { anonymous: true });
      const rows: any[] = Array.isArray(result?.languages) ? result.languages : this.unwrapContentList(result);
      return rows.filter((row) => row?.name || row?.code).map((row) => ({
        id: Number(row.id) || 0,
        name: String(row.name || row.code).trim(),
        code: String(row.code || '').trim().toLowerCase(),
        image: row.iconUrl || row.icon_url || row.imageUrl || row.image_url || row.image || '',
        isActive: row.isActive !== false && row.is_active !== false && row.isActive !== 0 && row.is_active !== 0,
      }));
    } catch {}
    return [];
  }

  public static async getShortsList(): Promise<CatalogItem[]> {
    try {
      const results = await ApiClient.getApi('content/shorts');
      if (Array.isArray(results) && results.length > 0) {
        return results.map((r: any) => this.mapContentToCatalogItem(r));
      }
    } catch {}
    return [];
  }

  public static async getRentableContent(): Promise<CatalogItem[]> {
    try {
      const results = await ApiClient.getApi('tvod/products', {
        userToken: AuthService.authToken || undefined,
      });
      if (Array.isArray(results)) {
        return results
          .map((r: any) => this.mapContentToCatalogItem(r))
          .filter(
            (item) =>
              // Only show items that are actually rentable (have rental-specific fields)
              item.isRent === 1 ||
              item.is_rent === 1 ||
              item.rentBuy === 1 ||
              (item.rentPrice && item.rentPrice > 0) ||
              (item.rentDay && item.rentDay > 0) ||
              String((item as any).monetization || '').toUpperCase() === 'TVOD' ||
              String((item as any).rentType || '').toUpperCase() === 'RENT'
          );
      }
    } catch (e) {
      console.warn('tvod/products error:', e);
    }
    return [];
  }

  public static async getMyRentals(userId?: number): Promise<CatalogItem[]> {
    const uid = userId || AuthService.currentUser?.id;
    if (!uid) return [];
    try {
      const results = await ApiClient.getApi('tvod/purchases', {
        userToken: AuthService.authToken || undefined,
      });
      if (Array.isArray(results)) {
        return results.map((r: any) => this.mapContentToCatalogItem(r));
      }
    } catch (e) {
      console.warn('tvod/purchases error:', e);
    }
    return [];
  }

  private static mapContentToCatalogItem(content: any): CatalogItem {
    if (content && typeof content === 'object') {
      return parseCatalogItem(content);
    }
    return {
      id: 0,
      typeId: 1,
      videoType: 1,
      name: 'Untitled',
    };
  }
}
