import React, { useEffect, useState } from 'react';
import { Settings, Shield, Save, AlertTriangle } from 'lucide-react';
import { adminService } from '../services/adminService';
import { GlobalSystemConfig } from '../types';
import { useNotification } from '../context/NotificationContext';

export const AdminSettings: React.FC = () => {
  const { showToast } = useNotification();
  const [config, setConfig] = useState<GlobalSystemConfig | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const fetchConfig = async () => {
      const cfg = await adminService.getConfig();
      setConfig(cfg);
    };
    fetchConfig();
  }, []);

  const handleSave = async () => {
    if (!config) return;
    setSaving(true);
    try {
      await adminService.updateConfig(config);
      showToast('System Configurations Saved', 'Global policy parameters successfully updated.', 'success');
    } catch (err) {
      showToast('Error', 'Failed to save system settings', 'error');
    } finally {
      setSaving(false);
    }
  };

  if (!config) {
    return <div className="p-12 text-center text-slate-400 font-mono text-sm">Loading system configuration...</div>;
  }

  return (
    <div className="space-y-6 pb-12 max-w-4xl">
      {/* Header */}
      <div>
        <div className="flex items-center gap-2">
          <span className="px-2.5 py-1 bg-amber-500/20 text-amber-400 text-xs font-bold rounded-full border border-amber-500/30 font-mono">
            Platform Parameters
          </span>
          <span className="text-xs text-slate-400 font-mono">Global Rule Engine</span>
        </div>
        <h1 className="text-2xl font-extrabold text-white mt-1">Global Ad Server Settings</h1>
        <p className="text-sm text-slate-400">
          Configure baseline auction CPM floors, policy auto-approval rules, offline payment verification policies, and maintenance mode.
        </p>
      </div>

      {/* Settings Form Cards */}
      <div className="space-y-6">
        {/* Governance & Policy Rules */}
        <div className="glass-panel p-6 rounded-2xl border border-slate-800 space-y-5">
          <h3 className="text-base font-bold text-white flex items-center gap-2">
            <Shield className="w-5 h-5 text-amber-400" />
            Ad Moderation & Verification Policies
          </h3>

          <div className="space-y-4">
            <div className="flex items-center justify-between p-4 rounded-xl bg-slate-950/80 border border-slate-800">
              <div>
                <span className="text-sm font-bold text-slate-200 block">Require Manual Utr Verification</span>
                <span className="text-xs text-slate-400">
                  Force manual admin verification for all offline NEFT, Cheque, and UPI scanner invoice payments.
                </span>
              </div>
              <input
                type="checkbox"
                checked={config.requireManualUtrVerification}
                onChange={(e) => setConfig({ ...config, requireManualUtrVerification: e.target.checked })}
                className="w-5 h-5 rounded border-slate-700 bg-slate-900 text-amber-500 focus:ring-amber-500"
              />
            </div>

            <div className="flex items-center justify-between p-4 rounded-xl bg-slate-950/80 border border-slate-800">
              <div>
                <span className="text-sm font-bold text-slate-200 block font-mono">Automatic Creative Approval</span>
                <span className="text-xs text-slate-400">
                  Bypass manual QA moderation for verified Tier-1 enterprise advertiser submissions.
                </span>
              </div>
              <input
                type="checkbox"
                checked={config.autoApprovalEnabled}
                onChange={(e) => setConfig({ ...config, autoApprovalEnabled: e.target.checked })}
                className="w-5 h-5 rounded border-slate-700 bg-slate-900 text-amber-500 focus:ring-amber-500"
              />
            </div>
          </div>
        </div>

        {/* Financial & Floor Price Controls */}
        <div className="glass-panel p-6 rounded-2xl border border-slate-800 space-y-5">
          <h3 className="text-base font-bold text-white flex items-center gap-2">
            <Settings className="w-5 h-5 text-emerald-400" />
            Financial & CPM Floor Rules
          </h3>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="text-xs font-bold text-slate-300 block mb-1 font-mono">Minimum CPM Floor ($)</label>
              <input
                type="number"
                step="0.10"
                value={config.minCpmFloor}
                onChange={(e) => setConfig({ ...config, minCpmFloor: parseFloat(e.target.value) || 0 })}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-xs text-white font-mono focus:outline-none focus:border-emerald-500"
              />
              <span className="text-[10px] text-slate-400 mt-1 block">Minimum bid floor accepted by RTB nodes.</span>
            </div>

            <div>
              <label className="text-xs font-bold text-slate-300 block mb-1 font-mono">Max Daily Budget Per User ($)</label>
              <input
                type="number"
                value={config.maxDailyBudgetPerUser}
                onChange={(e) => setConfig({ ...config, maxDailyBudgetPerUser: parseInt(e.target.value) || 0 })}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-xs text-white font-mono focus:outline-none focus:border-emerald-500"
              />
              <span className="text-[10px] text-slate-400 mt-1 block">Upper budget cap before requiring manual review.</span>
            </div>
          </div>
        </div>

        {/* Global Maintenance Mode */}
        <div className="glass-panel p-6 rounded-2xl border border-rose-500/30 bg-rose-950/10 space-y-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <AlertTriangle className="w-6 h-6 text-rose-400" />
              <div>
                <h4 className="text-sm font-bold text-white">Emergency Maintenance Mode</h4>
                <p className="text-xs text-slate-400">
                  Temporarily pause new campaign submissions and freeze non-critical node processing.
                </p>
              </div>
            </div>
            <button
              onClick={() => setConfig({ ...config, maintenanceMode: !config.maintenanceMode })}
              className={`px-4 py-2 rounded-xl text-xs font-extrabold transition-colors ${
                config.maintenanceMode
                  ? 'bg-rose-500 text-white shadow-lg shadow-rose-500/30'
                  : 'bg-slate-800 text-slate-300 hover:bg-slate-700'
              }`}
            >
              {config.maintenanceMode ? 'Maintenance ACTIVE' : 'Enable Maintenance'}
            </button>
          </div>
        </div>

        {/* Save Button */}
        <div className="flex items-center justify-end gap-3 pt-4">
          <button
            onClick={handleSave}
            disabled={saving}
            className="px-6 py-3 rounded-xl bg-amber-500 hover:bg-amber-400 text-slate-950 font-extrabold text-xs shadow-xl shadow-amber-500/20 transition-all flex items-center gap-2"
          >
            <Save className="w-4 h-4" />
            {saving ? 'Saving Config...' : 'Save Global System Settings'}
          </button>
        </div>
      </div>
    </div>
  );
};
