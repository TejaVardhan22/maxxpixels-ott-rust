import React, { useEffect, useState } from 'react';
import { NavLink } from 'react-router-dom';
import {
  LayoutDashboard,
  FileCheck2,
  Receipt,
  Users,
  Activity,
  History,
  Settings,
  ShieldAlert,
  ShieldCheck,
  ChevronRight,
  LogOut
} from 'lucide-react';
import { useAdminAuth } from '../../context/AdminAuthContext';
import { adminService } from '../../services/adminService';
import { AdminRole } from '../../types';

export const AdminSidebar: React.FC = () => {
  const { authState, switchRole, logout } = useAdminAuth();
  const [pendingAdsCount, setPendingAdsCount] = useState(0);
  const [pendingPaymentsCount, setPendingPaymentsCount] = useState(0);

  useEffect(() => {
    const fetchCounts = async () => {
      const [creatives, invoices] = await Promise.all([
        adminService.getCreatives(),
        adminService.getInvoices()
      ]);
      setPendingAdsCount(creatives.filter((c) => c.status === 'PENDING').length);
      setPendingPaymentsCount(invoices.filter((i) => i.status === 'Pending Admin Verification').length);
    };
    fetchCounts();
    const interval = setInterval(fetchCounts, 5000);
    return () => clearInterval(interval);
  }, []);

  const navItems = [
    {
      to: '/admin',
      label: 'Governance Overview',
      icon: LayoutDashboard,
      badge: null
    },
    {
      to: '/admin/ad-approvals',
      label: 'Ad Approvals',
      icon: FileCheck2,
      badge: pendingAdsCount > 0 ? pendingAdsCount : null,
      badgeColor: 'bg-amber-500/20 text-amber-400 border-amber-500/30'
    },
    {
      to: '/admin/payment-verification',
      label: 'Payment Verification',
      icon: Receipt,
      badge: pendingPaymentsCount > 0 ? pendingPaymentsCount : null,
      badgeColor: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30'
    },
    {
      to: '/admin/advertisers',
      label: 'Advertisers & Tenants',
      icon: Users,
      badge: null
    },
    {
      to: '/admin/telemetry',
      label: 'System Telemetry',
      icon: Activity,
      badge: null
    },
    {
      to: '/admin/audit-logs',
      label: 'Audit Trail',
      icon: History,
      badge: null
    },
    {
      to: '/admin/settings',
      label: 'System Config',
      icon: Settings,
      badge: null
    }
  ];

  return (
    <aside className="w-64 bg-slate-900/90 border-r border-slate-800 flex flex-col h-full shrink-0">
      {/* Brand Header */}
      <div className="p-5 border-b border-slate-800 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-xl bg-gradient-to-tr from-amber-500 to-emerald-500 flex items-center justify-center shadow-lg shadow-amber-500/20">
            <ShieldCheck className="w-5 h-5 text-slate-950 stroke-[2.5]" />
          </div>
          <div>
            <span className="font-extrabold text-base tracking-tight text-slate-100 block leading-none">
              Stitch Admin
            </span>
            <span className="text-[10px] font-semibold tracking-wider text-amber-400 uppercase font-mono mt-1 block">
              Governance Portal
            </span>
          </div>
        </div>
      </div>

      {/* Role Switcher Widget */}
      <div className="p-4 border-b border-slate-800/80 bg-slate-950/40">
        <div className="flex items-center justify-between mb-2">
          <span className="text-[10px] uppercase font-bold tracking-wider text-slate-400 font-mono">
            Active Admin Role
          </span>
          <ShieldAlert className="w-3.5 h-3.5 text-amber-400" />
        </div>
        <select
          value={authState.user?.role || 'SUPER_ADMIN'}
          onChange={(e) => switchRole(e.target.value as AdminRole)}
          className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-2.5 py-1.5 text-xs text-slate-200 font-medium focus:outline-none focus:border-amber-500/60"
        >
          <option value="SUPER_ADMIN">👑 Super Admin</option>
          <option value="MODERATOR">🔍 Ad QA Moderator</option>
          <option value="FINANCE_AUDITOR">💳 Finance Auditor</option>
          <option value="OPS_MANAGER">⚡ Infrastructure Ops</option>
        </select>
        <span className="text-[10px] text-slate-400 mt-1.5 block truncate">
          Dept: {authState.user?.department}
        </span>
      </div>

      {/* Navigation Links */}
      <nav className="flex-1 p-3 space-y-1.5 overflow-y-auto">
        {navItems.map((item) => {
          const Icon = item.icon;
          return (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === '/admin'}
              className={({ isActive }) =>
                `flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-semibold transition-all duration-200 group ${
                  isActive
                    ? 'bg-amber-500/10 text-amber-400 border border-amber-500/20 shadow-sm'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50'
                }`
              }
            >
              <div className="flex items-center gap-3">
                <Icon className="w-4 h-4 transition-transform group-hover:scale-110" />
                <span>{item.label}</span>
              </div>
              <div className="flex items-center gap-2">
                {item.badge !== null && (
                  <span
                    className={`px-2 py-0.5 text-[10px] font-bold rounded-full border ${item.badgeColor}`}
                  >
                    {item.badge}
                  </span>
                )}
                <ChevronRight className="w-3.5 h-3.5 opacity-0 group-hover:opacity-100 transition-opacity" />
              </div>
            </NavLink>
          );
        })}
      </nav>

      {/* Admin User Footer */}
      <div className="p-4 border-t border-slate-800 bg-slate-950/60">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <img
              src={authState.user?.avatarUrl}
              alt="Admin Avatar"
              className="w-8 h-8 rounded-lg object-cover ring-1 ring-slate-700"
            />
            <div className="overflow-hidden">
              <p className="text-xs font-bold text-slate-200 truncate">{authState.user?.name}</p>
              <p className="text-[10px] text-slate-400 truncate">{authState.user?.email}</p>
            </div>
          </div>
          <button
            onClick={logout}
            title="Sign Out Admin"
            className="p-1.5 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition-colors"
          >
            <LogOut className="w-4 h-4" />
          </button>
        </div>
      </div>
    </aside>
  );
};
