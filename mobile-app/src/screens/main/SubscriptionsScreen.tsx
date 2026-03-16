import React, { useEffect, useState } from 'react';
import { FlatList, StyleSheet, Text, View, TouchableOpacity } from 'react-native';
import { ScreenContainer } from '../../components/UI';
import { colors, radius, spacing } from '../../styles/theme';
import { Subscription } from '../../types/subscription';
import { deleteSubscription, getSubscriptions } from '../../services/subscriptions';

const SubscriptionsScreen: React.FC = () => {
  const [subs, setSubs] = useState<Subscription[]>([]);

  const load = () => {
    getSubscriptions().then(setSubs).catch(() => {});
  };

  useEffect(() => {
    load();
  }, []);

  const onDelete = async (id: number) => {
    await deleteSubscription(id);
    load();
  };

  return (
    <ScreenContainer>
      <FlatList
        data={subs}
        keyExtractor={item => String(item.id)}
        contentContainerStyle={{ paddingTop: spacing.xl, paddingBottom: 80 }}
        renderItem={({ item }) => (
          <View style={styles.card}>
            <View>
              <Text style={styles.name}>{item.service_name}</Text>
              <Text style={styles.date}>Следующее списание: {new Date(item.next_payment_date).toLocaleDateString()}</Text>
            </View>
            <View>
              <Text style={styles.price}>{item.price.toFixed(0)} ₽/мес</Text>
              <View style={styles.btnRow}>
                <TouchableOpacity style={styles.smallBtn}>
                  <Text style={styles.smallBtnText}>Заморозить</Text>
                </TouchableOpacity>
                <TouchableOpacity style={[styles.smallBtn, styles.smallBtnDanger]} onPress={() => onDelete(item.id)}>
                  <Text style={[styles.smallBtnText, { color: '#FFF' }]}>Отменить</Text>
                </TouchableOpacity>
              </View>
            </View>
          </View>
        )}
      />
      <TouchableOpacity style={styles.fab}>
        <Text style={styles.fabText}>+</Text>
      </TouchableOpacity>
    </ScreenContainer>
  );
};

const styles = StyleSheet.create({
  card: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    padding: spacing.md,
    borderRadius: radius.lg,
    backgroundColor: '#FFF',
    marginBottom: spacing.md,
    shadowColor: '#000',
    shadowOpacity: 0.06,
    shadowRadius: 6,
    shadowOffset: { width: 0, height: 3 },
    elevation: 3,
  },
  name: {
    fontSize: 16,
    fontWeight: '600',
  },
  date: {
    marginTop: 4,
    fontSize: 12,
    color: colors.textSecondary,
  },
  price: {
    fontSize: 16,
    fontWeight: '700',
    textAlign: 'right',
  },
  btnRow: {
    flexDirection: 'row',
    marginTop: spacing.sm,
    justifyContent: 'flex-end',
  },
  smallBtn: {
    paddingHorizontal: spacing.sm,
    paddingVertical: 4,
    borderRadius: radius.sm,
    borderWidth: 1,
    borderColor: colors.gray,
    marginLeft: spacing.sm,
  },
  smallBtnDanger: {
    backgroundColor: colors.danger,
    borderColor: colors.danger,
  },
  smallBtnText: {
    fontSize: 11,
    color: colors.textSecondary,
  },
  fab: {
    position: 'absolute',
    right: spacing.lg,
    bottom: spacing.lg * 2,
    width: 56,
    height: 56,
    borderRadius: 28,
    backgroundColor: colors.primary,
    justifyContent: 'center',
    alignItems: 'center',
    shadowColor: '#000',
    shadowOpacity: 0.25,
    shadowRadius: 8,
    shadowOffset: { width: 0, height: 4 },
    elevation: 6,
  },
  fabText: {
    color: '#FFF',
    fontSize: 28,
    marginTop: -2,
  },
});

export default SubscriptionsScreen;

