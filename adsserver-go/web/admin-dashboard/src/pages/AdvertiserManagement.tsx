import React, { useEffect, useState } from 'react';
import {
  Search,
  Mail
} from 'lucide-react';
import { adminService } from '../services/adminService';
import { TenantAccount } from '../types';
import { useNotification } from '../context/NotificationContext';
import { useAdminAuth } from '../context/AdminAuthContext';

export const AdvertiserManagement: React.FC = () => {
  const { authState } = useAdminAuth();
  const { showToast } = useNotification();
  const [tenants, setTenants] = useState<TenantAccount[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');

  const loadTenants = async () => {
    setLoading(true);
    try {
      const data = await adminService.getTenants();
      setTenants(data);
    } catch (err) {
      console.error(err);
      showToast('Error', 'Failed to load tenant accounts', 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadTenants();
  }, []);

  const handleToggleStatus = async (id: string, currentStatus: TenantAccount['status'], name: string) => {
    const newStatus = currentStatus === 'Active' ? 'Suspended' : 'Active';
    try {
      await adminService.updateTenantStatus(id, newStatus, authState.user?.name, authState.user?.role);
      showToast('Tenant Status Updated', `Tenant "${name}" is now ${newStatus}.`, 'info');
      loadTenants();
    } catch (err) {
      showToast('Error', 'Could not update tenant status', 'error');
    }
  };

  const filteredTenants = tenants.filter((t) => {
    const matchesStatus = statusFilter === 'ALL' || t.status === statusFilter;
    const matchesSearch =
      t.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      t.companyName.toLowerCase().includes(searchQuery.toLowerCase()) ||
      t.email.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesStatus && matchesSearch;
  });

  return (
    <div className="space-y-6 pb-12">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="px-2.5 py-1 bg-sky-500/20 text-sky-400 text-xs font-bold rounded-full border border-sky-500/30 font-mono">
              Tenant & Account Administration
            </span>
            <span className="text-xs text-slate-400 font-mono">Multi-Tenant Ad Operations</span>
          </div>
          <h1 className="text-2xl font-extrabold text-white mt-1">Advertiser Organizations</h1>
          <p className="text-sm text-slate-400">
            Manage registered advertisers, monitor total platform spend, credit allocations, and policy compliance tier.
          </p>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="glass-panel p-4 rounded-2xl border border-slate-800 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div className="relative flex-1">
          <Search className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search by Company Name, Contact Email, ID..."
            className="w-full bg-slate-950/80 border border-slate-800 rounded-xl pl-10 pr-4 py-2 text-xs text-slate-200 focus:outline-none focus:border-sky-500/50"
          />
        </div>

        <div className="flex items-center gap-2">
          <span className="text-xs text-slate-400 font-medium">Status:</span>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-xl px-3 py-1.5 text-xs text-slate-200 font-semibold focus:outline-none focus:border-sky-500"
          >
            <option value="ALL">All Statuses ({tenants.length})</option>
            <option value="Active">Active</option>
            <option value="Pending Verification">Pending Verification</option>
            <option value="Suspended">Suspended</option>
          </select>
        </div>
      </div>

      {/* Grid of Tenant Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {loading ? (
          <div className="col-span-2 p-12 text-center text-slate-400 font-mono text-sm">Loading tenants...</div>
        ) : filteredTenants.length === 0 ? (
          <div className="col-span-2 p-12 text-center text-slate-400 text-sm glass-panel rounded-2xl">
            No advertisers found matching criteria.
          </div>
        ) : (
          filteredTenants.map((t) => (
            <div key={t.id} className="glass-panel p-6 rounded-2xl border border-slate-800 space-y-4 hover:border-slate-700 transition-all">
              <div className="flex items-start justify-between">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 font-mono text-[10px] font-bold border border-slate-700">
                      {t.id}
                    </span>
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold font-mono ${
                        t.status === 'Active'
                          ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20'
                          : t.status === 'Suspended'
                          ? 'bg-rose-500/10 text-rose-400 border border-rose-500/20'
                          : 'bg-amber-500/10 text-amber-400 border border-amber-500/20'
                      }`}
                    >
                      {t.status}
                    </span>
                  </div>
                  <h3 className="text-lg font-bold text-white mt-1">{t.name}</h3>
                  <p className="text-xs text-slate-400">{t.companyName}</p>
                </div>

                <button
                  onClick={() => handleToggleStatus(t.id, t.status, t.name)}
                  className={`px-3 py-1.5 rounded-xl text-xs font-bold transition-colors ${
                    t.status === 'Active'
                      ? 'bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 border border-rose-500/30'
                      : 'bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 border border-emerald-500/30'
                  }`}
                >
                  {t.status === 'Active' ? 'Suspend Account' : 'Activate Account'}
                </button>
              </div>

              <div className="grid grid-cols-2 gap-3 p-3 rounded-xl bg-slate-950/80 border border-slate-800 text-xs font-mono">
                <div>
                  <span className="text-slate-500 block text-[10px]">TOTAL PLATFORM SPEND</span>
                  <span className="text-sm font-bold text-emerald-400">${t.totalSpend.toLocaleString()}</span>
                </div>
                <div>
                  <span className="text-slate-500 block text-[10px]">ACTIVE CAMPAIGNS</span>
                  <span className="text-sm font-bold text-slate-200">{t.activeCampaigns} Campaigns</span>
                </div>
                <div>
                  <span className="text-slate-500 block text-[10px]">CREDIT LIMIT</span>
                  <span className="text-sm font-bold text-slate-200">${t.creditLimit.toLocaleString()}</span>
                </div>
                <div>
                  <span className="text-slate-500 block text-[10px]">COMPLIANCE LEVEL</span>
                  <span className="text-xs font-bold text-amber-400">{t.complianceLevel}</span>
                </div>
              </div>

              <div className="flex items-center justify-between text-xs text-slate-400 pt-2 border-t border-slate-800/80">
                <span className="flex items-center gap-1.5">
                  <Mail className="w-3.5 h-3.5 text-slate-500" />
                  {t.email}
                </span>
                <span>Account Manager: <strong className="text-slate-300">{t.accountManager}</strong></span>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
};
