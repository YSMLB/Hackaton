export type BillingPeriod = 'monthly' | 'yearly' | string;

export interface Subscription {
  id: number;
  user_id: number;
  service_name: string;
  price: number;
  currency: string;
  category: string;
  billing_period: BillingPeriod;
  next_payment_date: string;
  created_at: string;
}

