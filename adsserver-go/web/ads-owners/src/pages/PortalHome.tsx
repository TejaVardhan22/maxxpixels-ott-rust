import React from 'react';
import { Link } from 'react-router-dom';
import { Shield, Sparkles, ArrowRight, LayoutDashboard, Activity, Database, Key } from 'lucide-react';
import { useAuth } from '../context/AuthContext';

export const PortalHome: React.FC = () => {
  const { isAuthenticated, user } = useAuth();

  return (
    <div className="min-h-screen bg-background text-on-surface flex flex-col justify-between p-6 md:p-12">
      {/* Top Brand Bar */}
      <header className="flex items-center justify-between max-w-7xl mx-auto w-full">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 bg-primary rounded-2xl flex items-center justify-center text-white shadow-md">
            <Database className="w-5 h-5 fill-current" />
          </div>
          <div>
            <h1 className="font-extrabold text-lg text-on-surface">MaxAds</h1>
            <p className="text-[10px] text-secondary font-mono uppercase tracking-widest">Enterprise Platform</p>
          </div>
        </div>

        <div className="flex items-center gap-4">
          {isAuthenticated ? (
            <Link
              to="/dashboard"
              className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center gap-2"
            >
              Go to Console <ArrowRight className="w-4 h-4" />
            </Link>
          ) : (
            <div className="flex items-center gap-3">
              <Link
                to="/login"
                className="text-xs font-bold text-secondary hover:text-on-surface px-4 py-2 rounded-xl transition-colors"
              >
                Sign In
              </Link>
              <Link
                to="/signup"
                className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-md"
              >
                Get Started
              </Link>
            </div>
          )}
        </div>
      </header>

      {/* Hero Content */}
      <main className="max-w-4xl mx-auto text-center space-y-8 my-auto py-12">
        <div className="inline-flex items-center gap-2 px-4 py-1.5 bg-blue-50 text-primary border border-primary/20 rounded-full text-xs font-bold font-mono shadow-sm">
          <Sparkles className="w-4 h-4" /> Next-Gen Kinetic Programmatic Ad Serving
        </div>

        <h1 className="text-4xl md:text-6xl font-extrabold text-on-surface tracking-tight leading-tight">
          Enterprise Programmatic Ad Server & <span className="text-primary">RTB Telemetry Engine</span>
        </h1>

        <p className="text-base md:text-lg text-secondary max-w-2xl mx-auto leading-relaxed">
          Manage real-time bidding campaigns, high-density RTB auction logs, AI creative optimizations, and audience segments with sub-5ms SLA latency.
        </p>

        {/* Feature Cards Grid */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-6 text-left pt-6">
          <div className="p-6 bg-white rounded-2xl border border-outline-variant shadow-sm space-y-2">
            <Activity className="w-8 h-8 text-primary" />
            <h3 className="font-bold text-sm text-on-surface">Kinetic RTB Telemetry</h3>
            <p className="text-xs text-secondary leading-relaxed">Real-time auction streaming with p99 SLA latency under 3.84ms.</p>
          </div>

          <div className="p-6 bg-white rounded-2xl border border-outline-variant shadow-sm space-y-2">
            <LayoutDashboard className="w-8 h-8 text-indigo-600" />
            <h3 className="font-bold text-sm text-on-surface">Guided Campaign Creator</h3>
            <p className="text-xs text-secondary leading-relaxed">Zod-validated multi-step workflow with daily budget reach estimator.</p>
          </div>

          <div className="p-6 bg-white rounded-2xl border border-outline-variant shadow-sm space-y-2">
            <Shield className="w-8 h-8 text-emerald-600" />
            <h3 className="font-bold text-sm text-on-surface">Enterprise Compliance</h3>
            <p className="text-xs text-secondary leading-relaxed">Strict role-based access control, API keys, and audit logging.</p>
          </div>
        </div>

        {/* Action Button */}
        <div className="pt-4">
          <Link
            to={isAuthenticated ? "/dashboard" : "/login"}
            className="inline-flex items-center gap-2 bg-primary text-white font-bold text-sm px-8 py-3.5 rounded-2xl hover:bg-primary-container transition-all shadow-lg hover:shadow-xl"
          >
            {isAuthenticated ? `Welcome back, ${user?.organization}` : 'Launch MaxAds Console'}
            <ArrowRight className="w-4 h-4" />
          </Link>
        </div>
      </main>

      {/* Footer */}
      <footer className="max-w-7xl mx-auto w-full pt-8 border-t border-outline-variant flex flex-col sm:flex-row items-center justify-between text-xs text-secondary gap-4">
        <p>© 2026 MaxAds Enterprise Inc. All rights reserved.</p>
        <div className="flex items-center gap-6 font-semibold">
          <span className="flex items-center gap-1"><Key className="w-3.5 h-3.5" /> API Gateway: v1.4.2</span>
          <span>System Status: <strong className="text-emerald-600">Operational</strong></span>
        </div>
      </footer>
    </div>
  );
};
