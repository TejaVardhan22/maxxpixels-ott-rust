import React from 'react';
import { StyleSheet, View } from 'react-native';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Bookmark, Home, Search, Flame, User as UserIcon } from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { HomeScreen } from '../HomeScreen/HomeScreen';
import { ExploreScreen } from '../ExploreScreen/ExploreScreen';
import { NewHotScreen } from '../NewHotScreen/NewHotScreen';
import { ProfileScreen } from '../ProfileScreen/ProfileScreen';
import WishlistScreen from '../WishlistScreen/WishlistScreen';

const Tab = createBottomTabNavigator();

function renderTabIcon(Icon: typeof Home) {
  return ({ color, focused }: { color: string; focused: boolean }) => (
    <View style={[styles.icon, focused && styles.activeIcon]}>
      <Icon size={23} color={color} strokeWidth={focused ? 2.5 : 1.8} />
    </View>
  );
}

const homeIcon = renderTabIcon(Home);
const searchIcon = renderTabIcon(Search);
const hotIcon = renderTabIcon(Flame);
const wishlistIcon = renderTabIcon(Bookmark);
const profileIcon = renderTabIcon(UserIcon);

interface MainScreenProps {
  route?: {
    params?: {
      initialTypeId?: number;
      initialLang?: string;
      lang?: string;
    };
  };
}

export const MainScreen: React.FC<MainScreenProps> = ({ route }) => {
  const insets = useSafeAreaInsets();
  const initialTypeId = route?.params?.initialTypeId ?? 0;
  const initialLang = route?.params?.initialLang || route?.params?.lang;
  const bottomInset = Math.max(insets.bottom, 6);

  return (
    <View style={styles.container}>
      <Tab.Navigator
        screenOptions={{
          headerShown: false,
          tabBarShowLabel: false,
          tabBarHideOnKeyboard: true,
          tabBarStyle: [
            styles.tabBar,
            {
              height: 52 + bottomInset,
              paddingBottom: bottomInset,
            },
          ],
          tabBarActiveTintColor: '#FFFFFF',
          tabBarInactiveTintColor: '#A1A7B1',
        }}
      >
        <Tab.Screen
          name="HomeTab"
          options={{
            tabBarAccessibilityLabel: 'Home',
            tabBarIcon: homeIcon,
          }}
        >
          {() => <HomeScreen initialTypeId={initialTypeId} initialLang={initialLang} />}
        </Tab.Screen>

        <Tab.Screen
          name="SearchTab"
          component={ExploreScreen}
          options={{
            tabBarAccessibilityLabel: 'Search',
            tabBarIcon: searchIcon,
          }}
        />

        <Tab.Screen
          name="NewHotTab"
          component={NewHotScreen}
          options={{
            tabBarAccessibilityLabel: 'New & Hot',
            tabBarIcon: hotIcon,
          }}
        />

        <Tab.Screen
          name="WishlistTab"
          component={WishlistScreen}
          options={{ tabBarAccessibilityLabel: 'Wishlist', tabBarIcon: wishlistIcon }}
        />

        <Tab.Screen
          name="ProfileTab"
          component={ProfileScreen}
          options={{
            tabBarAccessibilityLabel: 'My Space',
            tabBarIcon: profileIcon,
          }}
        />
      </Tab.Navigator>
    </View>
  );
};

export default MainScreen;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: AppTheme.background,
  },
  tabBar: {
    backgroundColor: AppTheme.background,
    borderTopWidth: 1,
    borderTopColor: 'rgba(255, 255, 255, 0.08)',
    paddingTop: 4,
  },
  icon: {
    width: 44,
    height: 38,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 12,
  },
  activeIcon: {
    backgroundColor: 'rgba(229, 9, 20, 0.24)',
    borderBottomWidth: 2,
    borderBottomColor: AppTheme.primary,
  },
});
