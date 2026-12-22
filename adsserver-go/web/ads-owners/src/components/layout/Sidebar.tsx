import React from 'react';
import { NavLink, Link, useNavigate } from 'react-router-dom';
import {
  LayoutDashboard,
  Megaphone,
  Image,
  Sparkles,
  Users,
  Wallet,
  Settings,
  Plus,
  Home,
  LogOut,
  Database,
  CreditCard,
  FileText,
  FileCheck,
  Bell
} from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { useNotification } from '../../context/NotificationContext';

export const Sidebar: React.FC = () => {
  const { logout } = useAuth();
  const navigate = useNavigate();
  const { showToast } = useNotification();

  const navItems = [
    { name: 'Dashboard', path: '/dashboard', icon: LayoutDashboard },
    { name: 'My Submissions Status', path: '/ad-approvals', icon: FileCheck, badge: '2 Pending' },
    { name: 'Campaign Creator', path: '/campaign-creator', icon: Megaphone },
    { name: 'Creative Library', path: '/creative-library', icon: Image },
    { name: 'Performance Lab', path: '/performance-lab', icon: Sparkles },
    { name: 'Audience Builder', path: '/audience-builder', icon: Users },
    { name: 'Notification Center', path: '/notifications', icon: Bell },
    { name: 'Billing & Credits', path: '/billing', icon: Wallet },
    { name: 'Payment Checkout', path: '/checkout', icon: CreditCard },
    { name: 'Payment Invoices', path: '/payment-history', icon: FileText },
    { name: 'Settings & Org', path: '/settings', icon: Settings },
  ];

  const handleSignOut = () => {
    logout();
    showToast('Signed Out', 'You have been successfully signed out.', 'info');
    navigate('/login');
  };

  return (
    <aside className="hidden md:flex flex-col w-sidebar-width h-screen fixed left-0 top-0 bg-surface-container-low border-r border-outline-variant z-40">
      <div className="flex flex-col py-6 px-4 h-full">
        {/* Brand Header */}
        <div className="mb-6 px-2">
          <Link to="/" className="flex items-center gap-3 group">
            <div className="w-10 h-10 bg-primary flex items-center justify-center rounded-xl text-white shadow-sm group-hover:scale-105 transition-transform">
              <Database className="w-5 h-5 fill-current" />
            </div>
            <div>
              <h1 className="font-bold text-base text-on-surface leading-tight">MaxAds</h1>
              <p className="text-xs text-secondary opacity-70">Advertiser Portal</p>
            </div>
          </Link>
        </div>

        {/* Navigation Items */}
        <nav className="flex-1 space-y-1 overflow-y-auto">
          {navItems.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.path}
                to={item.path}
                className={({ isActive }) =>
                  `flex items-center justify-between px-4 py-2.5 transition-all rounded-xl text-xs font-semibold ${
                    isActive
                      ? 'bg-primary text-white shadow-sm'
                      : 'text-secondary hover:bg-surface-container-high'
                  }`
                }
              >
                <div className="flex items-center gap-3">
                  <Icon className="w-4 h-4 shrink-0" />
                  <span>{item.name}</span>
                </div>
                {item.badge && (
                  <span className="px-2 py-0.5 bg-amber-500 text-white font-black text-[9px] rounded-full uppercase shadow-xs">
                    {item.badge}
                  </span>
                )}
              </NavLink>
            );
          })}

          <div className="pt-4 pb-2 px-4 text-[10px] font-bold text-outline uppercase tracking-wider">
            Quick Actions
          </div>
          <Link
            to="/campaign-creator"
            className="w-full flex items-center justify-center gap-2 bg-primary-container text-white py-2.5 px-4 rounded-xl text-xs font-bold hover:bg-primary transition-colors shadow-sm"
          >
            <Plus className="w-4 h-4" />
            <span>New Campaign</span>
          </Link>
        </nav>

        {/* Sidebar Footer */}
        <div className="mt-auto border-t border-outline-variant pt-4 space-y-1">
          <Link
            to="/"
            className="flex items-center gap-3 px-4 py-2 text-xs font-medium text-secondary hover:bg-surface-container-high rounded-xl transition-all"
          >
            <Home className="w-4 h-4" />
            <span>Portal Home</span>
          </Link>
          <button
            onClick={handleSignOut}
            className="w-full flex items-center gap-3 px-4 py-2 text-xs font-medium text-secondary hover:bg-rose-50 hover:text-rose-600 rounded-xl transition-all text-left"
          >
            <LogOut className="w-4 h-4" />
            <span>Sign Out</span>
          </button>
        </div>
      </div>
    </aside>
  );
};
