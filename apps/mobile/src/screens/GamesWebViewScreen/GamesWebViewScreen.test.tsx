import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { WebView } from 'react-native-webview';
import { GamesService } from '../../services/gamesService';
import { GamesWebViewScreen } from './GamesWebViewScreen';

const mockNavigate = jest.fn();
let mockIsFocused = true;
let mockRechargeReference: string | undefined;
let mockInitialUrl: string | undefined;

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => ({ goBack: jest.fn(), navigate: mockNavigate }),
  useRoute: () => ({ key: 'arena-test', params: { rechargeReference: mockRechargeReference, launchUrl: mockInitialUrl } }),
  useIsFocused: () => mockIsFocused,
}));

jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({ top: 0, right: 0, bottom: 0, left: 0 }),
}));

jest.mock('react-native-webview', () => ({
  WebView: jest.requireActual('react').forwardRef(() => null),
}));

jest.mock('../../services/authService', () => ({
  AuthService: { init: jest.fn().mockResolvedValue(undefined), isLoggedIn: true },
}));

jest.mock('../SubscriptionScreen/SubscriptionScreen', () => ({ PFF_SUB_GRANT_KEY: 'test_coin_grant' }));

it('opens the signed tenant arena, refreshes its launch, and links to the native coin wallet', async () => {
  const firstUrl = 'https://playforfun.in/arena?tenant=maxxpixels&sig=first';
  const nextUrl = 'https://playforfun.in/arena?tenant=maxxpixels&sig=next';
  const rechargedUrl = 'https://playforfun.in/arena?tenant=maxxpixels&sig=recharged';
  const launchGame = jest.spyOn(GamesService, 'launchGame')
    .mockResolvedValueOnce({ launchUrl: firstUrl })
    .mockResolvedValueOnce({ launchUrl: nextUrl })
    .mockResolvedValueOnce({ launchUrl: rechargedUrl });
  jest.spyOn(GamesService, 'claimSubscriptionCoins').mockResolvedValue({});
  let screen!: ReactTestRenderer;

  try {
    await act(async () => { screen = create(<GamesWebViewScreen />); });
    const webView = () => screen.root.findByType(WebView).props;
    const requestNavigation = (url: string) => webView().onShouldStartLoadWithRequest({ url, isTopFrame: false });

    expect(webView().source.uri).toContain(firstUrl);
    expect(webView().javaScriptEnabled).toBe(true);
    expect(launchGame).toHaveBeenCalledWith(undefined);
    expect(requestNavigation('https://playforfun.in.example.test/play/pool')).toBe(false);
    expect(requestNavigation('https://playforfun.in/play/pool')).toBe(true);

    await act(async () => {
      webView().onNavigationStateChange({ url: firstUrl, canGoBack: false, loading: false });
      webView().onMessage({
        nativeEvent: {
          url: firstUrl,
          data: JSON.stringify({ type: 'PFF_BUY_COINS', tenant: 'maxxpixels', deficitCoins: 200 }),
        },
      });
    });
    expect(mockNavigate).toHaveBeenCalledWith('GamesWallet', { recommendedCoins: 200, arenaRouteKey: 'arena-test' });

    const refresh = screen.root.findAllByProps({ accessibilityLabel: 'Refresh games' }).find(node => node.props.onPress);
    expect(refresh).toBeDefined();
    await act(async () => { refresh?.props.onPress(); });
    expect(launchGame).toHaveBeenCalledTimes(2);
    expect(webView().source.uri).toContain(nextUrl);

    mockIsFocused = false;
    mockRechargeReference = 'pay_mock_wallet';
    await act(async () => { screen.update(<GamesWebViewScreen />); });
    expect(launchGame).toHaveBeenCalledTimes(2);
    mockIsFocused = true;
    await act(async () => { screen.update(<GamesWebViewScreen />); });
    expect(launchGame).toHaveBeenCalledTimes(3);
    expect(webView().source.uri).toContain(rechargedUrl);
  } finally {
    await act(async () => { screen?.unmount(); });
    jest.restoreAllMocks();
  }
});

it('gets a new signed launch for a game link using only its game slug', async () => {
  mockIsFocused = true;
  mockRechargeReference = undefined;
  mockInitialUrl = 'https://playforfun.in/play/pool?user=42&sig=old';
  const launchUrl = 'https://playforfun.in/play/pool?user=MPXGTEST&sig=fresh';
  const launchGame = jest.spyOn(GamesService, 'launchGame').mockResolvedValue({
    launchUrl, userId: '42', gamerUid: 'MPXGTEST',
  });
  jest.spyOn(GamesService, 'claimSubscriptionCoins').mockResolvedValue({});
  let screen!: ReactTestRenderer;
  try {
    await act(async () => { screen = create(<GamesWebViewScreen />); });
    expect(launchGame).toHaveBeenCalledWith('pool');
    expect(screen.root.findByType(WebView).props.source.uri).toContain(launchUrl);
  } finally {
    await act(async () => { screen?.unmount(); });
    mockInitialUrl = undefined;
    jest.restoreAllMocks();
  }
});
