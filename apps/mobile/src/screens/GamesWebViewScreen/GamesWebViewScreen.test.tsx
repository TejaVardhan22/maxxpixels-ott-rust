import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { WebView } from 'react-native-webview';
import { GamesService, PLAYFORFUN_CATALOG_URL } from '../../services/gamesService';
import { GamesWebViewScreen } from './GamesWebViewScreen';

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => ({ goBack: jest.fn(), navigate: jest.fn() }),
  useRoute: () => ({ params: {} }),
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

it('loads the vendor catalog and opens each selected title through a signed Games API launch', async () => {
  const launchGame = jest.spyOn(GamesService, 'launchGame').mockImplementation(async game => ({
    launchUrl: `https://playforfun.in/play/${game}?tenant=maxxpixels&sig=fixture`,
  }));
  jest.spyOn(GamesService, 'claimSubscriptionCoins').mockResolvedValue({});
  let screen!: ReactTestRenderer;

  try {
    await act(async () => { screen = create(<GamesWebViewScreen />); });
    const webView = () => screen.root.findByType(WebView).props;
    const requestNavigation = (url: string) => webView().onShouldStartLoadWithRequest({ url, isTopFrame: true });

    expect(webView().source.uri).toBe(PLAYFORFUN_CATALOG_URL);
    expect(webView().javaScriptEnabled).toBe(false);
    expect(launchGame).not.toHaveBeenCalled();
    expect(requestNavigation('https://playforfun.in.example.test/play/pool')).toBe(false);
    expect(requestNavigation('https://playforfun.in/console')).toBe(false);

    for (const game of ['pool', 'rummy', 'future-title']) {
      await act(async () => {
        expect(requestNavigation(`https://playforfun.in/play/${game}`)).toBe(false);
      });
      expect(launchGame).toHaveBeenLastCalledWith(game);
      expect(webView().source.uri).toContain(`/play/${game}?tenant=maxxpixels&sig=fixture`);
      expect(webView().javaScriptEnabled).toBe(true);

      await act(async () => {
        const allGames = screen.root.findAllByProps({ accessibilityLabel: 'All games' }).find(node => node.props.onPress);
        allGames?.props.onPress();
      });
      expect(webView().source.uri).toBe(PLAYFORFUN_CATALOG_URL);
    }
    expect(launchGame).toHaveBeenCalledTimes(3);
  } finally {
    await act(async () => { screen?.unmount(); });
    jest.restoreAllMocks();
  }
});
