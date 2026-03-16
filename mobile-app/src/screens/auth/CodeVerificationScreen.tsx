import React, { useState } from 'react';
import { View, StyleSheet, TextInput } from 'react-native';
import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { AuthStackParamList } from '../../navigation/auth/AuthNavigator';
import { PrimaryButton, ScreenContainer } from '../../components/UI';
import { colors, radius, spacing } from '../../styles/theme';
import { verifyCodeRequest } from '../../services/auth';

type Props = NativeStackScreenProps<AuthStackParamList, 'CodeVerification'>;

const CodeVerificationScreen: React.FC<Props> = ({ route, navigation }) => {
  const [code, setCode] = useState('');

  const onSubmit = async () => {
    if (code.length !== 6) return;
    await verifyCodeRequest(route.params.email, code);
    navigation.navigate('NewPassword', { email: route.params.email, code });
  };

  const handleChange = (text: string) => {
    const sanitized = text.replace(/[^0-9]/g, '').slice(0, 6);
    setCode(sanitized);
  };

  return (
    <ScreenContainer>
      <View style={styles.codeRow}>
        {Array.from({ length: 6 }).map((_, idx) => (
          <View key={idx} style={styles.codeBox}>
            <TextInput
              style={styles.codeInput}
              keyboardType="number-pad"
              maxLength={6}
              value={code[idx] ?? ''}
              onChangeText={handleChange}
            />
          </View>
        ))}
      </View>
      <PrimaryButton title="Отправить" onPress={onSubmit} />
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  codeRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    marginTop: spacing.xl,
    marginBottom: spacing.lg,
  },
  codeBox: {
    width: 44,
    height: 52,
    borderRadius: radius.md,
    backgroundColor: '#F5F5F7',
    justifyContent: 'center',
    alignItems: 'center',
  },
  codeInput: {
    fontSize: 18,
    textAlign: 'center',
    color: colors.text,
  },
});

export default CodeVerificationScreen;

