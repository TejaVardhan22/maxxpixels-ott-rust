import React, { useCallback, useEffect, useRef, useState } from 'react';
import {
  ActivityIndicator,
  BackHandler,
  Linking,
  StatusBar,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useNavigation, useRoute } from '@react-navigation/native';
import { WebView } from 'react-native-webview';
import type { ShouldStartLoadRequest, WebViewMessageEvent, WebViewNavigation } from 'react-native-webview';
import { ArrowLeft, Coins, LayoutGrid, Play, RefreshCw, X } from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { AppConfig } from '../../core/config';
import { AuthService } from '../../services/authService';
import {
  GamesService,
  isPlayForFunURL,
  parsePlayForFunLaunch,
  PLAYFORFUN_CATALOG_URL,
  playForFunCatalogNavigation,
} from '../../services/gamesService';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { PFF_SUB_GRANT_KEY } from '../SubscriptionScreen/SubscriptionScreen';

type GamesView =
  | { mode: 'catalog'; revision: number }
  | { mode: 'launch'; game?: string; initialUrl?: string; returnToCatalog: boolean };

export const GamesWebViewScreen: React.FC = () => {
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<any>();
  const route = useRoute<any>();
  const webViewRef = useRef<WebView>(null);

  const initialUrl: string | undefined = route.params?.launchUrl;
  const gameParam: string | undefined = typeof route.params?.game === 'string' ? route.params.game : undefined;
  const title: string = route.params?.title || 'MAXX GAMES';

  const [view, setView] = useState<GamesView>(() => initialUrl || gameParam
    ? { mode: 'launch', game: gameParam, initialUrl, returnToCatalog: false }
    : { mode: 'catalog', revision: 0 });
  const [launchUrl, setLaunchUrl] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [canGoBack, setCanGoBack] = useState(false);
  const showingCatalog = view.mode === 'catalog';
  const webUrl = showingCatalog ? PLAYFORFUN_CATALOG_URL : launchUrl;

  const openView = useCallback((nextView: GamesView) => {
    setLaunchUrl(null);
    setError(null);
    setLoading(true);
    setCanGoBack(false);
    setView(nextView);
  }, []);

  const openCatalog = useCallback(() => openView({ mode: 'catalog', revision: 0 }), [openView]);
  const openGame = useCallback((game?: string) => openView({ mode: 'launch', game, returnToCatalog: true }), [openView]);

  const withPublicKey = useCallback((url: string): string => {
    const pk = (AppConfig.playForFunPublicKey || '').trim();
    if (!pk) return url;
    try {
      const parsed = new URL(url);
      // Append client-safe public API key (pk_...) per docs; does not affect server HMAC (PFF_SECRET).
      if (!parsed.searchParams.get('pk')) {
        parsed.searchParams.set('pk', pk);
      }
      return parsed.toString();
    } catch {
      const sep = url.includes('?') ? '&' : '?';
      return `${url}${sep}pk=${encodeURIComponent(pk)}`;
    }
  }, []);

  useEffect(() => {
    if (view.mode === 'catalog') return;
    let active = true;
    const launch = async () => {
      try {
        let url = view.initialUrl;
        if (!url) {
          await AuthService.init();
          if (!active) return;
          if (!AuthService.isLoggedIn) throw new Error('Please sign in to play games.');
          url = (await GamesService.launchGame(view.game)).launchUrl;
        }
        if (!parsePlayForFunLaunch(url)) throw new Error('Received an invalid game launch URL.');
        if (active) setLaunchUrl(withPublicKey(url));
      } catch (e: any) {
        if (active) {
          setError(String(e?.response?.data?.message || e?.data?.message || e?.message || 'Unable to launch games right now.'));
          setLoading(false);
        }
      }
    };
    launch();
    return () => { active = false; };
  }, [view, withPublicKey]);

  const retry = () => {
    if (view.mode === 'catalog') {
      openView({ mode: 'catalog', revision: view.revision + 1 });
    } else {
      const suppliedGame = view.initialUrl ? parsePlayForFunLaunch(view.initialUrl)?.game : undefined;
      openView({ mode: 'launch', game: view.game || suppliedGame, returnToCatalog: view.returnToCatalog });
    }
  };

  // ---- Games payments stay SEPARATE from the OTT subscription flow -------
  // When the arena opens, the Rust games service is asked for any pending
  // subscription coin benefit — it Razorpay-verifies the payment itself:
  //   • Purchase grant: +1000 coins once, from the memo the subscription
  //     screen wrote after a verified paid purchase.
  //   • Monthly claim: +100 coins once per calendar month while the plan is
  //     valid (idempotent server-side; safe to fire on every arena open).
  const triggerSubscriptionCoins = useCallback(async () => {
    try {
      let pending: string | null = null;
      try {
        pending = await AsyncStorage.getItem(PFF_SUB_GRANT_KEY);
      } catch {}
      if (pending) {
        try {
          const memo = JSON.parse(pending);
          const res = await GamesService.claimSubscriptionCoins({
            paymentId: memo?.paymentId,
            subscriptionId: memo?.subscriptionId,
            validUntil: memo?.validUntil,
          });
          if (res?.credited || res?.alreadyProcessed) {
            await AsyncStorage.removeItem(PFF_SUB_GRANT_KEY).catch(() => undefined);
          }
        } catch (e: any) {
          // Rejected (e.g. payment not captured) — drop the memo so we stop retrying.
          if (e?.response?.status === 400) {
            await AsyncStorage.removeItem(PFF_SUB_GRANT_KEY).catch(() => undefined);
          }
        }
      }
      // Monthly top-up — silent fire-and-forget.
      GamesService.claimSubscriptionCoins({}).catch(() => undefined);
    } catch {
      // Coin benefit must never block the arena.
    }
  }, []);

  useEffect(() => {
    let active = true;
    AuthService.init().then(() => {
      if (active && AuthService.isLoggedIn) triggerSubscriptionCoins();
    }).catch(() => undefined);
    return () => { active = false; };
  }, [triggerSubscriptionCoins]);

  // Safety: never leave the user on an endless "Loading games…" overlay if the
  // arena page never reports load completion (subresource hangs, slow networks).
  useEffect(() => {
    if (!loading || !webUrl) return;
    const t = setTimeout(() => setLoading(false), 25000);
    return () => clearTimeout(t);
  }, [loading, webUrl]);

  const back = useCallback(() => {
    if (view.mode === 'launch' && view.returnToCatalog) {
      openCatalog();
    } else {
      navigation.goBack();
    }
  }, [navigation, openCatalog, view]);

  useEffect(() => {
    const sub = BackHandler.addEventListener('hardwareBackPress', () => {
      if (canGoBack && webViewRef.current) {
        webViewRef.current.goBack();
        return true;
      }
      back();
      return true;
    });
    return () => sub.remove();
  }, [back, canGoBack]);

  // PlayforFun arena bridge: "+ Buy coins" (header) or insufficient-stake taps
  // emit PFF_BUY_COINS via window.ReactNativeWebView.postMessage. Show the
  // native coin purchase screen; pack selection there opens Razorpay, captures
  // and verifies the payment.
  //
  // Payload (contract, `type` or `event`):
  // {
  //   "type": "PFF_BUY_COINS",
  //   "tenant": "maxxpixels",
  //   "userId": "<gamer id>",
  //   "currentBalance": 150,
  //   "requiredCoins": 500,   // null when tapped from header
  //   "deficitCoins": 350,    // null when tapped from header
  //   "context": "insufficient_stake",
  //   "timestamp": 1731678540000
  // }
  const handlePffMessage = useCallback(
    ({ nativeEvent }: WebViewMessageEvent) => {
      const { url, data: message } = nativeEvent;
      if (!url || !isPlayForFunURL(url) || typeof message !== 'string' || message.length > 4096) return;
      try {
        const data = JSON.parse(message);
        if (data?.type !== 'PFF_BUY_COINS' && data?.event !== 'PFF_BUY_COINS') return;
        if (data.tenant != null && data.tenant !== 'maxxpixels') return;

        const requestedCoins = data.deficitCoins ?? data.requiredCoins;
        if (requestedCoins != null && (!Number.isSafeInteger(requestedCoins) || requestedCoins < 0)) return;
        navigation.navigate('GamesWallet', { recommendedCoins: requestedCoins || 500 });
      } catch {
        // Ignore other non-JSON messages
      }
    },
    [navigation],
  );

  if (error) {
    const errLower = error.toLowerCase();
    const needsSignIn =
      errLower.includes('sign in') ||
      errLower.includes('session expired') ||
      errLower.includes('expired token') ||
      errLower.includes('invalid token') ||
      errLower.includes('invalid or expired') ||
      errLower.includes('unauthorized');
    return (
      <View style={[styles.container, { paddingTop: insets.top }]}>
        <StatusBar barStyle="light-content" />
        <View style={styles.header}>
          <TouchableOpacity style={styles.iconBtn} onPress={back}>
            <ArrowLeft size={22} color="#FFFFFF" />
          </TouchableOpacity>
          <Text style={styles.headerTitle}>{title}</Text>
          <View style={styles.iconBtn} />
        </View>
        <View style={styles.centerState}>
          <Text style={styles.errorTitle}>Couldn’t open games</Text>
          <Text style={styles.errorText}>{error}</Text>
          <View style={styles.actionsRow}>
            <TouchableOpacity style={styles.retryBtn} onPress={retry}>
              <RefreshCw size={16} color="#050A15" />
              <Text style={styles.retryText}>Try Again</Text>
            </TouchableOpacity>
            {needsSignIn && (
              <TouchableOpacity
                style={[styles.retryBtn, styles.secondaryBtn]}
                onPress={() => navigation.navigate('Login')}
              >
                <Text style={[styles.retryText, styles.secondaryBtnText]}>Sign In</Text>
              </TouchableOpacity>
            )}
          </View>
        </View>
      </View>
    );
  }

  if (!webUrl) {
    return (
      <View style={[styles.container, { paddingTop: insets.top }]}>
        <StatusBar barStyle="light-content" />
        <View style={styles.header}>
          <TouchableOpacity style={styles.iconBtn} onPress={back}>
            <ArrowLeft size={22} color="#FFFFFF" />
          </TouchableOpacity>
          <Text style={styles.headerTitle}>{title}</Text>
          <View style={styles.iconBtn} />
        </View>
        <View style={styles.centerState}>
          <ActivityIndicator size="large" color="#A855F7" />
          <Text style={styles.loadingText}>Launching PlayforFun arena…</Text>
        </View>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <StatusBar barStyle="light-content" />
      <View style={[styles.header, { paddingTop: insets.top + 6 }]}>
        <TouchableOpacity style={styles.iconBtn} onPress={back}>
          <ArrowLeft size={22} color="#FFFFFF" />
        </TouchableOpacity>
        <Text style={styles.headerTitle} numberOfLines={1}>{title}</Text>
        <View style={styles.headerRight}>
          {showingCatalog ? (
            <>
              <TouchableOpacity accessibilityLabel="Refresh games" style={styles.iconBtn} disabled={loading} onPress={retry}>
                <RefreshCw size={19} color="#FFFFFF" />
              </TouchableOpacity>
              <TouchableOpacity accessibilityLabel="Open arena" style={styles.iconBtn} onPress={() => openGame()}>
                <Play size={19} color="#FFFFFF" />
              </TouchableOpacity>
            </>
          ) : (
            <TouchableOpacity accessibilityLabel="All games" style={styles.iconBtn} onPress={openCatalog}>
              <LayoutGrid size={19} color="#FFFFFF" />
            </TouchableOpacity>
          )}
          <TouchableOpacity
            style={styles.iconBtn}
            onPress={() => navigation.navigate('GamesWallet')}
          >
            <Coins size={19} color="#FBBF24" />
          </TouchableOpacity>
          <TouchableOpacity style={[styles.iconBtn, styles.headerRightGap]} onPress={() => navigation.goBack()}>
            <X size={20} color="#FFFFFF" />
          </TouchableOpacity>
        </View>
      </View>

      <View style={styles.webWrap}>
        {loading && (
          <View style={styles.loadingOverlay}>
            <ActivityIndicator size="large" color="#A855F7" />
            <Text style={styles.loadingText}>Loading games…</Text>
          </View>
        )}
        <WebView
          key={view.mode === 'catalog' ? `catalog-${view.revision}` : 'signed-game'}
          ref={webViewRef}
          source={showingCatalog ? { uri: webUrl, headers: { 'Cache-Control': 'no-cache' } } : { uri: webUrl }}
          cacheMode={showingCatalog ? 'LOAD_NO_CACHE' : 'LOAD_DEFAULT'}
          style={styles.webview}
          // The vendor renders its catalog in HTML. Native routing owns every game launch from that page.
          javaScriptEnabled={!showingCatalog}
          domStorageEnabled={!showingCatalog}
          thirdPartyCookiesEnabled
          mixedContentMode="never"
          allowsInlineMediaPlayback
          mediaPlaybackRequiresUserAction={false}
          allowsFullscreenVideo
          setSupportMultipleWindows={false}
          // Route every navigation through the callback so WebView does not open rejected URLs itself.
          originWhitelist={['*']}
          onMessage={showingCatalog ? undefined : handlePffMessage}
          onLoadStart={() => setLoading(true)}
          onLoadEnd={() => setLoading(false)}
          onNavigationStateChange={(nav: WebViewNavigation) => {
            setCanGoBack(nav.canGoBack);
            setLoading(nav.loading);
          }}
          onRenderProcessGone={() => {
            setLoading(false);
            setError('The game engine stopped unexpectedly. Please try again.');
          }}
          onError={() => {
            setLoading(false);
            setError('Couldn’t connect to PlayforFun. Please try again.');
          }}
          onHttpError={(e: { nativeEvent: { statusCode: number } }) => {
            if (e.nativeEvent.statusCode >= 400) {
              setLoading(false);
            }
          }}
          onShouldStartLoadWithRequest={(req: ShouldStartLoadRequest) => {
            if (showingCatalog) {
              const target = playForFunCatalogNavigation(req.url);
              if (target?.type === 'game' && req.isTopFrame !== false) openGame(target.game);
              return target?.type === 'catalog';
            }
            if (isPlayForFunURL(req.url)) return true;
            if (req.isTopFrame && /^https:\/\/[^/\\\s?#]+/i.test(req.url) && !/[\\\s]/.test(req.url)) {
              Linking.openURL(req.url).catch(() => undefined);
            }
            return false;
          }}
        />
      </View>
      <View style={{ height: insets.bottom, backgroundColor: '#000000' }} />
    </View>
  );
};

export default GamesWebViewScreen;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#050A15',
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 12,
    paddingBottom: 10,
    backgroundColor: '#050A15',
    borderBottomWidth: 1,
    borderBottomColor: 'rgba(255,255,255,0.08)',
  },
  iconBtn: {
    width: 40,
    height: 40,
    borderRadius: 20,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: AppTheme.surface,
  },
  headerTitle: {
    flex: 1,
    textAlign: 'center',
    color: '#FFFFFF',
    fontSize: 15,
    fontWeight: '800',
    letterSpacing: 0.5,
    marginHorizontal: 8,
  },
  headerRight: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  headerRightGap: {
    marginLeft: 8,
  },
  webWrap: {
    flex: 1,
    backgroundColor: '#000000',
  },
  webview: {
    flex: 1,
    backgroundColor: '#000000',
  },
  loadingOverlay: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: '#050A15',
    zIndex: 2,
  },
  centerState: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 28,
  },
  loadingText: {
    marginTop: 12,
    color: '#94A3B8',
    fontSize: 14,
    fontWeight: '600',
  },
  errorTitle: {
    color: '#FFFFFF',
    fontSize: 18,
    fontWeight: '800',
    marginBottom: 8,
    textAlign: 'center',
  },
  errorText: {
    color: '#94A3B8',
    fontSize: 14,
    textAlign: 'center',
    lineHeight: 20,
    marginBottom: 20,
  },
  actionsRow: {
    flexDirection: 'row',
    gap: 10,
  },
  retryBtn: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    backgroundColor: '#A855F7',
    paddingHorizontal: 18,
    paddingVertical: 12,
    borderRadius: 12,
  },
  retryText: {
    color: '#050A15',
    fontSize: 14,
    fontWeight: '800',
  },
  secondaryBtn: {
    backgroundColor: AppTheme.surface,
    borderWidth: 1,
    borderColor: 'rgba(255,255,255,0.12)',
  },
  secondaryBtnText: {
    color: '#FFFFFF',
  },
});
