import React from 'react';
import { Routes, Route, Navigate, Outlet } from 'react-router-dom';
import { AdminLayout } from '../components/layout/AdminLayout';
import { AdminDashboard } from '../pages/AdminDashboard';
import { AdApprovalQueue } from '../pages/AdApprovalQueue';
import { PaymentVerification } from '../pages/PaymentVerification';
import { AdvertiserManagement } from '../pages/AdvertiserManagement';
import { SystemTelemetry } from '../pages/SystemTelemetry';
import { AuditLogs } from '../pages/AuditLogs';
import { AdminSettings } from '../pages/AdminSettings';
import { AdminLogin } from '../pages/AdminLogin';
import { useAdminAuth } from '../context/AdminAuthContext';

const AdminProtectedRoute: React.FC = () => {
  const { authState } = useAdminAuth();
  if (!authState.isAuthenticated) {
    return <Navigate to="/login" replace />;
  }
  return <Outlet />;
};

export const AdminRoutes: React.FC = () => {
  return (
    <Routes>
      <Route path="/login" element={<AdminLogin />} />

      <Route element={<AdminProtectedRoute />}>
        <Route element={<AdminLayout />}>
          <Route path="/" element={<AdminDashboard />} />
          <Route path="/ad-approvals" element={<AdApprovalQueue />} />
          <Route path="/payment-verification" element={<PaymentVerification />} />
          <Route path="/advertisers" element={<AdvertiserManagement />} />
          <Route path="/telemetry" element={<SystemTelemetry />} />
          <Route path="/audit-logs" element={<AuditLogs />} />
          <Route path="/settings" element={<AdminSettings />} />
        </Route>
      </Route>

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
};
