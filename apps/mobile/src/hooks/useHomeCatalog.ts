import { useCallback, useEffect, useRef } from 'react';
import { useFocusEffect } from '@react-navigation/native';
import { useAuth } from '../context/AuthContext';
import { useAppDispatch, useAppSelector } from '../store';
import {
  fetchHomeCatalog,
  fetchLanguageContent as fetchLanguageContentThunk,
  setPortalMode as setPortalModeAction,
  setSelectedIndianLanguage as setSelectedIndianLanguageAction,
  setSelectedTypeId as setSelectedTypeIdAction,
} from '../store/slices/catalogSlice';
import {
  fetchContinueWatching,
  fetchWatchlist,
  toggleWatchlistThunk,
} from '../store/slices/engagementSlice';
import {
  selectActiveHomeType,
  selectAvailableMainTypes,
  selectCatalogError,
  selectCatalogLoading,
  selectCatalogRefreshing,
  selectContinueWatchingSection,
  selectFilteredContinueWatching,
  selectHeroBanners,
  selectHomeContentTypes,
  selectHomeRails,
  selectIndianLanguagePills,
  selectLanguages,
  selectPortalMode,
  selectPortalPills,
  selectSelectedIndianLanguage,
  selectSelectedTypeId,
  selectWatchlistMap,
} from '../store/selectors/catalogSelectors';
import { CatalogItem, HomeTypeId } from '../types';
import { MAIN_TYPE_IDS, PortalPill } from '../constants/catalogConstants';
import { resolveCatalogLanguage } from '../utils/contentUtils';

export function useHomeCatalog(initialTypeId: number = MAIN_TYPE_IDS.ALL, initialLang?: string) {
  const dispatch = useAppDispatch();
  const { user } = useAuth();
  const isSubscriber = user?.isBuy === 1;

  // Redux Selectors
  const portalMode = useAppSelector(selectPortalMode);
  const selectedTypeId = useAppSelector(selectSelectedTypeId);
  const activeHomeType = useAppSelector(selectActiveHomeType);
  const homeContentTypes = useAppSelector(selectHomeContentTypes);
  const homeRails = useAppSelector((state) => selectHomeRails(state, isSubscriber));
  const selectedIndianLanguage = useAppSelector(selectSelectedIndianLanguage);
  const languages = useAppSelector(selectLanguages);
  const heroBanners = useAppSelector((state) => selectHeroBanners(state, isSubscriber));
  const filteredContinueWatching = useAppSelector(selectFilteredContinueWatching);
  const continueWatchingSection = useAppSelector(selectContinueWatchingSection);
  const availableMainTypes = useAppSelector(selectAvailableMainTypes);
  const indianLanguagePills = useAppSelector(selectIndianLanguagePills);
  const portalPills = useAppSelector(selectPortalPills);

  const loading = useAppSelector(selectCatalogLoading);
  const typesReady = useAppSelector((state) => state.catalog.homeTypesReady);
  const refreshing = useAppSelector(selectCatalogRefreshing);
  const error = useAppSelector(selectCatalogError);
  const watchlistMap = useAppSelector(selectWatchlistMap);

  // Revalidate when returning to Home; the thunks skip fresh and in-flight requests.
  useFocusEffect(useCallback(() => {
    dispatch(fetchHomeCatalog({}));
    dispatch(fetchLanguageContentThunk(portalMode));
    dispatch(fetchWatchlist());
    dispatch(fetchContinueWatching());
  }, [dispatch, portalMode]));

  useEffect(() => {
    dispatch(setSelectedTypeIdAction(initialTypeId));
  }, [dispatch, initialTypeId, initialLang]);

  // Handle external portal / language route changes
  const prevLangRef = useRef<string | undefined>(undefined);
  useEffect(() => {
    const raw = (initialLang || '').toLowerCase().trim();
    if (!raw || raw === prevLangRef.current) return;
    prevLangRef.current = raw;

    if (raw === 'kannada' || raw === 'kn') {
      dispatch(setPortalModeAction('kannada'));
    } else if (['all-indian', 'all_indian', 'all', 'non-kannada'].includes(raw)) {
      dispatch(setPortalModeAction('all_indian'));
      dispatch(setSelectedIndianLanguageAction('all'));
    } else if (raw) {
      dispatch(setPortalModeAction('all_indian'));
      dispatch(setSelectedIndianLanguageAction(raw));
      dispatch(fetchLanguageContentThunk(raw));
    }
  }, [initialLang, dispatch]);

  // Recover when the server removes a content type the viewer had selected.
  useEffect(() => {
    if (
      !loading && typesReady &&
      selectedTypeId !== MAIN_TYPE_IDS.ALL &&
      !homeContentTypes.some((t) => t.id === selectedTypeId)
    ) {
      dispatch(setSelectedTypeIdAction(MAIN_TYPE_IDS.ALL));
    }
  }, [homeContentTypes, loading, typesReady, selectedTypeId, dispatch]);

  // Actions
  const setSelectedTypeId = useCallback(
    (typeId: HomeTypeId) => {
      dispatch(setSelectedTypeIdAction(typeId));
    },
    [dispatch]
  );

  const setPortalMode = useCallback(
    (mode: 'kannada' | 'all_indian') => {
      dispatch(setPortalModeAction(mode));
    },
    [dispatch]
  );

  useEffect(() => {
    if (portalMode !== 'all_indian' || selectedIndianLanguage === 'all' || languages.length === 0) return;
    const selectedKey = resolveCatalogLanguage(selectedIndianLanguage, languages);
    const active = indianLanguagePills.find((item) => item.langKey && resolveCatalogLanguage(item.langKey, languages) === selectedKey);
    const key = active?.langKey ?? 'all';
    if (key !== selectedIndianLanguage) dispatch(setSelectedIndianLanguageAction(key));
  }, [dispatch, indianLanguagePills, languages, portalMode, selectedIndianLanguage]);

  const handlePillSelect = useCallback(
    (pill: PortalPill) => {
      if (pill.kind === 'all') {
        dispatch(setSelectedTypeIdAction(MAIN_TYPE_IDS.ALL));
      } else if (pill.kind === 'main_type') {
        const tId = pill.mainTypeId ?? MAIN_TYPE_IDS.ALL;
        dispatch(setSelectedTypeIdAction(tId));
      }
    },
    [dispatch]
  );

  const onRefresh = useCallback(() => {
    dispatch(fetchHomeCatalog({ isRefresh: true }));
    dispatch(fetchWatchlist());
    dispatch(fetchContinueWatching());
    if (portalMode === 'kannada') {
      dispatch(fetchLanguageContentThunk({ language: 'kannada', force: true }));
    } else {
      dispatch(fetchLanguageContentThunk({ language: 'all_indian', force: true }));
      if (selectedIndianLanguage !== 'all') dispatch(fetchLanguageContentThunk({ language: selectedIndianLanguage, force: true }));
    }
  }, [portalMode, selectedIndianLanguage, dispatch]);

  const toggleWatchlist = useCallback(
    (item: CatalogItem) => {
      dispatch(toggleWatchlistThunk(item));
    },
    [dispatch]
  );

  const refreshWatchlist = useCallback(() => {
    dispatch(fetchWatchlist());
    dispatch(fetchContinueWatching());
  }, [dispatch]);

  // Active pill ID helper
  const activePillId =
    selectedTypeId !== MAIN_TYPE_IDS.ALL ? `type_${selectedTypeId}` : 'all';

  return {
    continueWatchingSection,
    portalMode,
    setPortalMode,
    selectedTypeId,
    activeHomeType,
    homeRails,
    setSelectedTypeId,
    selectedIndianLanguage,
    availableMainTypes,
    indianLanguagePills,
    portalPills,
    activePillId,
    handlePillSelect,
    languages,
    heroBanners,
    filteredContinueWatching,
    loading,
    refreshing,
    error,
    watchlistMap,
    onRefresh,
    refreshWatchlist,
    toggleWatchlist,
  };
}

