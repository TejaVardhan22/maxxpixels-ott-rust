import React, { useCallback, useRef, useState } from 'react';
import { ActivityIndicator, Alert, RefreshControl, ScrollView, StyleSheet, Text, TextInput, TouchableOpacity, View } from 'react-native';
import { useFocusEffect, useNavigation } from '@react-navigation/native';
import { NativeStackNavigationProp } from '@react-navigation/native-stack';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Smartphone, Tv } from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { useAuth } from '../../context/AuthContext';
import { RootStackParamList } from '../../navigation/types';
import { AuthService } from '../../services/authService';
import { ActiveDevice, getPersistentDeviceId, listActiveDevices, revokeDevice, linkTv } from '../../services/deviceService';
import type { User } from '../../types';

export default function DevicesScreen() {
  const navigation = useNavigation<NativeStackNavigationProp<RootStackParamList>>();
  const { user, isLoggedIn, isLoadingSession } = useAuth();

  return (
    <SafeAreaView style={styles.screen}>
      <View style={styles.header}>
        <TouchableOpacity accessibilityRole="button" accessibilityLabel="Go back" onPress={navigation.goBack} style={styles.back}>
          <ArrowLeft color={AppTheme.textPrimary} size={22} />
        </TouchableOpacity>
        <Text accessibilityRole="header" style={styles.title}>Signed-in devices</Text>
      </View>
      {isLoggedIn && user ? <DeviceList key={user.id} userId={user.id} /> : isLoadingSession ? (
        <ActivityIndicator color={AppTheme.primaryLight} />
      ) : (
        <TouchableOpacity accessibilityRole="button" onPress={() => navigation.navigate('Login', { mode: 'signin' })}>
          <Text style={styles.message}>Sign in to manage your devices.</Text>
        </TouchableOpacity>
      )}
    </SafeAreaView>
  );
}

function DeviceList({ userId }: { userId: User['id'] }) {
  const [devices, setDevices] = useState<ActiveDevice[] | null>(null);
  const [currentId, setCurrentId] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [pending, setPending] = useState<string | null>(null);
  const [tvCode, setTvCode] = useState('');
  const [tvMessage, setTvMessage] = useState('');
  const [tvError, setTvError] = useState('');
  const [linking, setLinking] = useState(false);
  const linkingRef = useRef(false);
  const request = useRef(0);
  const signingOut = useRef(false);

  const load = useCallback(async () => {
    const version = ++request.current;
    setLoading(true);
    setError('');
    try {
      const [active, deviceId] = await Promise.all([listActiveDevices(), getPersistentDeviceId()]);
      if (version !== request.current) return;
      setDevices(active);
      setCurrentId(deviceId);
    } catch (err) {
      if (version === request.current) setError(err instanceof Error ? err.message : 'Could not load devices.');
    } finally {
      if (version === request.current) setLoading(false);
    }
  }, []);

  useFocusEffect(useCallback(() => {
    load();
    return () => { request.current++; };
  }, [load]));

  const pairTv = async () => {
    if (linkingRef.current || AuthService.user?.id !== userId) return;
    linkingRef.current = true;
    setLinking(true);
    setTvMessage('');
    setTvError('');
    try {
      await linkTv(tvCode);
      if (AuthService.user?.id !== userId) return;
      setTvCode('');
      setTvMessage('TV linked. Your TV will sign in automatically.');
      await load();
    } catch (err) {
      setTvError(err instanceof Error ? err.message : 'Could not link your TV.');
    } finally {
      linkingRef.current = false;
      setLinking(false);
    }
  };

  const signOut = async (deviceId: string) => {
    if (signingOut.current || linkingRef.current || AuthService.user?.id !== userId) return;
    signingOut.current = true;
    setPending(deviceId);
    setError('');
    try {
      await revokeDevice(deviceId);
      if (AuthService.user?.id !== userId) return;
      if (deviceId === currentId) {
        await AuthService.logout();
      } else {
        setDevices(active => active?.filter(device => device.deviceId !== deviceId) ?? []);
        await load();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not sign out the device. Try again.');
    } finally {
      signingOut.current = false;
      setPending(null);
    }
  };

  return (
    <ScrollView
      contentContainerStyle={styles.content}
      refreshControl={<RefreshControl refreshing={loading} enabled={pending === null} onRefresh={load} tintColor={AppTheme.primaryLight} />}
    >
      <View style={styles.tvCard}>
        <View style={{ flexDirection: 'row', gap: 10, alignItems: 'center' }}>
          <Tv color={AppTheme.primaryLight} size={23} />
          <Text style={styles.name}>Link a TV</Text>
        </View>
        <Text style={styles.details}>Open MaxxPixels on your TV and enter its six-character code. Only link a TV you trust.</Text>
        <TextInput accessibilityLabel="TV pairing code" placeholder="TV code" placeholderTextColor={AppTheme.textSecondary}
          value={tvCode} autoCapitalize="characters" autoCorrect={false} editable={!linking} maxLength={6}
          onChangeText={value => { setTvCode(value.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 6)); setTvError(''); setTvMessage(''); }}
          style={styles.tvInput} />
        <TouchableOpacity accessibilityRole="button" disabled={!/^[A-HJ-NP-Z2-9]{6}$/.test(tvCode) || linking || pending !== null}
          onPress={pairTv} style={[styles.tvButton, (!/^[A-HJ-NP-Z2-9]{6}$/.test(tvCode) || linking || pending !== null) && { opacity: 0.55 }]}>
          <Text style={styles.tvButtonText}>{linking ? 'Linking…' : 'Link TV'}</Text>
        </TouchableOpacity>
        {!!tvError && <Text accessibilityLiveRegion="polite" style={styles.error}>{tvError}</Text>}
        {!!tvMessage && <Text accessibilityLiveRegion="polite" style={styles.current}>{tvMessage}</Text>}
      </View>
      {error ? (
        <TouchableOpacity accessibilityRole="button" onPress={load} disabled={loading || pending !== null}>
          <Text accessibilityLiveRegion="polite" style={styles.error}>{error}</Text>
          <Text style={styles.action}>Refresh devices</Text>
        </TouchableOpacity>
      ) : devices?.length === 0 ? (
        <Text style={styles.details}>There are no signed-in devices to show.</Text>
      ) : null}
      {devices?.map(device => {
        const name = device.deviceName || device.deviceModel || device.platform || 'Unknown device';
        const isCurrent = device.deviceId === currentId;
        const lastActive = device.lastActiveAt ? new Date(device.lastActiveAt) : null;
        return (
          <View key={device.deviceId} style={styles.row}>
            <Smartphone color={AppTheme.textSecondary} size={21} />
            <View style={styles.info}>
              <Text style={styles.name}>{name}</Text>
              {isCurrent && <Text style={styles.current}>This device</Text>}
              {lastActive && Number.isFinite(lastActive.getTime()) && (
                <Text style={styles.details}>Last active {lastActive.toLocaleDateString()}</Text>
              )}
            </View>
            <TouchableOpacity
              accessibilityRole="button"
              accessibilityLabel={`Sign out ${name}`}
              disabled={loading || pending !== null || linking}
              style={styles.rowAction}
              onPress={() => Alert.alert('Sign out device?', `Sign out ${name} from this account?`, [
                { text: 'Cancel', style: 'cancel' },
                { text: 'Sign out', style: 'destructive', onPress: () => signOut(device.deviceId) },
              ])}
            >
              {pending === device.deviceId
                ? <ActivityIndicator color={AppTheme.primaryLight} />
                : <Text style={styles.action}>Sign out</Text>}
            </TouchableOpacity>
          </View>
        );
      })}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: AppTheme.background },
  header: { flexDirection: 'row', alignItems: 'center', paddingHorizontal: 12, paddingVertical: 8, borderBottomWidth: 1, borderBottomColor: AppTheme.border },
  back: { width: 44, height: 44, alignItems: 'center', justifyContent: 'center' },
  title: { color: AppTheme.textPrimary, fontSize: 20, fontWeight: '700', marginLeft: 6 },
  content: { padding: 16, gap: 10 },
  tvCard: { padding: 16, gap: 12, borderRadius: 14, backgroundColor: AppTheme.surface, borderWidth: 1, borderColor: AppTheme.border },
  tvInput: { color: AppTheme.textPrimary, borderWidth: 1, borderColor: AppTheme.border, borderRadius: 8, padding: 14, fontSize: 20, fontWeight: '700', letterSpacing: 4 },
  tvButton: { backgroundColor: AppTheme.primary, padding: 12, borderRadius: 8, alignItems: 'center' },
  tvButtonText: { color: '#FFFFFF', fontWeight: '700' },
  row: { flexDirection: 'row', alignItems: 'center', padding: 14, gap: 12, borderRadius: 12, backgroundColor: AppTheme.surface, borderWidth: 1, borderColor: AppTheme.border },
  info: { flex: 1 },
  name: { color: AppTheme.textPrimary, fontSize: 15, fontWeight: '700' },
  current: { color: AppTheme.success, fontSize: 12, marginTop: 3 },
  details: { color: AppTheme.textSecondary, fontSize: 13, marginTop: 3 },
  rowAction: { minHeight: 44, minWidth: 62, justifyContent: 'center', alignItems: 'center' },
  action: { color: AppTheme.primaryLight, fontWeight: '700' },
  error: { color: AppTheme.textPrimary, marginBottom: 6 },
  message: { color: AppTheme.textSecondary, padding: 20 },
});
