import React, { useState } from 'react';
import { View, Text, StyleSheet, Switch, TouchableOpacity } from 'react-native';
import { ScreenContainer } from '../../components/UI';
import { colors, radius, spacing } from '../../styles/theme';

const SettingsScreen: React.FC = () => {
  const [dark, setDark] = useState(false);

  return (
    <ScreenContainer>
      <View style={{ paddingTop: spacing.xl }}>
        <TouchableOpacity style={styles.row}>
          <Text style={styles.rowTitle}>Профиль</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.row}>
          <Text style={styles.rowTitle}>Способ оплаты</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.row}>
          <Text style={styles.rowTitle}>Уведомления</Text>
        </TouchableOpacity>
        <View style={styles.row}>
          <Text style={styles.rowTitle}>Тёмная тема</Text>
          <Switch value={dark} onValueChange={setDark} />
        </View>
      </View>
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderColor: '#EFEFF0',
  },
  rowTitle: {
    fontSize: 16,
  },
});

export default SettingsScreen;

