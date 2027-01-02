import React, { useState } from 'react';
import { Image, StyleSheet, Text, TouchableOpacity, View, useWindowDimensions } from 'react-native';
import { Film } from 'lucide-react-native';
import { CatalogItem, getBackgroundUrl, getPosterUrl } from '../types';
import { AppTheme } from '../core/theme';

const PAGE_SIZE = 30;
export function SeriesCatalogGrid({ items, onPress, showHeading }: { items: CatalogItem[]; onPress: (item: CatalogItem) => void; showHeading?: boolean }) {
  const { width } = useWindowDimensions();
  const columns = width >= 680 ? 4 : 2;
  const cardWidth = (width - 32 - (columns - 1) * 12) / columns;
  const [limit, setLimit] = useState(PAGE_SIZE);
  return <View style={styles.wrapper}>
    {showHeading && <Text style={styles.heading}>Browse Web Series</Text>}
    <View style={styles.grid}>
      {items.slice(0, limit).map(item => {
        const poster = getPosterUrl(item) || getBackgroundUrl(item);
        return <TouchableOpacity key={String(item.id)} accessibilityRole="button" accessibilityLabel={item.name} style={{ width: cardWidth }} onPress={() => onPress(item)}>
          <View style={styles.poster}>
            {poster ? <Image source={{ uri: poster }} style={styles.image} resizeMode="cover" /> : <Film color={AppTheme.textSecondary} size={32} />}
          </View>
          <Text style={styles.title} numberOfLines={2}>{item.name}</Text>
        </TouchableOpacity>;
      })}
    </View>
    {items.length > limit && <TouchableOpacity accessibilityRole="button" style={styles.more} onPress={() => setLimit(value => value + PAGE_SIZE)}><Text style={styles.title}>Show more</Text></TouchableOpacity>}
  </View>;
}
const styles = StyleSheet.create({
  wrapper: { paddingHorizontal: 16, paddingVertical: 12, gap: 12 },
  heading: { color: '#FFFFFF', fontSize: 20, fontWeight: '700' },
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: 12 },
  poster: { aspectRatio: 2 / 3, borderRadius: 10, overflow: 'hidden', backgroundColor: AppTheme.surface, alignItems: 'center', justifyContent: 'center' },
  image: { width: '100%', height: '100%' },
  title: { color: '#FFFFFF', fontSize: 14, fontWeight: '600', marginTop: 6 },
  more: { alignItems: 'center', padding: 12, borderRadius: 8, backgroundColor: AppTheme.surface },
});
