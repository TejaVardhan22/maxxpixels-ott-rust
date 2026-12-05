import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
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

// Async thunk to fetch home catalog data
export const fetchHomeCatalog = createAsyncThunk(
  'catalog/fetchHomeCatalog',
  async (
    _: { isRefresh?: boolean },
    { getState, rejectWithValue }
  ) => {
    try {
      const state = getState() as { catalog: CatalogState };
      const portalMode = state.catalog?.portalMode || 'kannada';
      const langParam = portalMode === 'kannada' ? 'kannada' : 'all-indian';
      const [res, langList, nonKannadaList] = await Promise.all([
        CatalogService.getHomeCatalog(langParam),
        CatalogService.getLanguages().catch(() => []),
        portalMode === 'all_indian' ? CatalogService.getContentNonKannada().catch(() => []) : Promise.resolve([]),
      ]);
      const combinedLatest = [
        ...res.latest,
        ...(Array.isArray(nonKannadaList) ? nonKannadaList : []),
      ];
      return {
        banners: res.banners,
        sections: res.sections,
        latest: combinedLatest,
        languages: Array.isArray(langList) ? langList : [],
        contentTypes: res.types,
        portalMode,
      };
    } catch (e: any) {
      return rejectWithValue(e.message || 'Failed to load catalog');
    }
  }
);

// Async thunk to fetch language-specific content
export const fetchLanguageContent = createAsyncThunk(
  'catalog/fetchLanguageContent',
  async (arg: string | { language: string; force: boolean }, { getState, rejectWithValue }) => {
    const key = getLanguageRequestKey(arg);
    if (key === 'all_indian') {
      const items = await CatalogService.getContentNonKannada();
      return { key: 'all_indian', items: Array.isArray(items) ? items : [] };
    }
    const state = getState() as { catalog: CatalogState };
    if ((typeof arg === 'string' || !arg.force) && state.catalog.languageContent[key]?.length > 0) {
      return { key, items: state.catalog.languageContent[key] };
    }

    try {
      const languages = state.catalog.languages || [];
      const matched = languages.find(
        (l) => l.name.toLowerCase() === key || (l.code && l.code.toLowerCase() === key)
      );
      const standard = BASE_INDIAN_LANGUAGES.find((language) => language.code === key || language.code === matched?.code);
      const queryParam = standard?.name || matched?.code || matched?.name || key;
      const items = await CatalogService.getContentByLanguage(queryParam);
      return { key, items: Array.isArray(items) ? items : [] };
    } catch (e: any) {
      return rejectWithValue(e.message || 'Failed to fetch language content');
    }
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
        state.refreshing = Boolean(action.meta.arg.isRefresh);
        state.loading = !state.refreshing;
        state.error = null;
      })
      .addCase(fetchHomeCatalog.fulfilled, (state, action) => {
        if (state.homeRequestId !== action.meta.requestId || state.portalMode !== action.payload.portalMode) return;
        state.loading = false;
        state.refreshing = false;
        state.banners = action.payload.banners;
        state.sections = action.payload.sections;
        state.contentTypes = action.payload.contentTypes;
        state.latest = action.payload.latest;
        if (action.payload.languages.length > 0) {
          state.languages = action.payload.languages;
        }
      })
      .addCase(fetchHomeCatalog.rejected, (state, action) => {
        if (state.homeRequestId !== action.meta.requestId) return;
        state.loading = false;
        state.refreshing = false;
        state.error = (action.payload as string) || 'Failed to load catalog';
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
        if (items.length > 0) {
          state.languageContent[key] = items;
        }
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
