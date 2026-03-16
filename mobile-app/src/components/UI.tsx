import React from 'react';
import { Text, TouchableOpacity, View, TextInput, StyleSheet, TextInputProps, GestureResponderEvent } from 'react-native';
import { colors, radius, spacing } from '../styles/theme';

type ButtonProps = {
  title: string;
  onPress?: (event: GestureResponderEvent) => void;
  variant?: 'primary' | 'secondary';
};

export const PrimaryButton: React.FC<ButtonProps> = ({ title, onPress, variant = 'primary' }) => (
  <TouchableOpacity
    onPress={onPress}
    activeOpacity={0.85}
    style={[
      styles.button,
      variant === 'primary' ? styles.buttonPrimary : styles.buttonSecondary,
    ]}
  >
    <Text style={variant === 'primary' ? styles.buttonTextPrimary : styles.buttonTextSecondary}>
      {title}
    </Text>
  </TouchableOpacity>
);

type InputProps = TextInputProps & {
  label?: string;
};

export const LabeledInput: React.FC<InputProps> = ({ label, ...props }) => (
  <View style={styles.inputWrapper}>
    {label && <Text style={styles.label}>{label}</Text>}
    <View style={styles.inputContainer}>
      <TextInput
        placeholderTextColor={colors.textSecondary}
        style={styles.input}
        {...props}
      />
    </View>
  </View>
);

export const ScreenContainer: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <View style={styles.screen}>
    {children}
  </View>
);

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
    paddingHorizontal: spacing.lg,
  },
  button: {
    height: 52,
    borderRadius: radius.lg,
    justifyContent: 'center',
    alignItems: 'center',
    marginTop: spacing.md,
    shadowColor: '#000',
    shadowOpacity: 0.12,
    shadowRadius: 8,
    shadowOffset: { width: 0, height: 4 },
    elevation: 4,
  },
  buttonPrimary: {
    backgroundColor: colors.primary,
  },
  buttonSecondary: {
    backgroundColor: '#FFFFFF',
    borderWidth: 1,
    borderColor: colors.gray,
  },
  buttonTextPrimary: {
    color: '#FFFFFF',
    fontWeight: '600',
    fontSize: 16,
  },
  buttonTextSecondary: {
    color: colors.text,
    fontWeight: '500',
    fontSize: 16,
  },
  inputWrapper: {
    marginTop: spacing.md,
  },
  label: {
    marginBottom: spacing.xs,
    color: colors.textSecondary,
    fontSize: 14,
  },
  inputContainer: {
    backgroundColor: colors.grayLight,
    borderRadius: radius.md,
    paddingHorizontal: spacing.md,
    height: 48,
    justifyContent: 'center',
  },
  input: {
    fontSize: 16,
    color: colors.text,
  },
});

