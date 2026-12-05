import React, { useCallback, useRef, useState } from 'react';
import { ActivityIndicator, FlatList, Image, StyleSheet, Text, TouchableOpacity, View } from 'react-native';
import { useFocusEffect, useNavigation } from '@react-navigation/native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { ArrowLeft, Bookmark, BookmarkMinus } from 'lucide-react-native';
import { useAuth } from '../../context/AuthContext';
import { AppTheme } from '../../core/theme';
import { EngagementService } from '../../services/engagementService';
import { CatalogItem, getPosterUrl } from '../../types';
import { Toast } from '../../components/Toast';

const SavedTitle = React.memo(({ item, onOpen, onRemove }: {
  item: CatalogItem;
  onOpen: (item: CatalogItem) => void;
  onRemove: (item: CatalogItem) => void;
}) => {
  const poster = getPosterUrl(item);
  return (
    <View style={styles.row}>
      <TouchableOpacity style={styles.titleLink} onPress={() => onOpen(item)} accessibilityRole="button">
        {poster ? <Image source={{ uri: poster }} style={styles.poster} resizeMethod="resize" /> : (
          <View style={[styles.poster, styles.placeholder]}><Bookmark size={18} color="#94A3B8" /></View>
        )}
        <Text style={styles.title} numberOfLines={2}>{item.name}</Text>
      </TouchableOpacity>
      <TouchableOpacity style={styles.iconButton} onPress={() => onRemove(item)} accessibilityRole="button" accessibilityLabel={`Remove ${item.name} from Wishlist`}>
        <BookmarkMinus size={22} color={AppTheme.primary} />
      </TouchableOpacity>
    </View>
  );
});

export default function WishlistScreen() {
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<any>();
  const { isLoggedIn, user } = useAuth();
  const userId = user?.id;
  const activeAccount = useRef(userId);
  activeAccount.current = userId;
  const [saved, setSaved] = useState<{ userId: number | undefined; items: CatalogItem[] }>({ userId: undefined, items: [] });
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  const loadId = useRef(0);
  const removals = useRef(new Set<string>());

  const load = useCallback(async () => {
    if (!isLoggedIn) return;
    const request = ++loadId.current;
    setLoading(true);
    setFailed(false);
    try {
      const items = await EngagementService.getSavedTitles();
      if (loadId.current === request) setSaved({ userId, items });
    } catch {
      if (loadId.current === request) setFailed(true);
    } finally {
      if (loadId.current === request) setLoading(false);
    }
  }, [isLoggedIn, userId]);

  useFocusEffect(useCallback(() => {
    void load();
    return () => { loadId.current++; };
  }, [load]));

  const open = useCallback((item: CatalogItem) => navigation.navigate('Details', { movie: item }), [navigation]);
  const remove = useCallback(async (item: CatalogItem) => {
    const key = `${userId}:${item.id}`;
    if (removals.current.has(key)) return;
    removals.current.add(key);
    try {
      const removed = await EngagementService.removeWatchlist(item.id);
      if (activeAccount.current !== userId) return;
      if (removed) {
        loadId.current++;
        setLoading(false);
        setSaved((current) => ({ ...current, items: current.items.filter((title) => String(title.id) !== String(item.id)) }));
      } else Toast.error('Unable to remove this title. Please try again.');
    } finally {
      removals.current.delete(key);
    }
  }, [userId]);

  const renderItem = useCallback(({ item }: { item: CatalogItem }) => (
    <SavedTitle item={item} onOpen={open} onRemove={remove} />
  ), [open, remove]);
  const items = isLoggedIn && saved.userId === userId ? saved.items : [];

  return (
    <View style={[styles.screen, { paddingTop: insets.top }]}>
      <View style={styles.header}>
        {navigation.canGoBack() && (
          <TouchableOpacity style={styles.iconButton} onPress={() => navigation.goBack()} accessibilityRole="button" accessibilityLabel="Go back">
            <ArrowLeft size={22} color="#FFFFFF" />
          </TouchableOpacity>
        )}
        <Text style={styles.heading}>Wishlist</Text>
      </View>
      <FlatList
        data={items}
        renderItem={renderItem}
        keyExtractor={(item) => String(item.id)}
        contentContainerStyle={[styles.list, { paddingBottom: Math.max(insets.bottom, 16) }]}
        refreshing={loading && items.length > 0}
        onRefresh={isLoggedIn ? load : undefined}
        initialNumToRender={8}
        windowSize={5}
        ListEmptyComponent={
          <View style={styles.empty}>
            {isLoggedIn && loading ? <ActivityIndicator color={AppTheme.primary} /> : (
              <>
                <Bookmark size={34} color={AppTheme.primary} />
                <Text style={styles.title}>{!isLoggedIn ? 'Sign in to see your wishlist' : failed ? 'Unable to load your wishlist' : 'Your wishlist is empty'}</Text>
                {!isLoggedIn || failed ? (
                  <TouchableOpacity style={styles.button} accessibilityRole="button" onPress={isLoggedIn ? load : () => navigation.navigate('Login')}>
                    <Text style={styles.buttonText}>{isLoggedIn ? 'Retry' : 'Sign In'}</Text>
                  </TouchableOpacity>
                ) : <Text style={styles.subtitle}>Save titles from Home or a title’s details to find them here.</Text>}
              </>
            )}
          </View>
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: AppTheme.background },
  header: { flexDirection: 'row', alignItems: 'center', gap: 6, paddingHorizontal: 16, minHeight: 54 },
  heading: { fontSize: 24, fontWeight: '800', color: '#FFFFFF' },
  list: { flexGrow: 1, paddingHorizontal: 16, gap: 10 },
  row: { flexDirection: 'row', alignItems: 'center', borderRadius: 12, backgroundColor: AppTheme.surface, padding: 8 },
  titleLink: { flex: 1, flexDirection: 'row', alignItems: 'center', gap: 12 },
  title: { flexShrink: 1, color: '#FFFFFF', fontSize: 16, fontWeight: '700' },
  poster: { width: 54, height: 78, borderRadius: 7, backgroundColor: AppTheme.card },
  placeholder: { alignItems: 'center', justifyContent: 'center' },
  iconButton: { width: 44, height: 44, alignItems: 'center', justifyContent: 'center' },
  empty: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: 14, padding: 24 },
  subtitle: { color: '#94A3B8', textAlign: 'center', lineHeight: 21 },
  button: { backgroundColor: AppTheme.primary, borderRadius: 10, paddingHorizontal: 20, paddingVertical: 10 },
  buttonText: { color: '#FFFFFF', fontWeight: '700' },
});
