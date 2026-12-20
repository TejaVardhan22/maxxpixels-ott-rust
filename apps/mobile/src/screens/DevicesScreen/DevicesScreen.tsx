import React, { useCallback, useRef, useState } from 'react';
import { ActivityIndicator, Alert, RefreshControl, ScrollView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';
import { useFocusEffect, useNavigation } from '@react-navigation/native';
import { NativeStackNavigationProp } from '@react-navigation/native-stack';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Smartphone } from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { useAuth } from '../../context/AuthContext';
import { RootStackParamList } from '../../navigation/types';
import { AuthService } from '../../services/authService';
import { ActiveDevice, getPersistentDeviceId, listActiveDevices, revokeDevice } from '../../services/deviceService';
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

  const signOut = async (deviceId: string) => {
    if (signingOut.current || AuthService.user?.id !== userId) return;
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
              disabled={loading || pending !== null}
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
