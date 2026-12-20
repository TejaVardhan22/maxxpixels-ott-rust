import React, { useCallback, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  RefreshControl,
  ScrollView,
  StyleSheet,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useNavigation, useFocusEffect, useIsFocused } from '@react-navigation/native';
import { AppTheme } from '../../core/theme';
import { FilterPillBar } from '../../components/FilterPillBar';
import { OttTopBar } from '../../components/OttTopBar';
import { HeroCarousel } from '../../components/HeroCarousel';
import { FeaturedHeadingRow } from '../../components/FeaturedHeadingRow';
import { FeedUpgradeBanner } from '../../components/FeedUpgradeBanner';
import { AdMobBanner } from '../../components/AdMobBanner';
import { EmptyStateView } from '../../components/EmptyStateView';
import { MainTypeRails } from '../../components/MainTypeRails';
import { ContentRail, RailVariant } from '../../components/ContentRail';
import { LiveChannelRail } from '../../components/LiveChannelRail';
import { isKannadaLiveChannel, listLiveChannels, type LiveChannel } from '../../services/liveChannelService';
import { useHomeCatalog } from '../../hooks/useHomeCatalog';
import {
  MAIN_TYPE_IDS,
  PortalPill,
} from '../../constants/catalogConstants';

interface HomeScreenProps {
  initialTypeId?: number;
  initialLang?: string;
  route?: {
    params?: {
      initialTypeId?: number;
      initialLang?: string;
      lang?: string;
    };
  };
}

export const HomeScreen: React.FC<HomeScreenProps> = ({
  initialTypeId: propTypeId,
  initialLang: propLang,
  route,
}) => {
  const initialTypeId = propTypeId ?? route?.params?.initialTypeId ?? MAIN_TYPE_IDS.ALL;
  const initialLang = propLang ?? route?.params?.initialLang ?? route?.params?.lang;
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<any>();
  const isFocused = useIsFocused();

  const {
    portalMode,
    selectedTypeId,
    activeHomeType,
    homeRails,
    setSelectedTypeId,
    selectedIndianLanguage,
    portalPills,
    indianLanguagePills,
    activePillId,
    handlePillSelect,
    heroBanners,
    filteredSections,
    filteredAllItems,
    filteredContinueWatching,
    continueWatchingSection,
    moviesPool,
    podcastsPool,
    songsPool,
    seriesPool,
    microDramaPool,
    shortsPool,
    aiCinemaPool,
    teluguPool,
    tamilPool,
    hindiPool,
    malayalamPool,
    otherIndianPool,
    teluguMovies,
    tamilMovies,
    hindiMovies,
    malayalamMovies,
    otherIndianMovies,
    teluguSongs,
    tamilSongs,
    hindiSongs,
    malayalamSongs,
    otherIndianSongs,
    teluguSeries,
    tamilSeries,
    hindiSeries,
    malayalamSeries,
    teluguPodcasts,
    tamilPodcasts,
    hindiPodcasts,
    malayalamPodcasts,
    loading,
    refreshing,
    loadingLanguage,
    error,
    watchlistMap,
    onRefresh,
    toggleWatchlist,
  } = useHomeCatalog(initialTypeId, initialLang);
  const resumeTitle = continueWatchingSection?.title || (selectedTypeId === MAIN_TYPE_IDS.PODCASTS ? 'Continue Listening' : 'Continue Watching');

  const [liveChannels, setLiveChannels] = useState<LiveChannel[]>([]);
  const [liveRefresh, setLiveRefresh] = useState(0);
  useFocusEffect(useCallback(() => {
    let active = true;
    void listLiveChannels().then(channels => {
      if (active) setLiveChannels(channels);
    }).catch(() => {});
    return () => { active = false; };
  }, [liveRefresh]));
  const portalLiveChannels = liveChannels
    .filter(channel => isKannadaLiveChannel(channel) === (portalMode === 'kannada'))
    .sort((a, b) => Number(b.isLive) - Number(a.isLive));

  const featuredTitle = useMemo((): string => {
    const typeName = activeHomeType.label;

    if (portalMode === 'kannada') {
      if (selectedTypeId === MAIN_TYPE_IDS.ALL) {
        return 'Kannada Entertainment';
      }
      return `Kannada ${typeName}`;
    }

    // All Indian Languages Portal
    const langName = selectedIndianLanguage === 'all' ? '' :
      indianLanguagePills.find((pill) => pill.langKey === selectedIndianLanguage)?.label || selectedIndianLanguage;

    if (selectedTypeId === MAIN_TYPE_IDS.ALL) {
      return langName ? `${langName} Entertainment` : 'All Indian Cinema & Shows';
    }
    return langName ? `${langName} ${typeName}` : `Indian ${typeName}`;
  }, [portalMode, selectedTypeId, selectedIndianLanguage, activeHomeType.label, indianLanguagePills]);

  return (
    <View style={styles.container}>
      <OttTopBar
        transparent={false}
        floating={false}
        brandText="MaxxPixels"
        title={portalMode === 'kannada' ? 'Kannada Cinema' : 'All Indian Languages'}
        onPortalPress={() => navigation.navigate('PortalSelection')}
        onSearchPress={() => navigation.navigate('Explore')}
        onNotificationsPress={() => navigation.navigate('Notifications')}
        onCastPress={() => {}}
      />

      <ScrollView
        contentContainerStyle={[
          styles.scrollContent,
          { paddingBottom: insets.bottom + 80 },
        ]}
        showsVerticalScrollIndicator={false}
        refreshControl={
          <RefreshControl
            refreshing={refreshing}
            onRefresh={() => {
              setLiveRefresh(value => value + 1);
              void onRefresh();
            }}
            tintColor={AppTheme.primary}
            colors={[AppTheme.primary]}
          />
        }
      >
        <FilterPillBar<PortalPill>
          items={portalPills}
          selectedId={activePillId}
          onSelect={handlePillSelect}
          size="normal"
          containerStyle={styles.topHubContainer}
          isItemSelected={(item, selId) => String(item.id) === String(selId)}
        />
        {/* 2. HEADING & UPGRADE ROW */}
        <FeaturedHeadingRow
          title={featuredTitle}
          onUpgradePress={() => navigation.navigate('Subscription')}
        />

        {/* 3. HERO BANNER CAROUSEL (Strictly filtered by Portal + Language + Main Type) */}
        <HeroCarousel
          items={heroBanners}
          watchlistMap={watchlistMap}
          onWatchlistToggle={toggleWatchlist}
          onItemPress={(item) => navigation.navigate('Details', { movie: item })}
          loading={loading}
          autoPlayIntervalMs={isFocused ? 5000 : 0}
        />

        {filteredContinueWatching.length > 0 && (
          <ContentRail
            title={resumeTitle}
            items={filteredContinueWatching}
            isLandscape={continueWatchingSection?.landscape}
            showProgress
            onItemPress={(item) => navigation.navigate('Details', { movie: item })}
            onSeeAllPress={() => navigation.navigate('CategoryContent', { title: resumeTitle, initialItems: filteredContinueWatching })}
          />
        )}

        {/* Top AdMob Banner below Hero Carousel */}
        <AdMobBanner style={{ marginVertical: 8 }} />

        <LiveChannelRail
          title={portalMode === 'kannada' ? 'Kannada Live TV' : 'All Indian Languages Live TV'}
          channels={portalLiveChannels}
          onWatch={channelId => navigation.navigate('LiveTV', { section: portalMode, channelId })}
          onSeeAll={() => navigation.navigate('LiveTV', { section: portalMode })}
        />

        {/* 4. RAILS CONTENT SECTION */}
        {(loading || loadingLanguage) && filteredAllItems.length === 0 ? (
          <View style={styles.loadingContainer}>
            <ActivityIndicator size="large" color="#E50914" />
          </View>
        ) : filteredAllItems.length === 0 && filteredSections.length === 0 ? (
          <EmptyStateView
            title={error ? 'Unable to load the catalog' : `No ${featuredTitle} content available`}
            subtitle={error ? 'Pull down to try again.' : 'Exciting new releases and titles are arriving soon!'}
          />
        ) : homeRails.length > 0 ? (
          <>
            {homeRails.map((rail) => (
              <ContentRail
                key={rail.key}
                title={rail.title}
                items={rail.items}
                isLandscape={rail.landscape}
                isSquare={rail.square}
                variant={rail.ranked ? RailVariant.ranked : RailVariant.standard}
                onItemPress={(item) => navigation.navigate('Details', { movie: item })}
                onSeeAllPress={() => navigation.navigate('CategoryContent', { title: rail.title, initialItems: rail.items })}
              />
            ))}
          </>
        ) : (
          <MainTypeRails
            portalMode={portalMode}
            selectedTypeId={typeof selectedTypeId === 'number' ? selectedTypeId : MAIN_TYPE_IDS.ALL}
            selectedIndianLanguage={selectedIndianLanguage}
            moviesPool={moviesPool}
            podcastsPool={podcastsPool}
            songsPool={songsPool}
            seriesPool={seriesPool}
            microDramaPool={microDramaPool}
            shortsPool={shortsPool}
            aiCinemaPool={aiCinemaPool}
            teluguPool={teluguPool}
            tamilPool={tamilPool}
            hindiPool={hindiPool}
            malayalamPool={malayalamPool}
            otherIndianPool={otherIndianPool}
            teluguMovies={teluguMovies}
            tamilMovies={tamilMovies}
            hindiMovies={hindiMovies}
            malayalamMovies={malayalamMovies}
            otherIndianMovies={otherIndianMovies}
            teluguSongs={teluguSongs}
            tamilSongs={tamilSongs}
            hindiSongs={hindiSongs}
            malayalamSongs={malayalamSongs}
            otherIndianSongs={otherIndianSongs}
            teluguSeries={teluguSeries}
            tamilSeries={tamilSeries}
            hindiSeries={hindiSeries}
            malayalamSeries={malayalamSeries}
            teluguPodcasts={teluguPodcasts}
            tamilPodcasts={tamilPodcasts}
            hindiPodcasts={hindiPodcasts}
            malayalamPodcasts={malayalamPodcasts}
            filteredAllItems={filteredAllItems}
            filteredSections={filteredSections}
            onItemPress={(item) => navigation.navigate('Details', { movie: item })}
            onSeeAllPress={(params) => navigation.navigate('CategoryContent', params)}
            onTypeSelect={(typeId) => setSelectedTypeId(typeId)}
          />
        )}

        {/* 5. GOOGLE ADMOB BANNER */}
        <AdMobBanner style={{ marginVertical: 12 }} />

        {/* 6. BOTTOM PROMOTIONAL UPGRADE BANNER */}
        <FeedUpgradeBanner
          title={portalMode === 'kannada' ? 'Your MaxxPixels Kannada Feed' : 'Your MaxxPixels Indian Cinema Feed'}
          onSubscribePress={() => navigation.navigate('Subscription')}
        />
      </ScrollView>
    </View>
  );
};

export default HomeScreen;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: AppTheme.background,
  },
  scrollContent: {
    paddingBottom: 40,
  },
  topHubContainer: {
    marginTop: 8,
    marginBottom: 4,
  },
  loadingContainer: {
    paddingVertical: 48,
    alignItems: 'center',
    justifyContent: 'center',
  },
});

