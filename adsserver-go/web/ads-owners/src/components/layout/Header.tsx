import React, { useState } from 'react';
import { Link, NavLink, useNavigate } from 'react-router-dom';
import {
  Search,
  Bell,
  ChevronDown,
  Sparkles,
  User as UserIcon,
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  Menu,
  X,
  LayoutDashboard,
  Megaphone,
  Image,
  Users,
  Wallet,
  Settings,
  CreditCard,
  FileText,
  LogOut,
  Key,
  Building
} from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { useNotification } from '../../context/NotificationContext';

export const Header: React.FC = () => {
  const { user, logout } = useAuth();
  const { toasts, showToast } = useNotification();
  const navigate = useNavigate();

  const [popoverOpen, setPopoverOpen] = useState(false);
  const [profileMenuOpen, setProfileMenuOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [unreadCount, setUnreadCount] = useState(toasts.length + 2);

  const handleTogglePopover = () => {
    setPopoverOpen(!popoverOpen);
    setProfileMenuOpen(false);
  };

  const handleToggleProfileMenu = () => {
    setProfileMenuOpen(!profileMenuOpen);
    setPopoverOpen(false);
  };

  const handleClearPopover = () => {
    setUnreadCount(0);
    showToast('Notifications Cleared', 'Marked recent alerts as read.');
    setPopoverOpen(false);
  };

  const handleSignOut = () => {
    logout();
    showToast('Signed Out', 'Successfully logged out of MaxAds Console.', 'info');
    navigate('/login');
  };

  const mobileNavItems = [
    { name: 'Dashboard', path: '/dashboard', icon: LayoutDashboard },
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

  return (
    <>
      <header className="h-16 h-topbar-height bg-white/95 backdrop-blur-md border-b border-outline-variant sticky top-0 z-30 px-4 md:px-8 flex items-center justify-between shadow-xs">
        {/* Mobile Hamburger & Search */}
        <div className="flex items-center gap-3">
          <button
            onClick={() => setMobileMenuOpen(true)}
            className="md:hidden p-2 text-secondary hover:text-on-surface rounded-xl hover:bg-slate-100 transition-colors"
          >
            <Menu className="w-5 h-5" />
          </button>

          {/* Search Input */}
          <div className="relative w-48 sm:w-64 md:w-96">
            <Search className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-outline" />
            <input
              type="text"
              placeholder="Search MaxAds campaigns..."
              className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/20 transition-all placeholder:text-outline font-medium"
            />
          </div>
        </div>

        {/* Right Controls */}
        <div className="flex items-center gap-3 md:gap-4 shrink-0">
          {/* Realtime Status Badge */}
          <div className="hidden lg:flex items-center gap-2 px-3 py-1 bg-emerald-50 text-emerald-800 rounded-full border border-emerald-200 text-xs font-semibold">
            <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse" />
            <span>MaxAds RTB Node: Active</span>
          </div>

          {/* Notifications Bell with Popover Drawer */}
          <div className="relative">
            <button
              onClick={handleTogglePopover}
              className="relative p-2 text-secondary hover:text-on-surface hover:bg-slate-100 rounded-xl transition-all cursor-pointer"
            >
              <Bell className="w-5 h-5" />
              {unreadCount > 0 && (
                <span className="absolute top-1.5 right-1.5 w-2.5 h-2.5 bg-rose-500 rounded-full ring-2 ring-white animate-pulse" />
              )}
            </button>

            {/* Notification Popover Panel */}
            {popoverOpen && (
              <div className="absolute right-0 mt-2 w-80 sm:w-96 bg-white rounded-2xl border border-outline-variant shadow-xl p-4 space-y-3 z-50 animate-in zoom-in-95 duration-150">
                <div className="flex items-center justify-between border-b border-slate-100 pb-3">
                  <div className="flex items-center gap-1.5">
                    <Bell className="w-4 h-4 text-primary" />
                    <h3 className="font-bold text-xs text-on-surface">Recent Notifications</h3>
                  </div>
                  <button
                    onClick={handleClearPopover}
                    className="text-[10px] text-secondary hover:text-primary font-semibold"
                  >
                    Mark All Read
                  </button>
                </div>

                <div className="space-y-2 max-h-64 overflow-y-auto">
                  <div className="p-3 bg-rose-50 border-l-4 border-rose-500 rounded-xl text-xs space-y-1">
                    <div className="flex justify-between items-center font-bold text-rose-900">
                      <span className="flex items-center gap-1">
                        <AlertTriangle className="w-3.5 h-3.5 text-rose-500" /> Daily Budget Alert
                      </span>
                      <span className="text-[9px] text-rose-700">10m ago</span>
                    </div>
                    <p className="text-[11px] text-on-surface">Summer Sale 2024 has reached 94% of daily limit.</p>
                  </div>

                  <div className="p-3 bg-blue-50 border-l-4 border-primary rounded-xl text-xs space-y-1">
                    <div className="flex justify-between items-center font-bold text-primary">
                      <span className="flex items-center gap-1">
                        <Sparkles className="w-3.5 h-3.5 text-primary" /> QPS Telemetry Peak
                      </span>
                      <span className="text-[9px] font-mono text-secondary">25m ago</span>
                    </div>
                    <p className="text-[11px] text-on-surface">RTB Node hit peak 148,290 QPS with p99 latency 3.84ms.</p>
                  </div>

                  <div className="p-3 bg-emerald-50 border-l-4 border-emerald-500 rounded-xl text-xs space-y-1">
                    <div className="flex justify-between items-center font-bold text-emerald-900">
                      <span className="flex items-center gap-1">
                        <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" /> Payment Processed
                      </span>
                      <span className="text-[9px] font-mono text-secondary">2h ago</span>
                    </div>
                    <p className="text-[11px] text-on-surface">Invoice INV-2026-0601 charged ₹514.50 via Visa.</p>
                  </div>
                </div>

                <div className="pt-2 border-t border-slate-100 text-center">
                  <Link
                    to="/notifications"
                    onClick={() => setPopoverOpen(false)}
                    className="text-xs font-bold text-primary hover:underline flex items-center justify-center gap-1"
                  >
                    View All Notifications <ArrowRight className="w-3.5 h-3.5" />
                  </Link>
                </div>
              </div>
            )}
          </div>

          {/* Interactive User Profile & Dropdown Menu */}
          <div className="relative">
            <button
              onClick={handleToggleProfileMenu}
              className="flex items-center gap-2 md:gap-3 border-l border-outline-variant pl-3 md:pl-4 p-1 rounded-xl hover:bg-slate-100 transition-colors cursor-pointer text-left"
            >
              <div className="w-8 h-8 rounded-xl bg-primary text-white flex items-center justify-center font-bold text-xs shadow-sm shrink-0">
                {user?.avatarUrl || <UserIcon className="w-4 h-4" />}
              </div>
              <div className="hidden sm:block">
                <p className="text-xs font-bold text-on-surface leading-tight truncate">{user?.name || 'Nike Global'}</p>
                <p className="text-[10px] text-secondary flex items-center gap-1">
                  <Sparkles className="w-3 h-3 text-amber-500" /> Advertiser Account
                </p>
              </div>
              <ChevronDown className={`w-4 h-4 text-outline transition-transform ${profileMenuOpen ? 'rotate-180' : ''}`} />
            </button>

            {/* Profile Dropdown Panel */}
            {profileMenuOpen && (
              <div className="absolute right-0 mt-2 w-64 bg-white rounded-2xl border border-outline-variant shadow-xl p-4 space-y-3 z-50 animate-in zoom-in-95 duration-150">
                <div className="border-b border-slate-100 pb-3 space-y-1">
                  <p className="font-bold text-xs text-on-surface">{user?.name || 'Nike Enterprise Manager'}</p>
                  <p className="text-[11px] text-secondary font-mono truncate">{user?.email || 'nike.admin@maxads.com'}</p>
                  <div className="inline-flex items-center gap-1 text-[10px] font-bold text-primary bg-blue-50 px-2 py-0.5 rounded-full mt-1">
                    <Building className="w-3 h-3" /> {user?.organization || 'Nike Global'}
                  </div>
                </div>

                <div className="space-y-1 text-xs font-semibold text-secondary">
                  <Link
                    to="/settings"
                    onClick={() => setProfileMenuOpen(false)}
                    className="flex items-center gap-2.5 px-3 py-2 rounded-xl hover:bg-slate-100 hover:text-on-surface transition-colors"
                  >
                    <Settings className="w-4 h-4 text-primary" />
                    <span>Organization Settings</span>
                  </Link>

                  <Link
                    to="/billing"
                    onClick={() => setProfileMenuOpen(false)}
                    className="flex items-center gap-2.5 px-3 py-2 rounded-xl hover:bg-slate-100 hover:text-on-surface transition-colors"
                  >
                    <Wallet className="w-4 h-4 text-emerald-600" />
                    <span>Billing & Credits</span>
                  </Link>

                  <Link
                    to="/settings"
                    onClick={() => setProfileMenuOpen(false)}
                    className="flex items-center gap-2.5 px-3 py-2 rounded-xl hover:bg-slate-100 hover:text-on-surface transition-colors"
                  >
                    <Key className="w-4 h-4 text-indigo-600" />
                    <span>API Keys & Tokens</span>
                  </Link>
                </div>

                <div className="pt-2 border-t border-slate-100">
                  <button
                    onClick={handleSignOut}
                    className="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-bold text-rose-600 hover:bg-rose-50 transition-colors text-left cursor-pointer"
                  >
                    <LogOut className="w-4 h-4" />
                    <span>Sign Out</span>
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </header>

      {/* Mobile Slide-Out Drawer Overlay */}
      {mobileMenuOpen && (
        <div className="fixed inset-0 z-50 flex md:hidden animate-in fade-in duration-200">
          <div className="fixed inset-0 bg-black/50" onClick={() => setMobileMenuOpen(false)} />
          <div className="relative bg-white w-72 h-full flex flex-col p-6 z-10 space-y-6 shadow-2xl overflow-y-auto">
            <div className="flex items-center justify-between border-b border-slate-100 pb-4">
              <h2 className="font-extrabold text-base text-on-surface">MaxAds Menu</h2>
              <button
                onClick={() => setMobileMenuOpen(false)}
                className="p-1 rounded-lg text-secondary hover:bg-slate-100"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <nav className="space-y-1 flex-1">
              {mobileNavItems.map((item) => {
                const Icon = item.icon;
                return (
                  <NavLink
                    key={item.path}
                    to={item.path}
                    onClick={() => setMobileMenuOpen(false)}
                    className={({ isActive }) =>
                      `flex items-center gap-3 px-4 py-2.5 rounded-xl text-xs font-semibold transition-all ${
                        isActive
                          ? 'bg-primary text-white shadow-sm'
                          : 'text-secondary hover:bg-slate-100'
                      }`
                    }
                  >
                    <Icon className="w-4 h-4" />
                    <span>{item.name}</span>
                  </NavLink>
                );
              })}
            </nav>
          </div>
        </div>
      )}
    </>
  );
};
