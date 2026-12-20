import React from 'react';
import { StyleSheet, View } from 'react-native';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Home, Search, Flame, User as UserIcon } from 'lucide-react-native';
import { AppTheme } from '../../core/theme';
import { HomeScreen } from '../HomeScreen/HomeScreen';
import { ExploreScreen } from '../ExploreScreen/ExploreScreen';
import { NewHotScreen } from '../NewHotScreen/NewHotScreen';
import { ProfileScreen } from '../ProfileScreen/ProfileScreen';

const Tab = createBottomTabNavigator();

function renderTabIcon(Icon: typeof Home) {
  return ({ color }: { color: string }) => (
    <Icon size={23} color={color} strokeWidth={2} />
  );
}

const homeIcon = renderTabIcon(Home);
const searchIcon = renderTabIcon(Search);
const hotIcon = renderTabIcon(Flame);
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

  return (
    <View style={styles.container}>
      <Tab.Navigator
        screenOptions={{
          headerShown: false,
          tabBarLabelPosition: 'below-icon',
          tabBarLabelStyle: styles.tabLabel,
          tabBarHideOnKeyboard: true,
          tabBarStyle: [styles.tabBar, { height: 56 + insets.bottom }],
          tabBarActiveTintColor: AppTheme.primary,
          tabBarInactiveTintColor: AppTheme.textSecondary,
        }}
      >
        <Tab.Screen
          name="HomeTab"
          options={{
            title: 'Home',
            tabBarIcon: homeIcon,
          }}
        >
          {() => <HomeScreen initialTypeId={initialTypeId} initialLang={initialLang} />}
        </Tab.Screen>

        <Tab.Screen
          name="SearchTab"
          component={ExploreScreen}
          options={{
            title: 'Search',
            tabBarIcon: searchIcon,
          }}
        />

        <Tab.Screen
          name="NewHotTab"
          component={NewHotScreen}
          options={{
            title: 'New & Hot',
            tabBarIcon: hotIcon,
          }}
        />

        <Tab.Screen
          name="ProfileTab"
          component={ProfileScreen}
          options={{
            title: 'My Space',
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
    backgroundColor: AppTheme.surface,
    borderTopColor: AppTheme.surfaceBorder,
  },
  tabLabel: {
    fontSize: 12,
    fontWeight: '600',
    marginTop: 3,
  },
});
