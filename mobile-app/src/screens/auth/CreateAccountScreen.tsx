import React, { useState } from 'react';
import { Text, TouchableOpacity, StyleSheet, View } from 'react-native';
import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { AuthStackParamList } from '../../navigation/auth/AuthNavigator';
import { LabeledInput, PrimaryButton, ScreenContainer } from '../../components/UI';
import { colors, spacing } from '../../styles/theme';
import { useAuth } from '../../hooks/useAuth';

type Props = NativeStackScreenProps<AuthStackParamList, 'CreateAccount'>;

const CreateAccountScreen: React.FC<Props> = ({ navigation }) => {
  const { register } = useAuth();
  const [fullName, setFullName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');

  const onSubmit = async () => {
    if (!email || !password || password !== confirm) return;
    await register(fullName, email, password);
  };

  return (
    <ScreenContainer>
      <View style={styles.tabRow}>
        <Text style={[styles.tabText, styles.tabActive]}>Создать аккаунт</Text>
        <TouchableOpacity onPress={() => navigation.navigate('Login')}>
          <Text style={styles.tabText}>Войти</Text>
        </TouchableOpacity>
      </View>

      <LabeledInput label="ФИО" value={fullName} onChangeText={setFullName} />
      <LabeledInput label="Почта" keyboardType="email-address" autoCapitalize="none" value={email} onChangeText={setEmail} />
      <LabeledInput label="Пароль" secureTextEntry value={password} onChangeText={setPassword} />
      <LabeledInput label="Подтвердите пароль" secureTextEntry value={confirm} onChangeText={setConfirm} />

      <PrimaryButton title="Создать аккаунт" onPress={onSubmit} />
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
});

export default CreateAccountScreen;

