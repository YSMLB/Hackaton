import React, { useState } from 'react';
import { Text, TouchableOpacity, StyleSheet, View } from 'react-native';
import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { AuthStackParamList } from '../../navigation/auth/AuthNavigator';
import { LabeledInput, PrimaryButton, ScreenContainer } from '../../components/UI';
import { colors, spacing } from '../../styles/theme';
import { useAuth } from '../../hooks/useAuth';

type Props = NativeStackScreenProps<AuthStackParamList, 'Login'>;

const LoginScreen: React.FC<Props> = ({ navigation }) => {
  const { login } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  const onSubmit = async () => {
    if (!email || !password) return;
    await login(email, password);
  };

  return (
    <ScreenContainer>
      <View style={styles.tabRow}>
        <TouchableOpacity onPress={() => navigation.navigate('CreateAccount')}>
          <Text style={styles.tabText}>Создать аккаунт</Text>
        </TouchableOpacity>
        <Text style={[styles.tabText, styles.tabActive]}>Войти</Text>
      </View>

      <LabeledInput label="Почта" keyboardType="email-address" autoCapitalize="none" value={email} onChangeText={setEmail} />
      <LabeledInput label="Пароль" secureTextEntry value={password} onChangeText={setPassword} />

      <TouchableOpacity onPress={() => navigation.navigate('ForgotPassword')}>
        <Text style={styles.forgot}>Забыли пароль?</Text>
      </TouchableOpacity>

      <PrimaryButton title="Войти" onPress={onSubmit} />
      <PrimaryButton title="Войти с помощью Google" variant="secondary" />
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  tabRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    marginTop: spacing.xl,
    marginBottom: spacing.lg,
  },
  tabText: {
    fontSize: 18,
    color: colors.textSecondary,
  },
  tabActive: {
    fontWeight: '600',
    color: colors.text,
    textDecorationLine: 'underline',
  },
  forgot: {
    alignSelf: 'flex-end',
    marginTop: spacing.sm,
    color: colors.primary,
    fontSize: 12,
  },
});

export default LoginScreen;

