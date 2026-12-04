import React, { useRef } from 'react';
import { Modal, Pressable, SafeAreaView, StyleSheet, Text } from 'react-native';
import { WebView } from 'react-native-webview';
import { AppConfig } from '../../core/config';

const origin = AppConfig.websiteUrl;
const challengeUrl = `${origin}/auth/otp-challenge`;
const canonicalUrl = 'https://www.maxxpixels.com/auth/otp-challenge';

export function OtpCaptchaModal({ onClose, onVerify }: { onClose: () => void; onVerify: (token: string) => void }) {
  const submitted = useRef(false);
  return (
    <Modal visible onRequestClose={onClose} animationType="slide">
      <SafeAreaView style={styles.container}>
        <Pressable onPress={onClose} accessibilityRole="button" style={styles.cancel}>
          <Text style={styles.label}>Cancel verification</Text>
        </Pressable>
        <WebView
          source={{ uri: challengeUrl }}
          originWhitelist={['*']}
          mixedContentMode="never"
          onShouldStartLoadWithRequest={({ url, isTopFrame }) =>
            url === challengeUrl || url === canonicalUrl || (!isTopFrame && /^https:\/\/www\.(google|recaptcha)\.com\/recaptcha\//.test(url))
          }
          onMessage={({ nativeEvent }) => {
            const { url, data } = nativeEvent;
            if (submitted.current || !data || data.length > 8192) return;
            if (url === origin || url === challengeUrl || url === 'https://www.maxxpixels.com' || url === canonicalUrl) {
              submitted.current = true;
              onVerify(data);
            }
          }}
        />
      </SafeAreaView>
    </Modal>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#0A0A0A' },
  cancel: { padding: 16, alignSelf: 'flex-end' },
  label: { color: '#FFFFFF', fontWeight: '600' },
});
