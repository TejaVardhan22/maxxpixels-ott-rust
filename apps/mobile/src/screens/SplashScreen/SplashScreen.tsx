import { AppTheme } from '../../core/theme';
import { AppConfig } from '../../core/config';
import React, { useCallback, useEffect, useRef, useState } from 'react';
import { StyleSheet, TouchableOpacity } from 'react-native';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { useNavigation } from '@react-navigation/native';
import Video, { ResizeMode } from 'react-native-video';
import { useAuth } from '../../context/AuthContext';
import { ApiClient } from '../../services/apiClient';

const INTRO_VIDEO_CACHE_KEY = '@maxx_intro_video_url';
const BUNDLED_SPLASH_VIDEO = require('../../assets/videos/splash.mp4');

export const SplashScreen: React.FC = () => {
  const navigation = useNavigation<any>();
  const { user, isLoggedIn, isLoadingSession } = useAuth();
  const hasNavigated = useRef(false);
  const [remoteVideoUrl, setRemoteVideoUrl] = useState<string | null>(null);
  const [videoReady, setVideoReady] = useState(false);
  const [useFallbackVideo, setUseFallbackVideo] = useState(false);

  // Play the cached or bundled intro while refreshing it for the next launch.
  useEffect(() => {
    let mounted = true;
    const loadIntroVideo = async () => {
      try {
        const cached = await AsyncStorage.getItem(INTRO_VIDEO_CACHE_KEY);
        if (mounted && cached) setRemoteVideoUrl(cached);
      } catch {
        // Use the bundled video if local storage is unavailable.
      } finally {
        if (mounted) setVideoReady(true);
      }

      try {
        const res = await ApiClient.getApi('home/intro-video', {
          anonymous: true,
          reportNetworkErrors: false,
        });
        const rawUrl =
          res?.videoUrl ||
          res?.video_url ||
          res?.hlsUrl ||
          res?.hls_url ||
          res?.data?.videoUrl ||
          res?.data?.video_url ||
          '';
        const normalized = rawUrl ? AppConfig.normalizeMediaUrl(rawUrl) : undefined;
        if (normalized) {
          await AsyncStorage.setItem(INTRO_VIDEO_CACHE_KEY, normalized).catch(() => {});
        } else {
          await AsyncStorage.removeItem(INTRO_VIDEO_CACHE_KEY).catch(() => {});
        }
      } catch {
        // Keep the cached intro if the refresh fails.
      }
    };
    void loadIntroVideo();
    return () => {
      mounted = false;
    };
  }, []);

  const navigateNext = useCallback(() => {
    if (hasNavigated.current || isLoadingSession) return;
    hasNavigated.current = true;

    navigation.reset({
      index: 0,
      routes: [{ name: isLoggedIn && user ? 'PortalSelection' : 'Login' }],
    });
  }, [navigation, isLoggedIn, user, isLoadingSession]);

  // Allow navigation if the video stalls after the local session has loaded.
  useEffect(() => {
    if (isLoadingSession) return;
    const timer = setTimeout(navigateNext, 5000);
    return () => clearTimeout(timer);
  }, [isLoadingSession, navigateNext]);

  const videoSource =
    !useFallbackVideo && remoteVideoUrl ? { uri: remoteVideoUrl } : BUNDLED_SPLASH_VIDEO;

  return (
    <TouchableOpacity
      activeOpacity={1}
      onPress={navigateNext}
      style={styles.container}
    >
      {videoReady && (
        <Video
          source={videoSource}
          style={styles.video}
          resizeMode={ResizeMode.COVER}
          muted={false}
          volume={1.0}
          paused={false}
          repeat={false}
          controls={false}
          playInBackground={false}
          playWhenInactive={false}
          ignoreSilentSwitch="obey"
          onEnd={navigateNext}
          onError={(error) => {
            console.warn('Splash Video Error:', error);
            if (!useFallbackVideo && remoteVideoUrl) {
              setUseFallbackVideo(true);
            } else {
              navigateNext();
            }
          }}
        />
      )}
    </TouchableOpacity>
  );
};

export default SplashScreen;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: AppTheme.background,
  },
  video: {
    position: 'absolute',
    top: 0,
    left: 0,
    bottom: 0,
    right: 0,
    width: '100%',
    height: '100%',
  },
  overlay: {
    ...StyleSheet.absoluteFill,
    backgroundColor: 'rgba(5, 10, 21, 0.45)',
    justifyContent: 'center',
    alignItems: 'center',
  },
  logo: {
    width: 140,
    height: 140,
    marginBottom: 12,
  },
  appName: {
    color: '#FFFFFF',
    fontSize: 28,
    fontWeight: '900',
    letterSpacing: 4,
  },
  appTagline: {
    color: '#94A3B8',
    fontSize: 11,
    fontWeight: '700',
    letterSpacing: 2,
    marginTop: 6,
  },
});

