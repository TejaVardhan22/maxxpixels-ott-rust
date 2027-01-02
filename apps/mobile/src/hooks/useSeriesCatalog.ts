import { useCallback, useMemo, useState } from 'react';
import { useFocusEffect } from '@react-navigation/native';
import { CatalogService } from '../services/catalogService';
import { CatalogItem, CatalogLanguage } from '../types';
import { filterPublishedSeries } from '../utils/seriesCatalog';

export function useSeriesCatalog(enabled: boolean, portal: 'kannada' | 'all_indian', language: string, languages: CatalogLanguage[]) {
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [revision, setRevision] = useState(0);
  const refresh = useCallback(() => setRevision(value => value + 1), []);
  useFocusEffect(useCallback(() => {
    if (!enabled) return;
    let active = true;
    setLoading(true);
    setError(false);
    void CatalogService.getPublishedSeries().then(rows => {
      if (active) setItems(rows);
    }).catch(() => {
      if (active) setError(true);
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, [enabled, revision]));
  const visibleItems = useMemo(() => filterPublishedSeries(items, portal, language, languages), [items, portal, language, languages]);
  return { items: visibleItems, loading, error, refresh };
}
