import React, { useEffect, useState } from 'react';
import { ScrollView, Text, View, StyleSheet } from 'react-native';
import { ScreenContainer, PrimaryButton } from '../../components/UI';
import { colors, radius, spacing } from '../../styles/theme';
import { Subscription } from '../../types/subscription';
import { getSubscriptions } from '../../services/subscriptions';

const DashboardScreen: React.FC = () => {
  const [subs, setSubs] = useState<Subscription[]>([]);

  useEffect(() => {
    getSubscriptions().then(setSubs).catch(() => {});
  }, []);

  return (
    <ScreenContainer>
      <ScrollView showsVerticalScrollIndicator={false}>
        <Text style={styles.title}>Мои подписки</Text>

        <View style={styles.card}>
          <Text style={styles.cardTitle}>Расходы за месяц</Text>
          <Text style={styles.cardAmount}>
            {subs.reduce((sum, s) => sum + s.price, 0).toFixed(0)} ₽
          </Text>
        </View>

        <Text style={styles.sectionTitle}>Ближайшие списания</Text>
        {subs.slice(0, 5).map(sub => (
          <View key={sub.id} style={styles.subRow}>
            <View>
              <Text style={styles.subName}>{sub.service_name}</Text>
              <Text style={styles.subDate}>
                Следующее списание: {new Date(sub.next_payment_date).toLocaleDateString()}
              </Text>
            </View>
            <Text style={styles.subPrice}>{sub.price.toFixed(0)} ₽/мес</Text>
          </View>
        ))}

        {subs.length === 0 && (
          <PrimaryButton title="Добавить подписку" />
        )}
      </ScrollView>
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  title: {
    fontSize: 24,
    fontWeight: '700',
    marginTop: spacing.xl,
    marginBottom: spacing.lg,
  },
  card: {
    backgroundColor: colors.primary,
    borderRadius: radius.xl,
    padding: spacing.lg,
    marginBottom: spacing.lg,
  },
  cardTitle: {
    color: '#FFFFFF',
    opacity: 0.8,
    marginBottom: spacing.sm,
  },
  cardAmount: {
    color: '#FFFFFF',
    fontSize: 28,
    fontWeight: '700',
  },
  sectionTitle: {
    marginTop: spacing.lg,
    marginBottom: spacing.sm,
    fontSize: 18,
    fontWeight: '600',
  },
  subRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderColor: '#F0F0F0',
  },
  subName: {
    fontSize: 16,
    fontWeight: '500',
  },
  subDate: {
    fontSize: 12,
    color: colors.textSecondary,
  },
  subPrice: {
    fontSize: 16,
    fontWeight: '600',
  },
});

export default DashboardScreen;

