import { api } from './api';
import { Subscription } from '../types/subscription';

export const getSubscriptions = async (): Promise<Subscription[]> => {
  const res = await api.get<Subscription[]>('/subscriptions');
  return res.data;
};

export const createSubscription = async (payload: Partial<Subscription>): Promise<Subscription> => {
  const res = await api.post<Subscription>('/subscriptions', payload);
  return res.data;
};

export const updateSubscription = async (id: number, payload: Partial<Subscription>): Promise<Subscription> => {
  const res = await api.put<Subscription>(`/subscriptions/${id}`, payload);
  return res.data;
};

export const deleteSubscription = async (id: number): Promise<void> => {
  await api.delete(`/subscriptions/${id}`);
};

