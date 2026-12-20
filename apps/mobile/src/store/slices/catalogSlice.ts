import { createSlice, createAsyncThunk, createAction, PayloadAction } from '@reduxjs/toolkit';
import { CatalogService } from '../../services/catalogService';
import { CatalogContentType, CatalogItem, CatalogLanguage, HomeBanner, HomeSection, HomeTypeId } from '../../types';
import { BASE_INDIAN_LANGUAGES, MAIN_TYPE_IDS } from '../../constants/catalogConstants';

export interface CatalogState {
  portalMode: 'kannada' | 'all_indian';
  selectedTypeId: HomeTypeId;
  selectedIndianLanguage: string;
  banners: HomeBanner[];
  sections: HomeSection[];
  contentTypes: CatalogContentType[];
  latest: CatalogItem[];
  languages: CatalogLanguage[];
  languageContent: Record<string, CatalogItem[]>;
  loading: boolean;
  refreshing: boolean;
  loadingLanguage: boolean;
  languageRequests: Record<string, string>;
  error: string | null;
  homeRequestId?: string;
  homeRequestPortal?: CatalogState['portalMode'];
  homeInFlight?: boolean;
  homeLoadedAt?: number;
  homeLoadedPortal?: CatalogState['portalMode'];
  homeTypesReady?: boolean;
  languageLoadedAt?: Record<string, number>;
}

const initialState: CatalogState = {
  portalMode: 'kannada',
  selectedTypeId: MAIN_TYPE_IDS.ALL,
  selectedIndianLanguage: 'all',
  banners: [],
  sections: [],
  contentTypes: [],
  latest: [],
  languages: [],
  languageContent: {},
  loading: true,
  refreshing: false,
  loadingLanguage: false,
  languageRequests: {},
  error: null,
};

// Refresh on return after a short freshness window; pull-to-refresh bypasses it.
const CATALOG_FRESH_MS = 45_000;
const homeMetadataReceived = createAction<{
  requestId: string;
  portalMode: CatalogState['portalMode'];
  banners?: HomeBanner[];
  types?: CatalogContentType[];
  languages?: CatalogLanguage[];
}>('catalog/homeMetadataReceived');

export const fetchHomeCatalog = createAsyncThunk(
  'catalog/fetchHomeCatalog',
  async (
    _: { isRefresh?: boolean },
    { getState, dispatch, requestId, rejectWithValue }
  ) => {
    const { portalMode } = (getState() as { catalog: CatalogState }).catalog;
    const langParam = portalMode === 'kannada' ? 'kannada' : 'all-indian';
    const scope = { requestId, portalMode };
    // Start the rails request first; optional metadata must not hold it up.
    const coreRequest = CatalogService.getHomeSections(langParam);
    void CatalogService.getHomeBanners(langParam)
      .then(banners => dispatch(homeMetadataReceived({ ...scope, banners }))).catch(() => {});
    void CatalogService.getHomeTypes(langParam)
      .then(types => dispatch(homeMetadataReceived({ ...scope, types }))).catch(() => {});
    void CatalogService.getLanguages()
      .then(languages => dispatch(homeMetadataReceived({ ...scope, languages }))).catch(() => {});
    try {
      const res = await coreRequest;
      return { sections: res.sections, latest: res.latest, portalMode, loadedAt: Date.now() };
    } catch (e: any) {
      return rejectWithValue(e.message || 'Failed to load catalog');
    }
  },
  {
    condition: (arg, { getState }) => {
      const state = (getState() as { catalog: CatalogState }).catalog;
      if (state.homeInFlight && state.homeRequestPortal === state.portalMode) return false;
      return Boolean(arg.isRefresh || state.homeLoadedPortal !== state.portalMode ||
        Date.now() - (state.homeLoadedAt ?? 0) >= CATALOG_FRESH_MS);
    },
  }
);

export const fetchLanguageContent = createAsyncThunk(
  'catalog/fetchLanguageContent',
  async (arg: string | { language: string; force: boolean }, { getState, rejectWithValue }) => {
    const key = getLanguageRequestKey(arg);
    try {
      let items: CatalogItem[];
      if (key === 'all_indian') {
        items = await CatalogService.getContentNonKannada(true);
      } else {
        const state = getState() as { catalog: CatalogState };
        const languages = state.catalog.languages || [];
        const matched = languages.find(
          (l) => l.name.toLowerCase() === key || (l.code && l.code.toLowerCase() === key)
        );
        const standard = BASE_INDIAN_LANGUAGES.find((language) => language.code === key || language.code === matched?.code);
        items = await CatalogService.getContentByLanguage(standard?.name || matched?.name || key, true);
      }
      return { key, items, loadedAt: Date.now() };
    } catch (e: any) {
      return rejectWithValue(e.message || 'Failed to fetch language content');
    }
  },
  {
    condition: (arg, { getState }) => {
      const state = (getState() as { catalog: CatalogState }).catalog;
      const key = getLanguageRequestKey(arg);
      if (state.languageRequests[key]) return false;
      return (typeof arg !== 'string' && arg.force) ||
        Date.now() - (state.languageLoadedAt?.[key] ?? 0) >= CATALOG_FRESH_MS;
    },
  }
);

function getLanguageRequestKey(arg: string | { language: string }): string {
  const key = (typeof arg === 'string' ? arg : arg.language).trim().toLowerCase();
  return ['', 'all', 'all-indian', 'all_indian', 'non-kannada'].includes(key) ? 'all_indian' : key;
}

export const catalogSlice = createSlice({
  name: 'catalog',
  initialState,
  reducers: {
    setPortalMode: (state, action: PayloadAction<'kannada' | 'all_indian'>) => {
      state.portalMode = action.payload;
    },
    setSelectedTypeId: (state, action: PayloadAction<HomeTypeId>) => {
      state.selectedTypeId = action.payload;
    },
    setSelectedIndianLanguage: (state, action: PayloadAction<string>) => {
      state.selectedIndianLanguage = action.payload.toLowerCase().trim();
    },
  },
  extraReducers: (builder) => {
    builder
      // fetchHomeCatalog
      .addCase(fetchHomeCatalog.pending, (state, action) => {
        state.homeRequestId = action.meta.requestId;
        state.homeRequestPortal = state.portalMode;
        state.homeInFlight = true;
        state.refreshing = Boolean(action.meta.arg.isRefresh);
        state.loading = !state.refreshing && state.homeLoadedPortal !== state.portalMode;
        state.error = null;
      })
      .addCase(fetchHomeCatalog.fulfilled, (state, action) => {
        if (state.homeRequestId !== action.meta.requestId) return;
        state.homeInFlight = false;
        state.loading = false;
        state.refreshing = false;
        if (state.portalMode !== action.payload.portalMode) return;
        state.sections = action.payload.sections;
        state.latest = action.payload.latest;
        state.homeLoadedAt = action.payload.loadedAt;
        state.homeLoadedPortal = action.payload.portalMode;
      })
      .addCase(fetchHomeCatalog.rejected, (state, action) => {
        if (state.homeRequestId !== action.meta.requestId) return;
        state.homeInFlight = false;
        state.loading = false;
        state.refreshing = false;
        state.error = (action.payload as string) || 'Failed to load catalog';
      })
      .addCase(homeMetadataReceived, (state, action) => {
        const payload = action.payload;
        if (state.homeRequestId !== payload.requestId || state.portalMode !== payload.portalMode) return;
        if (payload.banners) state.banners = payload.banners;
        if (payload.types) {
          state.contentTypes = payload.types;
          state.homeTypesReady = true;
        }
        if (payload.languages?.length) state.languages = payload.languages;
      })

      // fetchLanguageContent
      .addCase(fetchLanguageContent.pending, (state, action) => {
        state.languageRequests[getLanguageRequestKey(action.meta.arg)] = action.meta.requestId;
        state.loadingLanguage = true;
      })
      .addCase(fetchLanguageContent.fulfilled, (state, action) => {
        const { key, items } = action.payload;
        if (state.languageRequests[key] !== action.meta.requestId) return;
        delete state.languageRequests[key];
        state.loadingLanguage = Object.keys(state.languageRequests).length > 0;
        state.languageContent[key] = items;
        state.languageLoadedAt = { ...state.languageLoadedAt, [key]: action.payload.loadedAt };
      })
      .addCase(fetchLanguageContent.rejected, (state, action) => {
        const key = getLanguageRequestKey(action.meta.arg);
        if (state.languageRequests[key] !== action.meta.requestId) return;
        delete state.languageRequests[key];
        state.loadingLanguage = Object.keys(state.languageRequests).length > 0;
      });
  },
});

export const {
  setPortalMode,
  setSelectedTypeId,
  setSelectedIndianLanguage,
} = catalogSlice.actions;

export default catalogSlice.reducer;
