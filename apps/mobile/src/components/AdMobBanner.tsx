import React, { useEffect, useRef, useState } from 'react';
import { View, StyleSheet, StyleProp, ViewStyle } from 'react-native';
import { BannerAd, BannerAdSize, TestIds } from 'react-native-google-mobile-ads';
import { AdMobService } from '../services/adMobService';
import { SettingsService } from '../services/settingsService';

interface AdMobBannerProps {
  size?: BannerAdSize;
  style?: StyleProp<ViewStyle>;
}

function ActiveBanner({ unitId, size, style }: AdMobBannerProps & { unitId: string; size: BannerAdSize }) {
  const [loaded, setLoaded] = useState(false);
  const [retryKey, setRetryKey] = useState(0);
  const retries = useRef(0);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  return (
    <View
      style={[loaded ? styles.container : styles.collapsed, loaded ? style : undefined]}
      pointerEvents={loaded ? 'auto' : 'none'}
    >
      <BannerAd
        key={retryKey}
        unitId={unitId}
        size={size}
        onAdLoaded={() => {
          clearTimeout(timer.current);
          retries.current = 0;
          setLoaded(true);
        }}
        onAdImpression={() => {
          if (unitId !== TestIds.BANNER && unitId !== TestIds.ADAPTIVE_BANNER) {
            void AdMobService.reportAdEvent({
              providerCode: 'admob', eventType: 'IMPRESSION', metadata: { format: 'banner' },
            });
          }
        }}
        onAdFailedToLoad={error => {
          console.warn('[AdMobBanner] Request failed:', error);
          setLoaded(false);
          clearTimeout(timer.current);
          const delay = Math.min(60_000, 15_000 * Math.pow(2, Math.min(retries.current++, 2)));
          timer.current = setTimeout(() => setRetryKey(key => key + 1), delay);
        }}
      />
    </View>
  );
}

export const AdMobBanner: React.FC<AdMobBannerProps> = ({
  size = BannerAdSize.ANCHORED_ADAPTIVE_BANNER, style,
}) => {
  const [unitId, setUnitId] = useState('');

  useEffect(() => {
    const update = () => {
      const adaptive = size === BannerAdSize.ANCHORED_ADAPTIVE_BANNER || size === BannerAdSize.INLINE_ADAPTIVE_BANNER;
      setUnitId(AdMobService.isInitialized() && AdMobService.isBannerEnabled() ? AdMobService.getBannerAdUnitId(adaptive) : '');
    };
    const unsubscribeReady = AdMobService.onReady(update);
    const unsubscribeSettings = SettingsService.onRemoteSettingsChanged(update);
    void AdMobService.init();
    return () => {
      unsubscribeReady();
      unsubscribeSettings();
    };
  }, [size]);

  return unitId ? <ActiveBanner key={`${unitId}:${size}`} unitId={unitId} size={size} style={style} /> : null;
};

const styles = StyleSheet.create({
  container: {
    alignItems: 'center',
    justifyContent: 'center',
    alignSelf: 'stretch',
    width: '100%',
    marginVertical: 6,
  },
  collapsed: {
    alignItems: 'center',
    justifyContent: 'center',
    width: '100%',
    height: 1,
    overflow: 'hidden',
  },
});

export default AdMobBanner;
