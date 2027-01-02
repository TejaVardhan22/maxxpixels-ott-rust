import React, { useCallback, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  View,
  TouchableOpacity,
  Image,
  Platform,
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
import { ContentRail, RailVariant } from '../../components/ContentRail';
import { LiveChannelRail } from '../../components/LiveChannelRail';
import { isKannadaLiveChannel, listLiveChannels, type LiveChannel } from '../../services/liveChannelService';
import { useHomeCatalog } from '../../hooks/useHomeCatalog';
import { useAuth } from '../../context/AuthContext';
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
  const { user } = useAuth();

  const {
    portalMode,
    selectedTypeId,
    activeHomeType,
    homeRails,
    selectedIndianLanguage,
    portalPills,
    indianLanguagePills,
    activePillId,
    handlePillSelect,
    heroBanners,
    loading,
    refreshing,
    error,
    watchlistMap,
    onRefresh,
    toggleWatchlist,
  } = useHomeCatalog(initialTypeId, initialLang);
  const hasLiveRail = homeRails.some(rail => rail.live);
  const [liveChannels, setLiveChannels] = useState<LiveChannel[]>([]);
  const [liveRefresh, setLiveRefresh] = useState(0);
  useFocusEffect(useCallback(() => {
    if (!hasLiveRail) return;
    let active = true;
    void listLiveChannels().then(channels => {
      if (active) setLiveChannels(channels);
    }).catch(() => {});
    return () => { active = false; };
  }, [hasLiveRail, liveRefresh]));
  const portalLiveChannels = liveChannels
    .filter(channel => isKannadaLiveChannel(channel) === (portalMode === 'kannada'))
    .sort((a, b) => Number(b.isLive) - Number(a.isLive));

  // Prioritize continue watching rail at the top, then other sections
  const continueWatchingRail = homeRails.find(rail => rail.showProgress);
  const otherRails = homeRails.filter(rail => !rail.showProgress && !rail.live);

  const visibleRails = [
    continueWatchingRail?.showProgress ? continueWatchingRail : null,
    ...otherRails.filter(rail => rail.items && rail.items.length > 0),
  ].filter(Boolean) as typeof otherRails;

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

        {/* 2. PROFILE AVATAR ROW */}
        <View style={styles.profileRow}>
          <TouchableOpacity
            activeOpacity={0.8}
            onPress={() => navigation.navigate('Profile')}
            style={styles.profileTouchable}
          >
            <Image
              source={user?.image ? { uri: user.image } : require('../../assets/images/profile.png')}
              style={styles.profileImage}
            />
            {user?.fullName && <Text style={styles.profileName}>{user?.fullName}</Text>}
          </TouchableOpacity>
        </View>

        {/* 3. HERO BANNER CAROUSEL (Strictly filtered by Portal + Language + Main Type) */}
        <HeroCarousel
          items={heroBanners}
          watchlistMap={watchlistMap}
          onWatchlistToggle={toggleWatchlist}
          onItemPress={(item) => navigation.navigate('Details', { movie: item })}
          loading={loading}
          autoPlayIntervalMs={isFocused ? 5000 : 0}
        />

        {/* Top AdMob Banner below Hero Carousel */}
        <AdMobBanner style={{ marginVertical: 8 }} />

        {/* 4. RAILS CONTENT SECTION */}
        {loading && visibleRails.length === 0 ? (
          <View style={styles.loadingContainer}>
            <ActivityIndicator size="large" color="#E50914" />
          </View>
        ) : visibleRails.length === 0 ? (
          <EmptyStateView
            title={error ? 'Unable to load the catalog' : `No ${featuredTitle} collections available`}
            subtitle={error ? 'Pull down to try again.' : 'Check back for new collections.'}
          />
        ) : (
          <>
            {/* Continue Watching rail - always first if available */}{continueWatchingRail?.showProgress ? (
              <ContentRail
                key={continueWatchingRail!.key}
                title={continueWatchingRail!.title}
                items={continueWatchingRail!.items}
                showProgress={continueWatchingRail!.showProgress}
                isLandscape={continueWatchingRail!.landscape}
                isSquare={continueWatchingRail!.square}
                variant={RailVariant.standard}
                onItemPress={(item) => navigation.navigate('Details', { movie: item })}
                onSeeAllPress={() => navigation.navigate('CategoryContent', { title: continueWatchingRail!.title, initialItems: continueWatchingRail!.items })}
              />
            ) : null}

            {visibleRails.map((rail) => rail.live ? (
              <LiveChannelRail
                key={rail.key}
                title={rail.title}
                channels={portalLiveChannels}
                onWatch={channelId => navigation.navigate('LiveTV', { section: portalMode, channelId })}
                onSeeAll={() => navigation.navigate('LiveTV', { section: portalMode })}
              />
            ) : (
              <ContentRail
                key={rail.key}
                title={rail.title}
                items={rail.items}
                showProgress={rail.showProgress}
                isLandscape={rail.landscape}
                isSquare={rail.square}
                variant={rail.ranked ? RailVariant.ranked : RailVariant.standard}
                onItemPress={(item) => navigation.navigate('Details', { movie: item })}
                onSeeAllPress={() => navigation.navigate('CategoryContent', { title: rail.title, initialItems: rail.items })}
              />
            ))}
          </>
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
  profileRow: {
    flexDirection: 'row',
    alignItems: 'center',
    marginHorizontal: 16,
    marginBottom: 8,
  },
  profileTouchable: {
    borderRadius: 20,
    padding: 4,
    backgroundColor: 'rgba(255, 255, 255, 0.1)',
  },
  profileImage: {
    width: 36,
    height: 36,
    borderRadius: 18,
  },
  profileName: {
    color: '#FFFFFF',
    fontSize: 12,
    marginLeft: 8,
    fontWeight: '600',
  },
});

