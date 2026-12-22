import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  FileCheck2,
  Receipt,
  Users,
  Activity,
  ArrowUpRight,
  ShieldCheck,
  CheckCircle2,
  ChevronRight
} from 'lucide-react';
import { adminService } from '../services/adminService';
import { AdCreative, InvoicePayment, TenantAccount, SystemNodeMetric, AuditLogEntry } from '../types';
import { useAdminAuth } from '../context/AdminAuthContext';

export const AdminDashboard: React.FC = () => {
  const { authState } = useAdminAuth();
  const [creatives, setCreatives] = useState<AdCreative[]>([]);
  const [invoices, setInvoices] = useState<InvoicePayment[]>([]);
  const [tenants, setTenants] = useState<TenantAccount[]>([]);
  const [nodes, setNodes] = useState<SystemNodeMetric[]>([]);
  const [logs, setLogs] = useState<AuditLogEntry[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const loadAllData = async () => {
      setLoading(true);
      const [cData, iData, tData, nData, lData] = await Promise.all([
        adminService.getCreatives(),
        adminService.getInvoices(),
        adminService.getTenants(),
        adminService.getNodeMetrics(),
        adminService.getAuditLogs()
      ]);
      setCreatives(cData);
      setInvoices(iData);
      setTenants(tData);
      setNodes(nData);
      setLogs(lData);
      setLoading(false);
    };
    loadAllData();
  }, []);

  const pendingAds = creatives.filter((c) => c.status === 'PENDING');
  const pendingPayments = invoices.filter((i) => i.status === 'Pending Admin Verification');
  const totalVerifiedRevenue = invoices
    .filter((i) => i.status === 'Paid')
    .reduce((sum, i) => sum + i.amount, 0);
  const pendingRevenueVerification = pendingPayments.reduce((sum, i) => sum + i.amount, 0);

  const healthyNodesCount = nodes.filter((n) => n.status === 'HEALTHY').length;

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64 text-slate-400 font-mono text-sm">
        <Activity className="w-5 h-5 animate-spin text-amber-400 mr-2" />
        Loading Governance Portal telemetry...
      </div>
    );
  }

  return (
    <div className="space-y-8 pb-10">
      {/* Welcome & Role Banner */}
      <div className="relative overflow-hidden rounded-2xl bg-gradient-to-r from-slate-900 via-slate-900 to-amber-950/40 p-6 md:p-8 border border-slate-800 shadow-2xl">
        <div className="absolute right-0 top-0 translate-x-8 -translate-y-8 w-64 h-64 bg-amber-500/10 rounded-full blur-3xl pointer-events-none"></div>
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-6 relative z-10">
          <div>
            <div className="flex items-center gap-2 mb-2">
              <span className="px-2.5 py-0.5 rounded-full bg-amber-500/20 text-amber-400 border border-amber-500/30 text-xs font-bold font-mono">
                {authState.user?.role.replace('_', ' ')}
              </span>
              <span className="text-xs text-slate-400 font-mono">System Time: {new Date().toLocaleTimeString()}</span>
            </div>
            <h1 className="text-2xl md:text-3xl font-extrabold text-white tracking-tight">
              Welcome back, {authState.user?.name}
            </h1>
            <p className="text-sm text-slate-400 mt-1 max-w-xl">
              Stitch Ad Server governance controls, active moderation queues, and telemetry overview.
            </p>
          </div>
          <div className="flex items-center gap-3">
            <Link
              to="/admin/ad-approvals"
              className="px-4 py-2.5 bg-amber-500 hover:bg-amber-400 text-slate-950 font-bold text-xs rounded-xl shadow-lg shadow-amber-500/20 transition-all flex items-center gap-2"
            >
              <FileCheck2 className="w-4 h-4" />
              Review Ads ({pendingAds.length})
            </Link>
            <Link
              to="/admin/payment-verification"
              className="px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-200 font-bold text-xs rounded-xl border border-slate-700 transition-all flex items-center gap-2"
            >
              <Receipt className="w-4 h-4 text-emerald-400" />
              Verify Payments ({pendingPayments.length})
            </Link>
          </div>
        </div>
      </div>

      {/* KPI Cards Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* Card 1: Pending Ads Queue */}
        <div className="glass-panel p-5 rounded-2xl border border-slate-800 hover:border-amber-500/40 transition-all group">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold text-slate-400 uppercase tracking-wider">Pending Ads Queue</span>
            <div className="p-2 rounded-xl bg-amber-500/10 text-amber-400 border border-amber-500/20">
              <FileCheck2 className="w-5 h-5" />
            </div>
          </div>
          <div className="mt-4 flex items-baseline justify-between">
            <span className="text-3xl font-black text-white font-mono">{pendingAds.length}</span>
            <span className="text-xs text-amber-400 font-medium flex items-center">
              Requires Moderation
            </span>
          </div>
          <div className="mt-4 pt-3 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
            <span>Total Submitted: {creatives.length}</span>
            <Link to="/admin/ad-approvals" className="text-amber-400 hover:underline flex items-center gap-1 font-semibold">
              Manage <ChevronRight className="w-3 h-3" />
            </Link>
          </div>
        </div>

        {/* Card 2: Offline Payment Verifications */}
        <div className="glass-panel p-5 rounded-2xl border border-slate-800 hover:border-emerald-500/40 transition-all group">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold text-slate-400 uppercase tracking-wider">Pending UTR Payments</span>
            <div className="p-2 rounded-xl bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
              <Receipt className="w-5 h-5" />
            </div>
          </div>
          <div className="mt-4 flex items-baseline justify-between">
            <span className="text-3xl font-black text-white font-mono">{pendingPayments.length}</span>
            <span className="text-xs text-emerald-400 font-medium font-mono">
              ${pendingRevenueVerification.toLocaleString('en-US', { minimumFractionDigits: 0 })}
            </span>
          </div>
          <div className="mt-4 pt-3 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
            <span>NEFT / Cheque / UPI</span>
            <Link to="/admin/payment-verification" className="text-emerald-400 hover:underline flex items-center gap-1 font-semibold">
              Verify <ChevronRight className="w-3 h-3" />
            </Link>
          </div>
        </div>

        {/* Card 3: Active Tenants */}
        <div className="glass-panel p-5 rounded-2xl border border-slate-800 hover:border-sky-500/40 transition-all group">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold text-slate-400 uppercase tracking-wider">Managed Advertisers</span>
            <div className="p-2 rounded-xl bg-sky-500/10 text-sky-400 border border-sky-500/20">
              <Users className="w-5 h-5" />
            </div>
          </div>
          <div className="mt-4 flex items-baseline justify-between">
            <span className="text-3xl font-black text-white font-mono">{tenants.length}</span>
            <span className="text-xs text-sky-400 font-medium">
              {tenants.filter((t) => t.status === 'Active').length} Active Accounts
            </span>
          </div>
          <div className="mt-4 pt-3 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
            <span>Verified Spend: ${totalVerifiedRevenue.toLocaleString()}</span>
            <Link to="/admin/advertisers" className="text-sky-400 hover:underline flex items-center gap-1 font-semibold">
              View Tenants <ChevronRight className="w-3 h-3" />
            </Link>
          </div>
        </div>

        {/* Card 4: RTB Node Telemetry */}
        <div className="glass-panel p-5 rounded-2xl border border-slate-800 hover:border-indigo-500/40 transition-all group">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold text-slate-400 uppercase tracking-wider">Auction Node Health</span>
            <div className="p-2 rounded-xl bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">
              <Activity className="w-5 h-5" />
            </div>
          </div>
          <div className="mt-4 flex items-baseline justify-between">
            <span className="text-3xl font-black text-white font-mono">
              {healthyNodesCount}/{nodes.length}
            </span>
            <span className="text-xs text-indigo-400 font-mono">Avg Latency 24ms</span>
          </div>
          <div className="mt-4 pt-3 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
            <span>QPS: 55,050 req/s</span>
            <Link to="/admin/telemetry" className="text-indigo-400 hover:underline flex items-center gap-1 font-semibold">
              Nodes <ChevronRight className="w-3 h-3" />
            </Link>
          </div>
        </div>
      </div>

      {/* Main Governance Sections Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Left 2 Columns: Actionable Queues */}
        <div className="lg:col-span-2 space-y-6">
          {/* Pending Creative Approvals List */}
          <div className="glass-panel rounded-2xl border border-slate-800 p-6">
            <div className="flex items-center justify-between mb-5">
              <div>
                <h3 className="text-base font-bold text-white flex items-center gap-2">
                  <FileCheck2 className="w-5 h-5 text-amber-400" />
                  Pending Ad Moderation Queue
                </h3>
                <p className="text-xs text-slate-400 mt-0.5">Creatives requiring manual policy compliance review</p>
              </div>
              <Link
                to="/admin/ad-approvals"
                className="text-xs font-bold text-amber-400 hover:underline flex items-center gap-1"
              >
                View Full Queue ({pendingAds.length}) <ArrowUpRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="space-y-3">
              {pendingAds.slice(0, 3).map((ad) => (
                <div
                  key={ad.id}
                  className="p-4 rounded-xl bg-slate-900/80 border border-slate-800 flex items-center justify-between gap-4 hover:border-slate-700 transition-all"
                >
                  <div className="flex items-center gap-4 min-w-0">
                    <img
                      src={ad.imageUrl}
                      alt={ad.name}
                      className="w-14 h-14 rounded-lg object-cover border border-slate-700 shrink-0"
                    />
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <span className="font-bold text-sm text-slate-100 truncate">{ad.name}</span>
                        <span className="px-2 py-0.5 text-[10px] font-mono font-bold rounded bg-slate-800 text-slate-300 border border-slate-700">
                          {ad.format}
                        </span>
                      </div>
                      <p className="text-xs text-slate-400 mt-1 truncate">
                        Advertiser: <strong className="text-slate-200">{ad.advertiserName}</strong> • Submitted {ad.submissionDate}
                      </p>
                      <div className="flex items-center gap-3 text-[11px] text-slate-400 font-mono mt-1.5">
                        <span>Budget: ${ad.dailyBudget}/day</span>
                        <span>•</span>
                        <span>Schedule: {ad.dailyRunHours || ad.scheduleType}</span>
                      </div>
                    </div>
                  </div>

                  <Link
                    to="/admin/ad-approvals"
                    className="px-3 py-1.5 rounded-lg bg-amber-500/10 hover:bg-amber-500/20 text-amber-400 border border-amber-500/30 text-xs font-bold shrink-0 transition-colors"
                  >
                    Moderate
                  </Link>
                </div>
              ))}
              {pendingAds.length === 0 && (
                <div className="p-8 text-center border border-dashed border-slate-800 rounded-xl text-slate-400 text-sm">
                  <CheckCircle2 className="w-8 h-8 text-emerald-400 mx-auto mb-2 opacity-80" />
                  All ad creatives are up-to-date! No pending items in moderation.
                </div>
              )}
            </div>
          </div>

          {/* Pending Payment Verifications List */}
          <div className="glass-panel rounded-2xl border border-slate-800 p-6">
            <div className="flex items-center justify-between mb-5">
              <div>
                <h3 className="text-base font-bold text-white flex items-center gap-2">
                  <Receipt className="w-5 h-5 text-emerald-400" />
                  Pending Offline Payment Verification (UTR / Cheque)
                </h3>
                <p className="text-xs text-slate-400 mt-0.5">Validate bank reference UTRs and approve advertiser invoices</p>
              </div>
              <Link
                to="/admin/payment-verification"
                className="text-xs font-bold text-emerald-400 hover:underline flex items-center gap-1"
              >
                Verification Queue ({pendingPayments.length}) <ArrowUpRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="space-y-3">
              {pendingPayments.slice(0, 3).map((inv) => (
                <div
                  key={inv.id}
                  className="p-4 rounded-xl bg-slate-900/80 border border-slate-800 flex items-center justify-between gap-4 hover:border-slate-700 transition-all"
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-bold text-sm text-slate-100">{inv.invoiceNumber}</span>
                      <span className="px-2 py-0.5 text-[10px] font-mono font-bold rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                        {inv.paymentMethodCategory}
                      </span>
                    </div>
                    <p className="text-xs text-slate-400 mt-1">
                      Advertiser: <strong className="text-slate-200">{inv.advertiserName}</strong> • {inv.description}
                    </p>
                    <div className="flex items-center gap-3 text-[11px] text-slate-400 font-mono mt-1.5">
                      <span>UTR/Ref: {inv.paymentDetails.utrNumber || inv.paymentDetails.chequeNumber || inv.paymentDetails.upiTxnId}</span>
                      <span>•</span>
                      <span>Bank: {inv.paymentDetails.bankName || 'Direct UPI'}</span>
                    </div>
                  </div>

                  <div className="text-right shrink-0">
                    <span className="text-base font-black text-white font-mono block">
                      ${inv.amount.toLocaleString()}
                    </span>
                    <Link
                      to="/admin/payment-verification"
                      className="mt-1.5 inline-block px-3 py-1 rounded-lg bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 text-xs font-bold transition-colors"
                    >
                      Verify Deposit
                    </Link>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Right 1 Column: System Telemetry & Recent Audit Activity */}
        <div className="space-y-6">
          {/* Node Health Quick Card */}
          <div className="glass-panel rounded-2xl border border-slate-800 p-6">
            <h3 className="text-base font-bold text-white mb-4 flex items-center gap-2">
              <Activity className="w-5 h-5 text-indigo-400" />
              Node Infrastructure Telemetry
            </h3>
            <div className="space-y-3">
              {nodes.map((n) => (
                <div
                  key={n.id}
                  className="p-3 rounded-xl bg-slate-900/60 border border-slate-800 flex items-center justify-between text-xs"
                >
                  <div>
                    <span className="font-bold text-slate-200 block">{n.nodeName}</span>
                    <span className="text-[10px] text-slate-400 font-mono">{n.region}</span>
                  </div>
                  <div className="text-right">
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold font-mono ${
                        n.status === 'HEALTHY'
                          ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20'
                          : 'bg-rose-500/10 text-rose-400 border border-rose-500/20'
                      }`}
                    >
                      {n.status}
                    </span>
                    <span className="text-[11px] text-slate-400 font-mono block mt-1">
                      {n.latencyMs}ms latency
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Recent Audit Log */}
          <div className="glass-panel rounded-2xl border border-slate-800 p-6">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-base font-bold text-white flex items-center gap-2">
                <ShieldCheck className="w-5 h-5 text-amber-400" />
                Live Audit Stream
              </h3>
              <Link to="/admin/audit-logs" className="text-xs text-amber-400 hover:underline font-semibold">
                View All
              </Link>
            </div>
            <div className="space-y-3">
              {logs.slice(0, 4).map((log) => (
                <div key={log.id} className="p-3 rounded-xl bg-slate-900/50 border border-slate-800 text-xs">
                  <div className="flex items-center justify-between">
                    <span className="font-bold text-slate-200">{log.action}</span>
                    <span className="text-[10px] text-slate-500 font-mono">{log.timestamp.split(' ')[1]}</span>
                  </div>
                  <p className="text-[11px] text-slate-400 mt-1 line-clamp-2">{log.details}</p>
                  <span className="text-[10px] text-slate-500 font-mono block mt-1">By {log.actorName}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
