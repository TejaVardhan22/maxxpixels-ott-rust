import React from 'react';
import { Link } from 'react-router-dom';
import { Database, Home, ArrowLeft } from 'lucide-react';

export const NotFound: React.FC = () => {
  return (
    <div className="min-h-screen bg-background flex flex-col justify-center items-center p-6 text-center">
      <div className="space-y-6 max-w-md">
        <div className="w-16 h-16 bg-primary/10 text-primary rounded-3xl flex items-center justify-center mx-auto">
          <Database className="w-8 h-8 fill-current" />
        </div>
        <div className="space-y-2">
          <h1 className="text-6xl font-extrabold text-primary font-mono">404</h1>
          <h2 className="text-2xl font-extrabold text-on-surface">Page Not Found</h2>
          <p className="text-xs text-secondary leading-relaxed">
            The requested MaxAds telemetry console route or dashboard view does not exist.
          </p>
        </div>
        <div className="flex justify-center gap-3 pt-2">
          <Link
            to="/dashboard"
            className="bg-primary text-white text-xs font-bold px-6 py-3 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center gap-2"
          >
            <Home className="w-4 h-4" /> Go to Dashboard
          </Link>
          <Link
            to="/"
            className="bg-slate-100 text-secondary text-xs font-bold px-5 py-3 rounded-xl hover:bg-slate-200 transition-colors flex items-center gap-2"
          >
            <ArrowLeft className="w-4 h-4" /> Portal Home
          </Link>
        </div>
      </div>
    </div>
  );
};
