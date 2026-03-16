import { api } from './api';

export const registerRequest = async (fullName: string, email: string, password: string): Promise<string> => {
  // fullName можно сохранить позже в профиле; сейчас бэкенд ожидает только email/пароль
  const res = await api.post('/auth/register', { email, password });
  return res.data.token;
};

export const loginRequest = async (email: string, password: string): Promise<string> => {
  const res = await api.post('/auth/login', { email, password });
  return res.data.token;
};

export const forgotPasswordRequest = async (email: string): Promise<void> => {
  await api.post('/auth/forgot-password', { email });
};

export const verifyCodeRequest = async (email: string, code: string): Promise<void> => {
  await api.post('/auth/verify-code', { email, code });
};

export const resetPasswordRequest = async (email: string, code: string, password: string): Promise<void> => {
  await api.post('/auth/reset-password', { email, code, password });
};

