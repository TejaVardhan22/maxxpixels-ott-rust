import React, { useCallback, useEffect, useState } from 'react';
import {
  ActivityIndicator,
  Dimensions,
  FlatList,
  Image,
  Platform,
  RefreshControl,
  Share,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useNavigation, useFocusEffect } from '@react-navigation/native';
import Svg, { Defs, LinearGradient, Stop, Rect } from 'react-native-svg';
import {
  Flame,
  Sparkles,
  Bell,
  BellRing,
  Share2,
  Play,
  Plus,
  Check,
  Film,
  Calendar,
  Trophy,
  Crown,
} from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { AppConfig } from '../../core/config';
import { CatalogService } from '../../services/catalogService';
import { EngagementService } from '../../services/engagementService';
import { AuthService } from '../../services/authService';
import { CatalogItem, getBackgroundUrl, getPosterUrl } from '../../types';
import { useAuth } from '../../context/AuthContext';
import { Toast } from '../../components/Toast';
import { AdMobBanner } from '../../components/AdMobBanner';
import { ApiClient } from '../../services/apiClient';

const { width: SCREEN_WIDTH } = Dimensions.get('window');
const CARD_MEDIA_HEIGHT = Math.round((SCREEN_WIDTH - 32) * (9 / 16));

type HotTabType = 'all' | 'coming_soon' | 'trending' | 'top10';

interface HotTabOption {
  id: HotTabType;
  label: string;
  icon: React.ComponentType<{ size?: number; color?: string; fill?: string }>;
}

const TAB_OPTIONS: HotTabOption[] = [
  { id: 'all', label: '🔥 All New', icon: Flame },
  { id: 'coming_soon', label: '🗓️ Coming Soon', icon: Calendar },
  { id: 'trending', label: "🍿 Everyone's Watching", icon: Sparkles },
  { id: 'top10', label: '🏆 Top 10', icon: Trophy },
];

const MONTH_NAMES = ['JAN', 'FEB', 'MAR', 'APR', 'MAY', 'JUN', 'JUL', 'AUG', 'SEP', 'OCT', 'NOV', 'DEC'];

const LANGUAGE_LABELS: Record<string, string> = {
  kn: 'Kannada',
  kannada: 'Kannada',
  hi: 'Hindi',
  hindi: 'Hindi',
  ta: 'Tamil',
  tamil: 'Tamil',
  te: 'Telugu',
  telugu: 'Telugu',
  ml: 'Malayalam',
  malayalam: 'Malayalam',
  mr: 'Marathi',
  marathi: 'Marathi',
  bn: 'Bengali',
  bengali: 'Bengali',
  gu: 'Gujarati',
  gujarati: 'Gujarati',
  pa: 'Punjabi',
  punjabi: 'Punjabi',
  en: 'English',
  english: 'English',
};

const formatLanguageLabel = (raw?: string): string => {
  if (!raw) return '';
  const trimmed = String(raw).trim();
  if (!trimmed) return '';
  const lower = trimmed.toLowerCase();
  return LANGUAGE_LABELS[lower] || trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
};

const formatMaturityLabel = (raw?: string): string => {
  if (!raw) return '';
  const cleaned = String(raw).trim().toUpperCase().replace(/_/g, ' ');
  if (cleaned === 'UA 13+' || cleaned === 'UA13+') return 'U/A 13+';
  if (cleaned === 'UA 16+' || cleaned === 'UA16+') return 'U/A 16+';
  if (cleaned === 'UA 7+' || cleaned === 'UA7+') return 'U/A 7+';
  return cleaned;
};

const formatDurationLabel = (seconds?: number): string => {
  if (!seconds || seconds <= 0) return '';
  const totalMins = Math.max(1, Math.round(seconds / 60));
  if (totalMins >= 60) {
    const hrs = Math.floor(totalMins / 60);
    const mins = totalMins % 60;
    return mins > 0 ? `${hrs}h ${mins}m` : `${hrs}h`;
  }
  return `${totalMins} min`;
};

const CONTENT_TYPE_LABELS: Record<number, string> = {
  1: 'Movie',
  2: 'Song',
  3: 'Short Film',
  4: 'Micro-Drama',
  5: 'Podcast',
  6: 'Web Series',
  7: 'AI Cinema',
};

type ReleaseDateDetails = {
  month: string;
  day: string;
  releaseBadge: string;
  fullText: string;
  isFuture: boolean;
} | null;

const parseRealDate = (raw?: string): Date | null => {
  if (!raw) return null;
  const trimmed = String(raw).trim();
  if (!trimmed || /^\d{4}$/.test(trimmed)) return null;
  const isoMatch = trimmed.match(/^(\d{4})-(\d{1,2})-(\d{1,2})/);
  if (isoMatch) {
    const d = new Date(
      Number(isoMatch[1]),
      Number(isoMatch[2]) - 1,
      Number(isoMatch[3]),
    );
    return isNaN(d.getTime()) ? null : d;
  }
  const parsed = new Date(trimmed);
  return isNaN(parsed.getTime()) ? null : parsed;
};

const getReleaseDateDetails = (item: CatalogItem): ReleaseDateDetails => {
  const rawDate = item.scheduledPublishAt || item.releaseDate;
  const parsed = parseRealDate(rawDate);
  if (!parsed) return null;

  const m = MONTH_NAMES[parsed.getMonth()];
  const d = String(parsed.getDate()).padStart(2, '0');
  const year = parsed.getFullYear();
  const todayStart = new Date();
  todayStart.setHours(0, 0, 0, 0);
  const isFuture = parsed > todayStart || String(item.status || '').toUpperCase() === 'SCHEDULED';

  return {
    month: m,
    day: d,
    releaseBadge: isFuture ? `Coming ${d} ${m}` : `Released ${d} ${m}`,
    fullText: isFuture ? `Arriving ${d} ${m} ${year}` : `Released ${d} ${m} ${year}`,
    isFuture,
  };
};

const dedupeCatalogItems = (items: CatalogItem[]): CatalogItem[] => {
  const seen = new Set<string>();
  const out: CatalogItem[] = [];
  for (const item of items) {
    const key = String(item?.id ?? '').trim();
    if (!key || key === '0' || !item.name || item.name === 'Untitled' || seen.has(key)) {
      continue;
    }
    seen.add(key);
    out.push(item);
  }
  return out;
};

const itemTimestamp = (item: CatalogItem): number => {
  const rel = parseRealDate(item.releaseDate);
  if (rel) return rel.getTime();
  if (item.createdAt) {
    const cr = new Date(item.createdAt);
    if (!isNaN(cr.getTime())) return cr.getTime();
  }
  return 0;
};

export const NewHotScreen: React.FC = () => {
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<any>();
  const { user } = useAuth();

  const [activeTab, setActiveTab] = useState<HotTabType>('all');
  const [allItems, setAllItems] = useState<CatalogItem[]>([]);
  const [comingSoonItems, setComingSoonItems] = useState<CatalogItem[]>([]);
  const [trendingItems, setTrendingItems] = useState<CatalogItem[]>([]);
  const [top10Items, setTop10Items] = useState<CatalogItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  // User engagement state
  const [remindedIds, setRemindedIds] = useState<Record<string, boolean>>({});
  const [watchlistMap, setWatchlistMap] = useState<Record<string, boolean>>({});

  useEffect(() => {
    let current = true;
    setRemindedIds({});
    if (user?.id) {
      void ApiClient.getApi('notifications/reminders').then((ids) => {
        if (current && Array.isArray(ids)) setRemindedIds(Object.fromEntries(ids.map(id => [String(id), true])));
      }).catch(() => {});
    }
    return () => { current = false; };
  }, [user?.id]);

  const loadData = useCallback(async (isRefresh = false) => {
    if (!isRefresh) setLoading(true);
    try {
      const [latestReleases, trendingList, scheduledList] = await Promise.all([
        CatalogService.getLatestReleases(30),
        CatalogService.getNewAndHot(),
        CatalogService.getComingSoon(20),
      ]);

      let fallbackSections: CatalogItem[] = [];
      if (latestReleases.length === 0 && trendingList.length === 0) {
        const homeCatalog = await CatalogService.getHomeCatalog().catch(() => ({
          banners: [],
          sections: [],
          latest: [],
          types: [],
          categories: [],
          errors: [],
        }));
        fallbackSections = [
          ...homeCatalog.latest,
          ...homeCatalog.sections.flatMap((s) => s.data),
        ];
      }

      const uniqueAll = dedupeCatalogItems([...latestReleases, ...fallbackSections]).sort(
        (a, b) => itemTimestamp(b) - itemTimestamp(a),
      );

      const now = new Date();
      const upcomingFromAll = uniqueAll.filter((item) => {
        const dt = parseRealDate(item.scheduledPublishAt || item.releaseDate);
        return (
          String(item.status || '').toUpperCase() === 'SCHEDULED' ||
          Boolean(dt && dt > now)
        );
      });
      const uniqueComingSoon = dedupeCatalogItems([...scheduledList, ...upcomingFromAll]).sort(
        (a, b) => {
          const tA = parseRealDate(a.scheduledPublishAt || a.releaseDate)?.getTime() ?? Number.MAX_SAFE_INTEGER;
          const tB = parseRealDate(b.scheduledPublishAt || b.releaseDate)?.getTime() ?? Number.MAX_SAFE_INTEGER;
          return tA - tB;
        },
      );

      const uniqueTrending = dedupeCatalogItems([
        ...trendingList,
        ...[...uniqueAll].sort((a, b) => Number(b.viewCount || 0) - Number(a.viewCount || 0)),
      ]);

      const rankedTop10 = [...uniqueTrending]
        .sort((a, b) => {
          const viewsDiff = Number(b.viewCount || 0) - Number(a.viewCount || 0);
          if (viewsDiff !== 0) return viewsDiff;
          return Number(Boolean(b.isTrending)) - Number(Boolean(a.isTrending));
        })
        .slice(0, 10);

      setAllItems(uniqueAll);
      setComingSoonItems(uniqueComingSoon);
      setTrendingItems(uniqueTrending.slice(0, 20));
      setTop10Items(rankedTop10);
    } catch {
      setAllItems([]);
      setComingSoonItems([]);
      setTrendingItems([]);
      setTop10Items([]);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    loadData();
  }, [loadData]);

  // Sync Watchlist
  useFocusEffect(
    useCallback(() => {
      let active = true;
      if (!AuthService.authToken) {
        setWatchlistMap({});
        return;
      }
      EngagementService.getWatchlist().then((items) => {
        if (active) {
          setWatchlistMap(Object.fromEntries(items.map((item) => [String(item.contentId ?? item.id), true])));
        }
      });
      return () => {
        active = false;
      };
    }, [])
  );

  const toggleRemind = async (item: CatalogItem) => {
    if (!AuthService.authToken) {
      Toast.info('Sign in to save a release reminder.');
      navigation.navigate('Login');
      return;
    }
    const id = Number(item.id);
    if (!Number.isSafeInteger(id) || id <= 0) return;
    const next = !remindedIds[String(id)];
    try {
      if (next) await ApiClient.putApi(`notifications/reminders/${id}`, {});
      else await ApiClient.deleteApi(`notifications/reminders/${id}`);
      setRemindedIds(previous => ({ ...previous, [String(id)]: next }));
      Toast.info(next ? 'Release reminder saved.' : 'Release reminder removed.');
    } catch {
      Toast.error('Could not update the reminder. Please try again.');
    }
  };

  const toggleWatchlist = async (item: CatalogItem) => {
    if (!AuthService.authToken) {
      Toast.info('Please sign in to save titles to your watchlist.', 'Sign In Required');
      navigation.navigate('Login');
      return;
    }
    const key = String(item.id);
    const removing = !!watchlistMap[key];
    const ok = removing
      ? await EngagementService.removeWatchlist(item.id)
      : await EngagementService.addWatchlist(item.id, item.videoType);

    if (!ok) {
      Toast.error('Unable to update watchlist. Please try again.');
      return;
    }

    setWatchlistMap((prev) => ({ ...prev, [key]: !removing }));
    Toast.success(removing ? `Removed from Watchlist` : `Added to Watchlist`);
  };

  const handleShare = async (item: CatalogItem) => {
    try {
      const refCode = user?.referenceCode || AuthService.currentUser?.referenceCode;
      const shareUrl = AppConfig.getContentShareUrl(item, {
        referralCode: refCode,
      });
      const appUrl = AppConfig.getAppShareUrl(refCode);
      const message = `🎬 Watch "${item.name}" on MaxxPixels!\n\n🍿 Stream in 4K UHD with Dolby Atmos:\n${shareUrl}\n\n📲 Or open in the MaxxPixels App:\n${appUrl}`;

      await Share.share(
        Platform.OS === 'ios'
          ? {
              url: shareUrl,
              message,
              title: `Watch ${item.name} on MaxxPixels`,
            }
          : {
              message,
              title: `Watch ${item.name} on MaxxPixels`,
            },
        {
          dialogTitle: `Share ${item.name}`,
        }
      );
    } catch {}
  };

  const getFilteredItems = (): CatalogItem[] => {
    switch (activeTab) {
      case 'coming_soon':
        return comingSoonItems;
      case 'trending':
        return trendingItems;
      case 'top10':
        return top10Items;
      case 'all':
      default:
        return allItems;
    }
  };

  const filteredItems = getFilteredItems();

  return (
    <View style={[styles.container, { paddingTop: insets.top }]}>
      {/* Top Header */}
      <View style={styles.header}>
        <View style={styles.headerTitleRow}>
          <View style={styles.flameCircle}>
            <Flame size={20} color="#EF4444" fill="#EF4444" />
          </View>
          <View>
            <Text style={styles.headerTitle}>New & Hot</Text>
            <Text style={styles.headerSubtitle}>
              Fresh drops, trending titles & upcoming premieres
            </Text>
          </View>
        </View>
      </View>

      {/* Segmented Filter Pills */}
      <View style={styles.tabsContainer}>
        <FlatList
          horizontal
          showsHorizontalScrollIndicator={false}
          data={TAB_OPTIONS}
          keyExtractor={(t) => t.id}
          contentContainerStyle={styles.tabsScroll}
          renderItem={({ item: tab }) => {
            const active = activeTab === tab.id;
            return (
              <TouchableOpacity
                activeOpacity={0.8}
                onPress={() => setActiveTab(tab.id)}
                style={[styles.tabPill, active && styles.tabPillActive]}
              >
                <Text style={[styles.tabPillText, active && styles.tabPillTextActive]}>
                  {tab.label}
                </Text>
              </TouchableOpacity>
            );
          }}
        />
      </View>

      {/* AdMob Banner for New & Hot */}
      <AdMobBanner style={{ marginVertical: 6 }} />

      {/* Feed List */}
      {loading && allItems.length === 0 ? (
        <View style={styles.centerLoading}>
          <ActivityIndicator size="large" color={AppTheme.primary} />
          <Text style={styles.loadingText}>Fetching hottest premieres...</Text>
        </View>
      ) : (
        <FlatList
          data={filteredItems}
          keyExtractor={(item, index) => `${item.id}-${activeTab}-${index}`}
          contentContainerStyle={[styles.listContent, { paddingBottom: insets.bottom + 80 }]}
          showsVerticalScrollIndicator={false}
          refreshControl={
            <RefreshControl
              refreshing={refreshing}
              onRefresh={() => {
                setRefreshing(true);
                loadData(true);
              }}
              tintColor={AppTheme.primary}
              colors={[AppTheme.primary]}
            />
          }
          ListEmptyComponent={
            <View style={styles.emptyContainer}>
              <Calendar size={42} color="#64748B" />
              <Text style={styles.emptyTitle}>
                {activeTab === 'coming_soon'
                  ? 'No Upcoming Scheduled Releases Yet'
                  : 'Nothing Here Right Now'}
              </Text>
              <Text style={styles.emptySub}>
                {activeTab === 'coming_soon'
                  ? 'Check out the latest drops and trending titles in All New.'
                  : 'Pull down to refresh or check back shortly for new premieres.'}
              </Text>
              {activeTab !== 'all' && (
                <TouchableOpacity
                  activeOpacity={0.85}
                  onPress={() => setActiveTab('all')}
                  style={styles.emptyActionBtn}
                >
                  <Text style={styles.emptyActionText}>Browse All New</Text>
                </TouchableOpacity>
              )}
            </View>
          }
          renderItem={({ item, index }) => {
            const backdrop = getBackgroundUrl(item) || getPosterUrl(item);
            const isReminded = !!remindedIds[String(item.id)];
            const isWatchlisted = !!watchlistMap[String(item.id)];
            const isTop10 = activeTab === 'top10';
            const rank = index + 1;
            const dateInfo = getReleaseDateDetails(item);
            const hasReleaseDate = !!dateInfo;
            const isUpcoming =
              activeTab === 'coming_soon' ||
              String(item.status || '').toUpperCase() === 'SCHEDULED' ||
              Boolean(dateInfo?.isFuture);

            const metadataList = [
              item.categoryName || CONTENT_TYPE_LABELS[item.typeId] || '',
              formatLanguageLabel(item.language || item.originalLanguageCode),
              !hasReleaseDate && item.releaseYear ? item.releaseYear : '',
              formatMaturityLabel(item.maturityRating) || 'U/A 13+',
              formatDurationLabel(item.videoDuration),
            ].filter(Boolean);

            return (
              <View style={styles.feedCard}>
                {/* Timeline / Rank Header */}
                <View style={styles.timelineRow}>
                  {isTop10 ? (
                    <View style={styles.rankBadge}>
                      <Text style={styles.rankTopText}>TOP</Text>
                      <Text style={styles.rankNumberText}>{rank}</Text>
                    </View>
                  ) : hasReleaseDate ? (
                    <View style={styles.dateBadge}>
                      <Text style={styles.dateMonth}>{dateInfo!.month}</Text>
                      <Text style={styles.dateDay}>{dateInfo!.day}</Text>
                    </View>
                  ) : null}

                  <View style={styles.metaWrap}>
                    <View style={styles.titleBadgeRow}>
                      <Text style={styles.metaTitle} numberOfLines={1}>
                        {item.name}
                      </Text>
                      {item.isPremium === 1 && (
                        <View style={styles.vipBadge}>
                          <Crown size={10} color="#FBBF24" />
                          <Text style={styles.vipBadgeText}>VIP 4K</Text>
                        </View>
                      )}
                    </View>
                    <Text style={styles.metaSub} numberOfLines={1}>
                      {metadataList.join(' • ') || 'Exclusive on MaxxPixels'}
                    </Text>
                  </View>
                </View>

                {/* Media Artwork */}
                <TouchableOpacity
                  activeOpacity={0.92}
                  onPress={() => navigation.navigate('Details', { movie: item })}
                  style={styles.mediaContainer}
                >
                  {backdrop ? (
                    <Image source={{ uri: backdrop }} style={styles.mediaImage} resizeMode="cover" />
                  ) : (
                    <View style={styles.mediaPlaceholder}>
                      <Film size={44} color="rgba(255,255,255,0.3)" />
                    </View>
                  )}

                  {/* Gradient Overlay */}
                  <Svg style={StyleSheet.absoluteFill}>
                    <Defs>
                      <LinearGradient id={`cardGrad-${item.id}-${index}`} x1="0" y1="0" x2="0" y2="1">
                        <Stop offset="0" stopColor="#08090C" stopOpacity="0.1" />
                        <Stop offset="0.6" stopColor="#08090C" stopOpacity="0.2" />
                        <Stop offset="1" stopColor="#08090C" stopOpacity="0.9" />
                      </LinearGradient>
                    </Defs>
                    <Rect x="0" y="0" width="100%" height="100%" fill={`url(#cardGrad-${item.id}-${index})`} />
                  </Svg>

                  {/* Center Play Button */}
                  <View style={styles.playOverlay}>
                    <View style={styles.playCircle}>
                      <Play size={22} color="#08090C" fill="#08090C" style={{ marginLeft: 2 }} />
                    </View>
                  </View>

                  {/* Status Pill Badge */}
                  {isTop10 || hasReleaseDate ? (
                    <View style={styles.cardStatusBadge}>
                      <Text style={styles.cardStatusText}>
                        {isTop10 ? `#${rank} in India` : dateInfo!.releaseBadge.toUpperCase()}
                      </Text>
                    </View>
                  ) : null}
                </TouchableOpacity>

                {/* Action Bar */}
                <View style={styles.actionRow}>
                  {isUpcoming ? (
                    <TouchableOpacity
                      activeOpacity={0.85}
                      onPress={() => toggleRemind(item)}
                      style={styles.watchNowButton}
                    >
                      {isReminded ? (
                        <BellRing size={16} color="#08090C" fill="#F59E0B" />
                      ) : (
                        <Bell size={16} color="#08090C" />
                      )}
                      <Text style={styles.watchNowText}>
                        {isReminded ? 'Reminded' : 'Remind Me'}
                      </Text>
                    </TouchableOpacity>
                  ) : (
                    <TouchableOpacity
                      activeOpacity={0.85}
                      onPress={() => navigation.navigate('Details', { movie: item })}
                      style={styles.watchNowButton}
                    >
                      <Play size={16} color="#08090C" fill="#08090C" />
                      <Text style={styles.watchNowText}>Watch Now</Text>
                    </TouchableOpacity>
                  )}

                  {/* Right Action Icons */}
                  <View style={styles.actionsRight}>
                    {isUpcoming && (
                      <TouchableOpacity
                        activeOpacity={0.7}
                        onPress={() => navigation.navigate('Details', { movie: item })}
                        style={styles.iconBtn}
                      >
                        <Play size={20} color="#94A3B8" />
                        <Text style={styles.btnLabel}>Trailer</Text>
                      </TouchableOpacity>
                    )}

                    <TouchableOpacity
                      activeOpacity={0.7}
                      onPress={() => toggleWatchlist(item)}
                      style={styles.iconBtn}
                    >
                      {isWatchlisted ? (
                        <Check size={20} color="#34D399" />
                      ) : (
                        <Plus size={20} color="#94A3B8" />
                      )}
                      <Text style={[styles.btnLabel, isWatchlisted && { color: '#34D399' }]}>
                        {isWatchlisted ? 'Added' : 'Watchlist'}
                      </Text>
                    </TouchableOpacity>

                    <TouchableOpacity
                      activeOpacity={0.7}
                      onPress={() => handleShare(item)}
                      style={styles.iconBtn}
                    >
                      <Share2 size={20} color="#94A3B8" />
                      <Text style={styles.btnLabel}>Share</Text>
                    </TouchableOpacity>
                  </View>
                </View>

                {/* Description Synopsis */}
                {item.description ? (
                  <Text style={styles.description} numberOfLines={3}>
                    {item.description}
                  </Text>
                ) : (
                  <Text style={styles.description} numberOfLines={2}>
                    Stream {item.name} in high definition only on {AppConfig.appName}.
                  </Text>
                )}
              </View>
            );
          }}
        />
      )}
    </View>
  );
};

export default NewHotScreen;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: AppTheme.background,
  },
  header: {
    paddingHorizontal: 16,
    paddingTop: 12,
    paddingBottom: 10,
    borderBottomWidth: 1,
    borderBottomColor: 'rgba(255, 255, 255, 0.06)',
  },
  headerTitleRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  flameCircle: {
    width: 38,
    height: 38,
    borderRadius: 12,
    backgroundColor: 'rgba(239, 68, 68, 0.15)',
    borderWidth: 1,
    borderColor: 'rgba(239, 68, 68, 0.3)',
    justifyContent: 'center',
    alignItems: 'center',
  },
  headerTitle: {
    color: '#FFFFFF',
    fontSize: 22,
    fontWeight: '900',
    letterSpacing: 0.3,
  },
  headerSubtitle: {
    color: '#94A3B8',
    fontSize: 12,
    fontWeight: '500',
    marginTop: 2,
  },
  tabsContainer: {
    paddingVertical: 10,
    borderBottomWidth: 1,
    borderBottomColor: 'rgba(255, 255, 255, 0.05)',
  },
  tabsScroll: {
    paddingHorizontal: 16,
    gap: 8,
  },
  tabPill: {
    paddingHorizontal: 16,
    paddingVertical: 8,
    borderRadius: 20,
    backgroundColor: 'rgba(255, 255, 255, 0.06)',
    borderWidth: 1,
    borderColor: 'rgba(255, 255, 255, 0.08)',
  },
  tabPillActive: {
    backgroundColor: '#FFFFFF',
    borderColor: '#FFFFFF',
  },
  tabPillText: {
    color: '#94A3B8',
    fontSize: 13,
    fontWeight: '700',
  },
  tabPillTextActive: {
    color: '#08090C',
    fontWeight: '800',
  },
  listContent: {
    paddingTop: 10,
  },
  feedCard: {
    paddingHorizontal: 16,
    paddingVertical: 16,
    borderBottomWidth: 1,
    borderBottomColor: 'rgba(255, 255, 255, 0.06)',
  },
  timelineRow: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: 12,
  },
  dateBadge: {
    width: 46,
    height: 46,
    borderRadius: 12,
    backgroundColor: '#1E222A',
    borderWidth: 1,
    borderColor: 'rgba(255, 255, 255, 0.1)',
    justifyContent: 'center',
    alignItems: 'center',
    marginRight: 12,
  },
  dateMonth: {
    color: '#EF4444',
    fontSize: 10,
    fontWeight: '900',
    letterSpacing: 0.5,
  },
  dateDay: {
    color: '#FFFFFF',
    fontSize: 16,
    fontWeight: '900',
  },
  rankBadge: {
    width: 46,
    height: 46,
    borderRadius: 12,
    backgroundColor: 'rgba(245, 158, 11, 0.15)',
    borderWidth: 1.5,
    borderColor: '#F59E0B',
    justifyContent: 'center',
    alignItems: 'center',
    marginRight: 12,
  },
  rankTopText: {
    color: '#F59E0B',
    fontSize: 9,
    fontWeight: '900',
    letterSpacing: 0.5,
  },
  rankNumberText: {
    color: '#FFFFFF',
    fontSize: 17,
    fontWeight: '900',
  },
  metaWrap: {
    flex: 1,
  },
  titleBadgeRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  metaTitle: {
    color: '#FFFFFF',
    fontSize: 17,
    fontWeight: '800',
    flexShrink: 1,
  },
  vipBadge: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 3,
    backgroundColor: 'rgba(245, 158, 11, 0.2)',
    paddingHorizontal: 6,
    paddingVertical: 2,
    borderRadius: 4,
    borderWidth: 0.5,
    borderColor: '#F59E0B',
  },
  vipBadgeText: {
    color: '#FBBF24',
    fontSize: 9,
    fontWeight: '800',
  },
  metaSub: {
    color: '#64748B',
    fontSize: 12,
    fontWeight: '600',
    marginTop: 3,
  },
  mediaContainer: {
    width: '100%',
    height: CARD_MEDIA_HEIGHT,
    borderRadius: 14,
    backgroundColor: '#13161F',
    overflow: 'hidden',
    position: 'relative',
    borderWidth: 1,
    borderColor: 'rgba(255, 255, 255, 0.08)',
  },
  mediaImage: {
    width: '100%',
    height: '100%',
  },
  mediaPlaceholder: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    backgroundColor: '#1E222A',
  },
  playOverlay: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    justifyContent: 'center',
    alignItems: 'center',
  },
  playCircle: {
    width: 52,
    height: 52,
    borderRadius: 26,
    backgroundColor: '#FFFFFF',
    justifyContent: 'center',
    alignItems: 'center',
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0.4,
    shadowRadius: 8,
    elevation: 6,
  },
  cardStatusBadge: {
    position: 'absolute',
    top: 10,
    left: 10,
    backgroundColor: 'rgba(8, 9, 12, 0.85)',
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 6,
    borderWidth: 0.5,
    borderColor: 'rgba(255, 255, 255, 0.2)',
  },
  cardStatusText: {
    color: '#FBBF24',
    fontSize: 10,
    fontWeight: '800',
    letterSpacing: 0.5,
  },
  actionRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginTop: 14,
  },
  watchNowButton: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    backgroundColor: '#FFFFFF',
    paddingHorizontal: 18,
    paddingVertical: 10,
    borderRadius: 24,
  },
  watchNowText: {
    color: '#08090C',
    fontSize: 13,
    fontWeight: '800',
  },
  actionsRight: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 18,
  },
  iconBtn: {
    alignItems: 'center',
    minWidth: 46,
  },
  btnLabel: {
    color: '#94A3B8',
    fontSize: 10,
    fontWeight: '600',
    marginTop: 4,
  },
  description: {
    color: '#94A3B8',
    fontSize: 13,
    lineHeight: 19,
    fontWeight: '500',
    marginTop: 12,
  },
  centerLoading: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    paddingBottom: 60,
  },
  loadingText: {
    color: '#94A3B8',
    fontSize: 13,
    fontWeight: '600',
    marginTop: 12,
  },
  emptyContainer: {
    paddingHorizontal: 32,
    paddingVertical: 72,
    alignItems: 'center',
  },
  emptyTitle: {
    color: '#FFFFFF',
    fontSize: 17,
    fontWeight: '800',
    marginTop: 14,
    textAlign: 'center',
  },
  emptySub: {
    color: '#94A3B8',
    fontSize: 13,
    textAlign: 'center',
    marginTop: 6,
    lineHeight: 19,
  },
  emptyActionBtn: {
    marginTop: 18,
    backgroundColor: '#FFFFFF',
    paddingHorizontal: 18,
    paddingVertical: 10,
    borderRadius: 20,
  },
  emptyActionText: {
    color: '#08090C',
    fontSize: 13,
    fontWeight: '800',
  },
});
