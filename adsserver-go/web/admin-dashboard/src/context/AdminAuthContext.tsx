import React, { createContext, useContext, useState } from 'react';
import { AdminUser, AdminRole, AdminAuthState } from '../types';
import { INITIAL_ADMIN_USER } from '../data/mockAdminData';

interface AdminAuthContextType {
  authState: AdminAuthState;
  switchRole: (role: AdminRole) => void;
  login: (email: string) => Promise<boolean>;
  logout: () => void;
}

const AdminAuthContext = createContext<AdminAuthContextType | undefined>(undefined);

export const AdminAuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [authState, setAuthState] = useState<AdminAuthState>({
    user: INITIAL_ADMIN_USER,
    token: 'admin-jwt-token-998822',
    isAuthenticated: true,
    isLoading: false
  });

  const switchRole = (role: AdminRole) => {
    if (!authState.user) return;
    
    let dept = 'Global Operations & Governance';
    let permissions = ['APPROVE_ADS', 'VERIFY_PAYMENTS', 'MANAGE_TENANTS', 'SYSTEM_TELEMETRY', 'AUDIT_LOGS', 'SYSTEM_SETTINGS'];

    if (role === 'MODERATOR') {
      dept = 'Ad Moderation & Quality Assurance';
      permissions = ['APPROVE_ADS', 'AUDIT_LOGS'];
    } else if (role === 'FINANCE_AUDITOR') {
      dept = 'Treasury & Revenue Governance';
      permissions = ['VERIFY_PAYMENTS', 'AUDIT_LOGS'];
    } else if (role === 'OPS_MANAGER') {
      dept = 'Infrastructure & Telemetry';
      permissions = ['SYSTEM_TELEMETRY', 'MANAGE_TENANTS', 'AUDIT_LOGS'];
    }

    const updatedUser: AdminUser = {
      ...authState.user,
      role,
      department: dept,
      permissions
    };

    setAuthState((prev) => ({ ...prev, user: updatedUser }));
  };

  const login = async (email: string): Promise<boolean> => {
    setAuthState((prev) => ({ ...prev, isLoading: true }));
    return new Promise((resolve) => {
      setTimeout(() => {
        setAuthState({
          user: {
            ...INITIAL_ADMIN_USER,
            email
          },
          token: 'admin-jwt-token-998822',
          isAuthenticated: true,
          isLoading: false
        });
        resolve(true);
      }, 500);
    });
  };

  const logout = () => {
    setAuthState({
      user: null,
      token: null,
      isAuthenticated: false,
      isLoading: false
    });
  };

  return (
    <AdminAuthContext.Provider value={{ authState, switchRole, login, logout }}>
      {children}
    </AdminAuthContext.Provider>
  );
};

export const useAdminAuth = () => {
  const context = useContext(AdminAuthContext);
  if (!context) {
    throw new Error('useAdminAuth must be used within an AdminAuthProvider');
  }
  return context;
};
