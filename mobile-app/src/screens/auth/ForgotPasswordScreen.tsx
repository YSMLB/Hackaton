import React, { useState } from 'react';
import { StyleSheet } from 'react-native';
import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { AuthStackParamList } from '../../navigation/auth/AuthNavigator';
import { LabeledInput, PrimaryButton, ScreenContainer } from '../../components/UI';
import { spacing } from '../../styles/theme';
import { forgotPasswordRequest } from '../../services/auth';

type Props = NativeStackScreenProps<AuthStackParamList, 'ForgotPassword'>;

const ForgotPasswordScreen: React.FC<Props> = ({ navigation }) => {
  const [email, setEmail] = useState('');

  const onSubmit = async () => {
    if (!email) return;
    await forgotPasswordRequest(email);
    navigation.navigate('CodeVerification', { email });
  };

  return (
    <ScreenContainer>
      <LabeledInput label="Введите почту" keyboardType="email-address" value={email} onChangeText={setEmail} />
      <PrimaryButton title="Отправить" onPress={onSubmit} />
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  container: {
    marginTop: spacing.xl,
  },
});

export default ForgotPasswordScreen;

