import React from 'react';
import { FlatList, Pressable, StyleSheet, Text, View } from 'react-native';
import { ChannelArtwork } from './LiveChannelArtwork';
import { ContentRailHeader } from './ContentRail';
import type { LiveChannel } from '../services/liveChannelService';

export function LiveChannelRail({
  title, channels, onWatch, onSeeAll,
}: {
  title: string;
  channels: LiveChannel[];
  onWatch: (channelID: number) => void;
  onSeeAll: () => void;
}) {
  if (channels.length === 0) return <ContentRailHeader title="Live TV" onSeeAllPress={onSeeAll} />;
  return (
    <View style={styles.rail}>
      <ContentRailHeader title={title} onSeeAllPress={onSeeAll} />
      <FlatList
        horizontal
        showsHorizontalScrollIndicator={false}
        data={channels}
        keyExtractor={channel => String(channel.id)}
        contentContainerStyle={styles.items}
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={item.isLive ? `Watch ${item.name} live` : `${item.name}, off air`}
            disabled={!item.isLive}
            style={[styles.card, !item.isLive && styles.offAir]}
            onPress={() => onWatch(item.id)}
          >
            <ChannelArtwork channel={item} />
            <Text style={styles.name} numberOfLines={1}>{item.name}</Text>
          </Pressable>
        )}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  rail: { marginBottom: 22 },
  items: { paddingHorizontal: 16, gap: 8 },
  card: { width: 184, borderRadius: 10, overflow: 'hidden', backgroundColor: '#181818' },
  name: { color: '#FFF', fontSize: 14, fontWeight: '700', padding: 8 },
  offAir: { opacity: 0.6 },
});
