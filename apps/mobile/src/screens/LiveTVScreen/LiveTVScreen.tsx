import React, { useEffect, useState } from 'react';
import {
  ActivityIndicator, BackHandler, FlatList, Image, Pressable, RefreshControl, StyleSheet, Text, View,
} from 'react-native';
import { useIsFocused, useNavigation } from '@react-navigation/native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { ArrowLeft, Play, Radio } from 'lucide-react-native';
import Video from 'react-native-video';
import { WebView } from 'react-native-webview';
import { AppConfig } from '../../core/config';
import { AppTheme } from '../../core/theme';
import { useAuth } from '../../context/AuthContext';
import { AuthService } from '../../services/authService';
import { ApiClient } from '../../services/apiClient';
import { useAppSelector } from '../../store';

type LiveChannel = {
  id: number;
  name: string;
  logoUrl?: string;
  posterUrl?: string;
  languageCode?: string;
  isLive: boolean;
  requiresSubscription: boolean;
};
type LiveSource = { streamUrl: string; kind: 'hls' | 'video' | 'embed' | 'external' };
type LiveError = { message: string; action?: 'login' | 'subscribe' };

function isKannada(code?: string) {
  return /^(kn|kan|kannada)([-_]|$)/i.test(code?.trim() ?? '');
}

function ChannelArtwork({ channel }: { channel: LiveChannel }) {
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

export default function LiveTVScreen() {
  const navigation = useNavigation<any>();
  const insets = useSafeAreaInsets();
  const focused = useIsFocused();
  const portalMode = useAppSelector(state => state.catalog.portalMode);
  const [section, setSection] = useState(portalMode === 'all_indian' ? 'all_indian' : 'kannada');
  const { user, isLoggedIn } = useAuth();
  const [channels, setChannels] = useState<LiveChannel[]>([]);
  const [refresh, setRefresh] = useState(0);
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState('');
  const [selected, setSelected] = useState<LiveChannel>();
  const [source, setSource] = useState<LiveSource>();
  const [sourceError, setSourceError] = useState<LiveError>();
  const selectedID = selected?.id;
  const visibleChannels = channels.filter(channel => isKannada(channel.languageCode) === (section === 'kannada'));
  const restricted = selected?.requiresSubscription;
  const embedURL = selectedID == null ? '' : `${AppConfig.apiBaseUrl}/live/channels/${selectedID}/embed`;
  const token = restricted ? AuthService.authToken : undefined;
  const embedHeaders = token ? { Authorization: token.startsWith('Bearer ') ? token : `Bearer ${token}` } : undefined;

  useEffect(() => {
    if (!focused) return;
    let active = true;
    setLoading(true);
    setListError('');
    void ApiClient.getApi('live/channels').then(result => {
      const items = Array.isArray(result) ? result : result?.channels;
      if (!Array.isArray(items)) throw new Error('Could not load live channels.');
      if (active) setChannels(items);
    }).catch(() => {
      if (active) setListError('Could not load live channels. Pull down to try again.');
    }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [focused, refresh]);

  useEffect(() => {
    setSource(undefined);
    setSourceError(undefined);
    if (!focused || selectedID == null) return;
    if (restricted && !isLoggedIn) {
      setSourceError({ message: 'Sign in to watch this live channel.', action: 'login' });
      return;
    }
    let active = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const load = async () => {
      try {
        const next: LiveSource = await ApiClient.getApi(`live/channels/${selectedID}/playback`);
        if (!active) return;
        if (!next?.streamUrl) throw new Error('This channel has no playable stream.');
        setSource(previous => previous?.streamUrl === next.streamUrl ? previous : next);
        // Recheck paid access while this screen is playing.
        if (restricted) timer = setTimeout(load, 30_000);
      } catch (cause) {
        if (!active) return;
        const error = cause as Error & { status?: number; payload?: { code?: string } };
        setSource(undefined);
        setSourceError({
          message: error.message || 'This channel could not be opened.',
          action: error.status === 401 ? 'login' : error.payload?.code === 'SUBSCRIPTION_REQUIRED' ? 'subscribe' : undefined,
        });
      }
    };
    void load();
    return () => {
      active = false;
      if (timer) clearTimeout(timer);
    };
  }, [focused, isLoggedIn, refresh, restricted, selectedID, user?.id]);

  useEffect(() => {
    if (!focused || selectedID == null) return;
    const back = BackHandler.addEventListener('hardwareBackPress', () => {
      setSelected(undefined);
      return true;
    });
    return () => back.remove();
  }, [focused, selectedID]);

  const selectChannel = (channel: LiveChannel) => {
    if (!channel.isLive || channel.id === selectedID) return;
    setSource(undefined);
    setSourceError(undefined);
    setSelected(channel);
  };

  return (
    <View style={[styles.container, { paddingTop: insets.top }]}>
      <View style={styles.heading}>
        <Pressable accessibilityLabel="Go back" onPress={() => selected ? setSelected(undefined) : navigation.goBack()} hitSlop={12}>
          <ArrowLeft size={24} color="white" />
        </Pressable>
        <Text style={styles.title} numberOfLines={1}>{selected?.name || 'Live TV'}</Text>
      </View>
      {selected && (
        <View style={styles.playerPanel}>
          {focused && source && (source.kind === 'hls' || source.kind === 'video') ? (
            <Video
              key={source.streamUrl}
              source={{ uri: source.streamUrl, type: source.kind === 'hls' ? 'm3u8' : undefined }}
              style={styles.video}
              controls
              resizeMode="contain"
              onError={() => {
                setSource(undefined);
                setSourceError({ message: 'Unable to play this live stream.' });
              }}
            />
          ) : focused && source?.kind === 'embed' ? (
            <View style={styles.embed}>
              <WebView
                key={embedURL}
                source={{ uri: embedURL, headers: embedHeaders }}
                originWhitelist={['*']}
                onShouldStartLoadWithRequest={request =>
                  !request.isTopFrame || request.url === embedURL || request.url === 'about:blank'
                }
                setSupportMultipleWindows={false}
                mixedContentMode="never"
                allowsInlineMediaPlayback
                allowsFullscreenVideo
                mediaPlaybackRequiresUserAction={false}
                onError={() => {
                  setSource(undefined);
                  setSourceError({ message: 'Unable to load the embedded live player.' });
                }}
                onHttpError={({ nativeEvent }) => {
                  if (nativeEvent.url !== embedURL) return;
                  setSource(undefined);
                  setSourceError({
                    message: 'Unable to load the embedded live player.',
                    action: nativeEvent.statusCode === 401 ? 'login' : undefined,
                  });
                }}
              />
            </View>
          ) : source?.kind === 'external' ? (
            <Text style={styles.note}>This channel does not have a compatible in-app player.</Text>
          ) : sourceError ? (
            <View style={styles.status}>
              <Text style={styles.note}>{sourceError.message}</Text>
              <Pressable style={styles.button} onPress={() => {
                if (sourceError.action === 'login') navigation.navigate('Login');
                else if (sourceError.action === 'subscribe') navigation.navigate('Subscription');
                else setRefresh(value => value + 1);
              }}>
                <Text style={styles.buttonText}>{sourceError.action === 'login' ? 'Sign in'
                  : sourceError.action === 'subscribe' ? 'View active plans' : 'Try again'}</Text>
              </Pressable>
            </View>
          ) : <ActivityIndicator color={AppTheme.primary} style={styles.status} />}
        </View>
      )}
      {!selected && (
        <>
          <View style={styles.languageTabs}>
            {([['kannada', 'Kannada'], ['all_indian', 'All Indian Languages']] as const).map(([value, label]) => (
              <Pressable
                key={value}
                accessibilityRole="tab"
                accessibilityState={{ selected: section === value }}
                onPress={() => setSection(value)}
                style={[styles.tab, section === value && styles.activeTab]}
              >
                <Text style={styles.tabText}>{label}</Text>
              </Pressable>
            ))}
          </View>
          <FlatList
            data={visibleChannels}
            numColumns={2}
            columnWrapperStyle={styles.columns}
            keyExtractor={channel => String(channel.id)}
            refreshControl={<RefreshControl refreshing={loading} onRefresh={() => setRefresh(value => value + 1)} tintColor={AppTheme.primary} />}
            contentContainerStyle={[styles.list, { paddingBottom: insets.bottom + 24 }]}
            ListHeaderComponent={listError ? <Text style={styles.note}>{listError}</Text> : undefined}
            ListEmptyComponent={!loading && !listError ? <Text style={styles.note}>No channels in this section.</Text> : undefined}
            renderItem={({ item }) => (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={item.isLive ? `Watch ${item.name} live` : `${item.name}, off air`}
                disabled={!item.isLive}
                onPress={() => selectChannel(item)}
                style={[styles.channel, !item.isLive && styles.offAir]}
              >
                <ChannelArtwork channel={item} />
                <View style={styles.channelText}>
                  <Text numberOfLines={1} style={styles.channelName}>{item.name}</Text>
                  <Text numberOfLines={1} style={styles.note}>{item.isLive ? (item.requiresSubscription ? 'Subscription required' : 'On air') : 'Off air'}</Text>
                </View>
              </Pressable>
            )}
          />
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#0A0A0A' },
  heading: { flexDirection: 'row', alignItems: 'center', gap: 16, paddingHorizontal: 18, paddingVertical: 14 },
  title: { flex: 1, color: '#FFF', fontSize: 22, fontWeight: '800' },
  list: { padding: 16, gap: 10 },
  columns: { gap: 10 },
  channel: { flex: 1, maxWidth: '50%', overflow: 'hidden', borderRadius: 12, backgroundColor: '#181818', borderWidth: 1, borderColor: '#262626' },
  languageTabs: { flexDirection: 'row', flexWrap: 'wrap', gap: 10, paddingHorizontal: 16, paddingBottom: 8 },
  tab: { borderRadius: 20, borderWidth: 1, borderColor: '#393939', paddingHorizontal: 14, paddingVertical: 8 },
  activeTab: { backgroundColor: AppTheme.primary, borderColor: AppTheme.primary },
  tabText: { color: '#FFF', fontSize: 13, fontWeight: '700' },
  artwork: { width: '100%', aspectRatio: 16 / 9, alignItems: 'center', justifyContent: 'center', overflow: 'hidden', backgroundColor: '#242424' },
  image: { width: '100%', height: '100%' },
  liveBadge: { position: 'absolute', top: 7, right: 7, backgroundColor: '#B91C1C', color: '#FFF', paddingHorizontal: 6, paddingVertical: 2, borderRadius: 4, fontSize: 10, fontWeight: '800' },
  playBadge: { position: 'absolute', bottom: 7, left: 7, alignItems: 'center', justifyContent: 'center', width: 28, height: 28, borderRadius: 14, backgroundColor: '#000A' },
  offAir: { opacity: 0.6 },
  channelText: { paddingHorizontal: 10, paddingVertical: 8 },
  channelName: { color: '#FFF', fontSize: 16, fontWeight: '700' },
  note: { color: '#BFC4CC', marginTop: 4 },
  playerPanel: { paddingHorizontal: 16, gap: 8 },
  video: { width: '100%', aspectRatio: 16 / 9, backgroundColor: '#000' },
  embed: { width: '100%', height: 300, backgroundColor: '#000' },
  status: { paddingVertical: 12, gap: 10 },
  button: { alignSelf: 'flex-start', paddingHorizontal: 14, paddingVertical: 9, borderRadius: 8, backgroundColor: AppTheme.primary },
  buttonText: { color: '#FFF', fontWeight: '700' },
});
