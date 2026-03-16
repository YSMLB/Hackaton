import React from 'react';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import DashboardScreen from '../../screens/main/DashboardScreen';
import SubscriptionsScreen from '../../screens/main/SubscriptionsScreen';
import SettingsScreen from '../../screens/main/SettingsScreen';
import CustomBottomTabBar from '../../components/CustomBottomTabBar';

export type MainTabParamList = {
  Home: undefined;
  Subscriptions: undefined;
  Settings: undefined;
};

const Tab = createBottomTabNavigator<MainTabParamList>();

const MainTabs: React.FC = () => (
  <Tab.Navigator
    screenOptions={{ headerShown: false }}
    tabBar={props => <CustomBottomTabBar {...props} />}
  >
    <Tab.Screen name="Home" component={DashboardScreen} />
    <Tab.Screen name="Subscriptions" component={SubscriptionsScreen} />
    <Tab.Screen name="Settings" component={SettingsScreen} />
  </Tab.Navigator>
);

export default MainTabs;

