import React from 'react';
import { Routes, Route } from 'react-router-dom';
import { AppLayout } from '../components/layout/AppLayout';
import { ProtectedRoute } from './ProtectedRoute';

import { PortalHome } from '../pages/PortalHome';
import { Login } from '../pages/Login';
import { Signup } from '../pages/Signup';
import { ForgotPassword } from '../pages/ForgotPassword';
import { Dashboard } from '../pages/Dashboard';
import { AdApprovalManager } from '../pages/AdApprovalManager';
import { CampaignCreator } from '../pages/CampaignCreator';
import { CreativeLibrary } from '../pages/CreativeLibrary';
import { PerformanceLab } from '../pages/PerformanceLab';
import { AudienceBuilder } from '../pages/AudienceBuilder';
import { Billing } from '../pages/Billing';
import { PaymentCheckout } from '../pages/PaymentCheckout';
import { PaymentHistory } from '../pages/PaymentHistory';
import { NotificationCenter } from '../pages/NotificationCenter';
import { Settings } from '../pages/Settings';
import { NotFound } from '../pages/NotFound';

export const AppRoutes: React.FC = () => {
  return (
    <Routes>
      {/* Public Unprotected Routes */}
      <Route path="/" element={<PortalHome />} />
      <Route path="/login" element={<Login />} />
      <Route path="/signup" element={<Signup />} />
      <Route path="/forgot-password" element={<ForgotPassword />} />

      {/* Protected Dashboard Routes Wrapped in AppLayout */}
      <Route element={<ProtectedRoute />}>
        <Route element={<AppLayout />}>
          <Route path="/dashboard" element={<Dashboard />} />
          <Route path="/ad-approvals" element={<AdApprovalManager />} />
          <Route path="/campaign-creator" element={<CampaignCreator />} />
          <Route path="/creative-library" element={<CreativeLibrary />} />
          <Route path="/performance-lab" element={<PerformanceLab />} />
          <Route path="/audience-builder" element={<AudienceBuilder />} />
          <Route path="/billing" element={<Billing />} />
          <Route path="/checkout" element={<PaymentCheckout />} />
          <Route path="/payment-history" element={<PaymentHistory />} />
          <Route path="/notifications" element={<NotificationCenter />} />
          <Route path="/settings" element={<Settings />} />
        </Route>
      </Route>

      {/* Catch-all 404 Route */}
      <Route path="*" element={<NotFound />} />
    </Routes>
  );
};
