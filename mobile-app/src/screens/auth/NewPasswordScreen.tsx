import React, { useState } from 'react';
import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { AuthStackParamList } from '../../navigation/auth/AuthNavigator';
import { LabeledInput, PrimaryButton, ScreenContainer } from '../../components/UI';
import { resetPasswordRequest } from '../../services/auth';

type Props = NativeStackScreenProps<AuthStackParamList, 'NewPassword'>;

const NewPasswordScreen: React.FC<Props> = ({ route, navigation }) => {
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');

  const onSubmit = async () => {
    if (!password || password !== confirm) return;
    await resetPasswordRequest(route.params.email, route.params.code, password);
    navigation.navigate('Login');
  };

  return (
    <ScreenContainer>
      <LabeledInput label="Пароль" secureTextEntry value={password} onChangeText={setPassword} />
      <LabeledInput label="Подтвердите пароль" secureTextEntry value={confirm} onChangeText={setConfirm} />
      <PrimaryButton title="Подтвердить" onPress={onSubmit} />
    </ScreenContainer>
  );
};

export default NewPasswordScreen;

