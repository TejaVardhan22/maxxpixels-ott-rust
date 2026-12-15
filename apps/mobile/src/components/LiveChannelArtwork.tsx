import React, { useState } from 'react';
import { Image, StyleSheet, Text, View } from 'react-native';
import { Play, Radio } from 'lucide-react-native';
import { AppConfig } from '../core/config';
import { AppTheme } from '../core/theme';
import type { LiveChannel } from '../services/liveChannelService';

export function ChannelArtwork({ channel }: { channel: LiveChannel }) {
  const [failed, setFailed] = useState<string[]>([]);
  const poster = AppConfig.normalizeMediaUrl(channel.posterUrl);
  const logo = AppConfig.normalizeMediaUrl(channel.logoUrl);
  const image = [poster, logo].find(url => url && !failed.includes(url));
  return (
    <View style={styles.artwork}>
      {image ? (
        <Image source={{ uri: image }} style={styles.image} resizeMode={image === poster ? 'cover' : 'contain'}
          onError={() => setFailed(previous => [...previous, image])} />
      ) : <Radio color={AppTheme.primary} size={28} />}
      {channel.isLive && (
        <>
          <Text style={styles.liveBadge}>LIVE</Text>
          <View style={styles.playBadge}><Play size={14} color="#FFF" fill="#FFF" /></View>
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  artwork: { width: '100%', aspectRatio: 16 / 9, alignItems: 'center', justifyContent: 'center', overflow: 'hidden', backgroundColor: '#242424' },
  image: { width: '100%', height: '100%' },
  liveBadge: { position: 'absolute', top: 7, right: 7, backgroundColor: '#B91C1C', color: '#FFF', paddingHorizontal: 6, paddingVertical: 2, borderRadius: 4, fontSize: 10, fontWeight: '800' },
  playBadge: { position: 'absolute', bottom: 7, left: 7, alignItems: 'center', justifyContent: 'center', width: 28, height: 28, borderRadius: 14, backgroundColor: '#000A' },
});
