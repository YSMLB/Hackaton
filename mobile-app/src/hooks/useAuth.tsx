import React, { createContext, useContext, useEffect, useState } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { loginRequest, registerRequest } from '../services/auth';

type AuthContextType = {
  isAuthenticated: boolean;
  initializing: boolean;
  token: string | null;
  login: (email: string, password: string) => Promise<void>;
  register: (fullName: string, email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [token, setToken] = useState<string | null>(null);
  const [initializing, setInitializing] = useState(true);

  useEffect(() => {
    const loadToken = async () => {
      const saved = await AsyncStorage.getItem('jwt_token');
      if (saved) setToken(saved);
      setInitializing(false);
    };
    loadToken();
  }, []);

  const login = async (email: string, password: string) => {
    const t = await loginRequest(email, password);
    setToken(t);
    await AsyncStorage.setItem('jwt_token', t);
  };

  const register = async (fullName: string, email: string, password: string) => {
    const t = await registerRequest(fullName, email, password);
    setToken(t);
    await AsyncStorage.setItem('jwt_token', t);
  };

  const logout = async () => {
    setToken(null);
    await AsyncStorage.removeItem('jwt_token');
  };

  return (
    <AuthContext.Provider
      value={{
        isAuthenticated: !!token,
        initializing,
        token,
        login,
        register,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return ctx;
};

