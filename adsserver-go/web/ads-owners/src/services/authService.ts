import { User } from '../types';
import { mockUser } from '../data/mockData';
import { apiClient } from './apiClient';

export const authService = {
  async login(email: string, password?: string): Promise<{ user: User; token: string }> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 400));
      const token = 'mock_jwt_token_' + Date.now();
      const user = { ...mockUser, email };
      return { user, token };
    }

    const response = await apiClient.post('/auth/login', { email, password });
    const { token, role } = response.data.data;
    const user: User = {
      id: 'usr_' + Date.now(),
      name: email.split('@')[0],
      email,
      organization: 'Nike Global',
      role: (role || '').toLowerCase().includes('admin') ? 'admin' : 'manager',
      avatarUrl: email.slice(0, 2).toUpperCase()
    };
    return { user, token };
  },

  async signup(name: string, email: string, organization: string, password?: string): Promise<{ user: User; token: string }> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 500));
      const token = 'mock_jwt_token_' + Date.now();
      const user: User = {
        id: 'usr_' + Date.now(),
        name,
        email,
        organization,
        role: 'admin',
        avatarUrl: name.slice(0, 2).toUpperCase()
      };
      return { user, token };
    }

    const response = await apiClient.post('/auth/register', { name, email, organization, password });
    const { token, role } = response.data.data;
    const user: User = {
      id: 'usr_' + Date.now(),
      name,
      email,
      organization,
      role: (role || '').toLowerCase().includes('admin') ? 'admin' : 'manager',
      avatarUrl: name.slice(0, 2).toUpperCase()
    };
    return { user, token };
  },

  async getCurrentUser(): Promise<User | null> {
    const saved = localStorage.getItem('adops_user');
    if (saved) {
      return JSON.parse(saved);
    }
    return null;
  }
};
