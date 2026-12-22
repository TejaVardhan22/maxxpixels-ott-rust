import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Bell,
  CheckCircle2,
  AlertTriangle,
  Info,
  XCircle,
  Search,
  CheckCheck,
  Trash2,
  ArrowRight
} from 'lucide-react';
import { useNotification } from '../context/NotificationContext';

interface SystemNotification {
  id: string;
  title: string;
  message: string;
  type: 'critical' | 'warning' | 'info' | 'success';
  timestamp: string;
  category: 'System & RTB' | 'Campaign Alerts' | 'Billing & Finance';
  isRead: boolean;
  actionUrl?: string;
  actionText?: string;
}

export const NotificationCenter: React.FC = () => {
  const { showToast } = useNotification();
  const [activeCategory, setActiveCategory] = useState<string>('All');
  const [searchQuery, setSearchQuery] = useState<string>('');

  const [notifications, setNotifications] = useState<SystemNotification[]>([
    {
      id: 'notif_01',
      title: 'Daily Budget Limit Reached',
      message: "Campaign 'Summer Sale 2024 - US' has reached 94% of its daily budget (₹1,410 / ₹1,500). Ad delivery will pause shortly.",
      type: 'critical',
      timestamp: '10 mins ago',
      category: 'Campaign Alerts',
      isRead: false,
      actionUrl: '/campaign-creator',
      actionText: 'Increase Daily Budget'
    },
    {
      id: 'notif_02',
      title: 'High QPS Telemetry Peak',
      message: 'Programmatic RTB engine hit peak traffic load of 148,290 QPS with p99 latency remaining optimal at 3.84ms.',
      type: 'info',
      timestamp: '25 mins ago',
      category: 'System & RTB',
      isRead: false,
      actionUrl: '/dashboard',
      actionText: 'View Dashboard Metrics'
    },
    {
      id: 'notif_03',
      title: 'Payment Receipt Issued',
      message: 'Successfully charged ₹514.50 via Visa ending in 4242. Invoice INV-2026-0601 generated and deposited to wallet.',
      type: 'success',
      timestamp: '2 hours ago',
      category: 'Billing & Finance',
      isRead: true,
      actionUrl: '/payment-history',
      actionText: 'Download Invoice PDF'
    },
    {
      id: 'notif_04',
      title: 'Bid Strategy Recommendation',
      message: "High CPC detected in 'Fall Preview Video Pre-roll'. Lower target CPA by 15% to increase overall account ROAS.",
      type: 'warning',
      timestamp: '5 hours ago',
      category: 'Campaign Alerts',
      isRead: true,
      actionUrl: '/performance-lab',
      actionText: 'Run AI Performance Optimizer'
    },
  ]);

  const handleMarkAllAsRead = () => {
    setNotifications(notifications.map((n) => ({ ...n, isRead: true })));
    showToast('Notifications Updated', 'All notifications marked as read.', 'info');
  };

  const handleClearAll = () => {
    setNotifications([]);
    showToast('Notifications Cleared', 'Cleared all notification history.', 'info');
  };

  const toggleReadStatus = (id: string) => {
    setNotifications(
      notifications.map((n) => (n.id === id ? { ...n, isRead: !n.isRead } : n))
    );
  };

  const filteredNotifications = notifications.filter((n) => {
    const matchesCategory = activeCategory === 'All' || n.category === activeCategory;
    const matchesSearch =
      n.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
      n.message.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  const unreadCount = notifications.filter((n) => !n.isRead).length;

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface flex items-center gap-2">
            <Bell className="w-6 h-6 text-primary" /> MaxAds Notification Center
          </h1>
          <p className="text-xs text-secondary mt-1">Review system telemetry alerts, budget warnings, and financial receipt logs.</p>
        </div>
        <div className="flex items-center gap-3">
          <button
            onClick={handleMarkAllAsRead}
            disabled={unreadCount === 0}
            className="px-4 py-2 bg-slate-100 text-secondary text-xs font-bold rounded-xl hover:bg-slate-200 transition-colors flex items-center gap-1.5 disabled:opacity-40"
          >
            <CheckCheck className="w-4 h-4" /> Mark All as Read
          </button>
          <button
            onClick={handleClearAll}
            disabled={notifications.length === 0}
            className="px-4 py-2 bg-rose-50 text-rose-700 text-xs font-bold rounded-xl hover:bg-rose-100 transition-colors flex items-center gap-1.5 disabled:opacity-40"
          >
            <Trash2 className="w-4 h-4" /> Clear History
          </button>
        </div>
      </div>

      {/* Filter Tabs & Search */}
      <div className="bg-white rounded-2xl border border-outline-variant p-6 space-y-6 shadow-sm">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          {/* Category Tabs */}
          <div className="flex items-center gap-2 overflow-x-auto text-xs font-semibold text-secondary">
            {['All', 'Campaign Alerts', 'System & RTB', 'Billing & Finance'].map((cat) => (
              <button
                key={cat}
                onClick={() => setActiveCategory(cat)}
                className={`px-4 py-2 rounded-xl transition-all ${
                  activeCategory === cat
                    ? 'bg-primary text-white font-bold shadow-sm'
                    : 'bg-slate-50 border border-slate-200 text-secondary hover:bg-slate-100'
                }`}
              >
                {cat} {cat === 'All' ? `(${notifications.length})` : ''}
              </button>
            ))}
          </div>

          {/* Search Bar */}
          <div className="relative w-full sm:w-72">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search notifications..."
              className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-4 py-2 text-xs outline-none focus:ring-2 focus:ring-primary/20"
            />
          </div>
        </div>

        {/* Notifications List */}
        {filteredNotifications.length === 0 ? (
          <div className="py-12 text-center text-xs text-secondary space-y-2">
            <Bell className="w-8 h-8 text-outline mx-auto" />
            <p className="font-bold text-on-surface">No notifications found</p>
            <p className="text-[11px]">All clear! There are no alerts matching your search criteria.</p>
          </div>
        ) : (
          <div className="space-y-4">
            {filteredNotifications.map((item) => (
              <div
                key={item.id}
                className={`p-5 rounded-2xl border transition-all flex flex-col sm:flex-row sm:items-start justify-between gap-4 ${
                  !item.isRead
                    ? 'bg-blue-50/40 border-primary/30 shadow-sm'
                    : 'bg-white border-slate-200 hover:border-slate-300'
                }`}
              >
                <div className="flex items-start gap-3.5">
                  <div className="mt-0.5 shrink-0">
                    {item.type === 'critical' && <XCircle className="w-5 h-5 text-rose-500" />}
                    {item.type === 'warning' && <AlertTriangle className="w-5 h-5 text-amber-500" />}
                    {item.type === 'info' && <Info className="w-5 h-5 text-primary" />}
                    {item.type === 'success' && <CheckCircle2 className="w-5 h-5 text-emerald-500" />}
                  </div>

                  <div className="space-y-1">
                    <div className="flex items-center gap-2">
                      <h4 className="font-bold text-sm text-on-surface">{item.title}</h4>
                      {!item.isRead && (
                        <span className="w-2 h-2 rounded-full bg-primary" />
                      )}
                      <span className="text-[10px] font-bold text-secondary bg-slate-100 px-2 py-0.5 rounded font-mono">
                        {item.category}
                      </span>
                    </div>
                    <p className="text-xs text-secondary leading-relaxed">{item.message}</p>
                    <p className="text-[10px] font-mono text-outline">{item.timestamp}</p>
                  </div>
                </div>

                <div className="flex items-center gap-3 self-end sm:self-auto shrink-0">
                  {item.actionUrl && (
                    <Link
                      to={item.actionUrl}
                      className="px-3.5 py-1.5 bg-primary text-white text-xs font-bold rounded-xl hover:bg-primary-container transition-colors flex items-center gap-1 shadow-sm"
                    >
                      {item.actionText || 'View'} <ArrowRight className="w-3.5 h-3.5" />
                    </Link>
                  )}
                  <button
                    onClick={() => toggleReadStatus(item.id)}
                    className="text-xs text-secondary hover:text-on-surface font-semibold px-2 py-1"
                  >
                    {item.isRead ? 'Mark Unread' : 'Mark Read'}
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};
