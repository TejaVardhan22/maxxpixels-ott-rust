import React from 'react';
import { Search, Bell, Shield, ExternalLink } from 'lucide-react';
import { useAdminAuth } from '../../context/AdminAuthContext';

export const AdminHeader: React.FC = () => {
  const { authState } = useAdminAuth();

  return (
    <header className="h-16 bg-slate-900/60 backdrop-blur-md border-b border-slate-800 px-6 flex items-center justify-between sticky top-0 z-30">
      {/* Search & Global Context */}
      <div className="flex items-center gap-4 flex-1 max-w-md">
        <div className="relative w-full">
          <Search className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            type="text"
            placeholder="Search campaigns, UTR numbers, advertisers, or node IDs..."
            className="w-full bg-slate-950/80 border border-slate-800 rounded-xl pl-10 pr-4 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-amber-500/50 transition-colors font-sans"
          />
        </div>
      </div>

      {/* Right Controls */}
      <div className="flex items-center gap-4">
        {/* Node Telemetry Quick Status Pill */}
        <div className="hidden md:flex items-center gap-2 px-3 py-1.5 bg-emerald-500/10 border border-emerald-500/20 rounded-full text-xs font-semibold text-emerald-400 font-mono">
          <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
          <span>RTB Core: 99.98% Healthy</span>
        </div>

        {/* External Advertiser Portal Link */}
        <a
          href="/owners"
          target="_blank"
          rel="noreferrer"
          className="hidden sm:flex items-center gap-1.5 px-3 py-1.5 bg-slate-800/80 hover:bg-slate-800 text-slate-300 hover:text-white rounded-xl text-xs font-semibold border border-slate-700 transition-colors"
        >
          <span>Advertiser Portal</span>
          <ExternalLink className="w-3 h-3 text-slate-400" />
        </a>

        {/* Notifications Icon */}
        <button
          className="relative p-2 rounded-xl bg-slate-800/60 text-slate-400 hover:text-slate-200 border border-slate-700/60 transition-colors"
          title="Admin Alerts"
        >
          <Bell className="w-4 h-4" />
          <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-amber-400 rounded-full ring-2 ring-slate-900"></span>
        </button>

        {/* Active Role Tag */}
        <div className="flex items-center gap-2 px-3 py-1.5 bg-slate-800/90 rounded-xl border border-slate-700/80">
          <Shield className="w-4 h-4 text-amber-400" />
          <span className="text-xs font-bold text-slate-200">
            {authState.user?.role.replace('_', ' ')}
          </span>
        </div>
      </div>
    </header>
  );
};
