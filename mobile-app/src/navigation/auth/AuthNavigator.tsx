import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import CreateAccountScreen from '../../screens/auth/CreateAccountScreen';
import LoginScreen from '../../screens/auth/LoginScreen';
import ForgotPasswordScreen from '../../screens/auth/ForgotPasswordScreen';
import CodeVerificationScreen from '../../screens/auth/CodeVerificationScreen';
import NewPasswordScreen from '../../screens/auth/NewPasswordScreen';

export type AuthStackParamList = {
  CreateAccount: undefined;
  Login: undefined;
  ForgotPassword: undefined;
  CodeVerification: { email: string };
  NewPassword: { email: string; code: string };
};

const Stack = createNativeStackNavigator<AuthStackParamList>();

const AuthNavigator: React.FC = () => (
  <Stack.Navigator screenOptions={{ headerShown: false }}>
    <Stack.Screen name="CreateAccount" component={CreateAccountScreen} />
    <Stack.Screen name="Login" component={LoginScreen} />
    <Stack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
    <Stack.Screen name="CodeVerification" component={CodeVerificationScreen} />
    <Stack.Screen name="NewPassword" component={NewPasswordScreen} />
  </Stack.Navigator>
);

export default AuthNavigator;

