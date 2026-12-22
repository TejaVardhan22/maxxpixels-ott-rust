import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ShieldCheck, Lock, Mail, ArrowRight } from 'lucide-react';
import { useAdminAuth } from '../context/AdminAuthContext';
import { AdminRole } from '../types';

export const AdminLogin: React.FC = () => {
  const { login, switchRole } = useAdminAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    await login(email);
    setLoading(false);
    navigate('/admin');
  };

  const handleQuickPreset = async (role: AdminRole, presetEmail: string) => {
    setLoading(true);
    await login(presetEmail);
    switchRole(role);
    setLoading(false);
    navigate('/admin');
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex items-center justify-center p-4 relative overflow-hidden">
      {/* Background glow graphics */}
      <div className="absolute -top-40 -left-40 w-96 h-96 bg-amber-500/10 rounded-full blur-3xl pointer-events-none"></div>
      <div className="absolute -bottom-40 -right-40 w-96 h-96 bg-emerald-500/10 rounded-full blur-3xl pointer-events-none"></div>

      <div className="max-w-md w-full glass-panel p-8 rounded-3xl border border-slate-800 space-y-8 shadow-2xl relative z-10">
        {/* Brand header */}
        <div className="text-center space-y-2">
          <div className="w-14 h-14 rounded-2xl bg-gradient-to-tr from-amber-500 to-emerald-500 flex items-center justify-center shadow-xl shadow-amber-500/20 mx-auto">
            <ShieldCheck className="w-8 h-8 text-slate-950 stroke-[2.5]" />
          </div>
          <h1 className="text-2xl font-extrabold text-white tracking-tight">Stitch Ad Server</h1>
          <span className="px-3 py-1 rounded-full bg-amber-500/10 text-amber-400 border border-amber-500/20 text-xs font-bold font-mono inline-block">
            ADMIN & GOVERNANCE PORTAL
          </span>
        </div>

        {/* Login form */}
        <form onSubmit={handleLogin} className="space-y-4">
          <div>
            <label className="text-xs font-bold text-slate-300 block mb-1 font-mono">ADMIN WORK EMAIL</label>
            <div className="relative">
              <Mail className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl pl-10 pr-4 py-2.5 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>
          </div>

          <div>
            <label className="text-xs font-bold text-slate-300 block mb-1 font-mono">SECURE PASSWORD</label>
            <div className="relative">
              <Lock className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="password"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl pl-10 pr-4 py-2.5 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full py-3 rounded-xl bg-amber-500 hover:bg-amber-400 text-slate-950 font-extrabold text-xs shadow-lg shadow-amber-500/20 transition-all flex items-center justify-center gap-2 mt-2"
          >
            {loading ? 'Authenticating...' : 'Sign In to Admin Portal'}
            <ArrowRight className="w-4 h-4" />
          </button>
        </form>

        {/* Quick Role Presets for Demo */}
        <div className="pt-4 border-t border-slate-800 space-y-3">
          <span className="text-[10px] uppercase font-bold tracking-wider text-slate-500 font-mono block text-center">
            Or Sign In With Demo Role Presets
          </span>
          <div className="grid grid-cols-2 gap-2">
            <button
              onClick={() => handleQuickPreset('SUPER_ADMIN', 'alex.vance@stitch-adserver.io')}
              className="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-left text-xs transition-colors"
            >
              <span className="font-bold text-amber-400 block text-[11px]">👑 Super Admin</span>
              <span className="text-[10px] text-slate-500 block truncate">Full System Controls</span>
            </button>

            <button
              onClick={() => handleQuickPreset('MODERATOR', 'qa.moderator@stitch-adserver.io')}
              className="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-left text-xs transition-colors"
            >
              <span className="font-bold text-amber-400 block text-[11px]">🔍 QA Moderator</span>
              <span className="text-[10px] text-slate-500 block truncate">Ad Queue Moderation</span>
            </button>

            <button
              onClick={() => handleQuickPreset('FINANCE_AUDITOR', 'finance@stitch-adserver.io')}
              className="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-left text-xs transition-colors"
            >
              <span className="font-bold text-emerald-400 block text-[11px]">💳 Finance Auditor</span>
              <span className="text-[10px] text-slate-500 block truncate">Bank UTR Verification</span>
            </button>

            <button
              onClick={() => handleQuickPreset('OPS_MANAGER', 'ops.manager@stitch-adserver.io')}
              className="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-left text-xs transition-colors"
            >
              <span className="font-bold text-indigo-400 block text-[11px]">⚡ Infrastructure</span>
              <span className="text-[10px] text-slate-500 block truncate">Telemetry & Clusters</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
