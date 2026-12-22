import React, { useState, useEffect } from 'react';
import {
  CheckCircle2,
  XCircle,
  Clock,
  Calendar,
  Zap,
  Search,
  Eye,
  Building2,
  Mail,
  AlertTriangle,
  FileCheck,
  ExternalLink,
  RotateCcw,
  Wallet,
  Building,
  QrCode,
  FileCheck2
} from 'lucide-react';
import { AdCreative, ScheduleType, ApprovalStatus, Invoice } from '../types';
import { creativeService } from '../services/creativeService';
import { paymentService } from '../services/paymentService';
import { useNotification } from '../context/NotificationContext';

export const AdApprovalManager: React.FC = () => {
  const [activeGovernanceTab, setActiveGovernanceTab] = useState<'ADS' | 'PAYMENTS'>('ADS');
  
  // Ad approvals state
  const [creatives, setCreatives] = useState<AdCreative[]>([]);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState<ApprovalStatus | 'ALL'>('ALL');
  const [scheduleFilter, setScheduleFilter] = useState<ScheduleType | 'ALL'>('ALL');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedAdvertiser, setSelectedAdvertiser] = useState<string>('ALL');

  // Payment approvals state
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [paymentStatusFilter, setPaymentStatusFilter] = useState<string>('ALL');

  // Modal inspection state
  const [inspectCreative, setInspectCreative] = useState<AdCreative | null>(null);

  const { showToast } = useNotification();

  const loadData = async () => {
    setLoading(true);
    try {
      const [creativesData, invoicesData] = await Promise.all([
        creativeService.getCreatives(),
        paymentService.getInvoices()
      ]);
      setCreatives(creativesData);
      setInvoices(invoicesData);
    } catch (err) {
      console.error('Failed to load queue', err);
      showToast('Error', 'Failed to load governance queue', 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  // Filter calculations
  const filteredCreatives = creatives.filter((c) => {
    const matchesStatus = statusFilter === 'ALL' || c.status === statusFilter;
    const matchesSchedule = scheduleFilter === 'ALL' || c.scheduleType === scheduleFilter;
    const matchesSearch =
      c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      (c.advertiserName && c.advertiserName.toLowerCase().includes(searchQuery.toLowerCase())) ||
      c.id.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesAdv = selectedAdvertiser === 'ALL' || c.advertiserName === selectedAdvertiser;
    return matchesStatus && matchesSchedule && matchesSearch && matchesAdv;
  });

  // Unique advertisers for filter dropdown
  const advertisers = Array.from(new Set(creatives.map((c) => c.advertiserName).filter(Boolean)));

  // KPI Metrics
  const pendingCount = creatives.filter((c) => c.status === 'PENDING').length;
  const approvedCount = creatives.filter((c) => c.status === 'APPROVED').length;
  const rejectedCount = creatives.filter((c) => c.status === 'REJECTED').length;
  const dailyRunCount = creatives.filter((c) => c.scheduleType === 'DAILY_RUN').length;
  const specificPeriodCount = creatives.filter((c) => c.scheduleType === 'SPECIFIC_PERIOD').length;

  const pendingPaymentsCount = invoices.filter((i) => i.status === 'Pending Admin Verification').length;

  return (
    <div className="space-y-6 pb-12">
      {/* Page Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="px-2.5 py-1 bg-amber-100 text-amber-800 text-xs font-bold rounded-full border border-amber-300">
              Advertiser Approval Tracker
            </span>
            <span className="text-xs text-secondary font-mono">Last refreshed: Just now</span>
          </div>
          <h1 className="text-2xl font-black text-on-surface tracking-tight mt-1">
            Ad & Payment Submission Approvals Status
          </h1>
          <p className="text-xs text-secondary">
            Track your submitted ad run schedules (Daily Run vs Specific Period) and monitor Administrator verification status for offline payments (NEFT, Scanner UPI, Cheque).
          </p>
        </div>

        <div className="flex items-center gap-3">
          <button
            onClick={loadData}
            className="flex items-center gap-2 bg-surface-container-low border border-outline-variant px-3 py-2 rounded-xl text-xs font-bold text-secondary hover:text-on-surface transition-colors cursor-pointer"
          >
            <RotateCcw className="w-3.5 h-3.5" />
            Refresh Queue
          </button>
        </div>
      </div>

      {/* Main Governance Switcher Tabs (Ad Approvals vs Payment Approvals) */}
      <div className="flex items-center gap-3 border-b border-outline-variant pb-2">
        <button
          onClick={() => setActiveGovernanceTab('ADS')}
          className={`px-4 py-2.5 rounded-xl text-xs font-bold transition-all flex items-center gap-2 cursor-pointer ${
            activeGovernanceTab === 'ADS'
              ? 'bg-primary text-white shadow-sm'
              : 'bg-surface-container-low border border-outline-variant text-secondary hover:text-on-surface'
          }`}
        >
          <FileCheck className="w-4 h-4" />
          <span>Ad Creatives Queue ({pendingCount} Pending)</span>
        </button>

        <button
          onClick={() => setActiveGovernanceTab('PAYMENTS')}
          className={`px-4 py-2.5 rounded-xl text-xs font-bold transition-all flex items-center gap-2 cursor-pointer ${
            activeGovernanceTab === 'PAYMENTS'
              ? 'bg-emerald-600 text-white shadow-sm'
              : 'bg-surface-container-low border border-outline-variant text-secondary hover:text-on-surface'
          }`}
        >
          <Wallet className="w-4 h-4" />
          <span>Payment Verifications ({pendingPaymentsCount} Pending NEFT/UPI/Cheque)</span>
        </button>
      </div>

      {/* PAYMENTS GOVERNANCE VIEW */}
      {activeGovernanceTab === 'PAYMENTS' && (
        <div className="space-y-6 animate-in fade-in">
          {/* Payment Status Filter Bar */}
          <div className="bg-surface-container-low border border-outline-variant rounded-2xl p-4 flex flex-col sm:flex-row items-center justify-between gap-4">
            <div className="flex items-center gap-2 overflow-x-auto w-full sm:w-auto">
              {(['ALL', 'Pending Admin Verification', 'Paid', 'Rejected'] as const).map((st) => (
                <button
                  key={st}
                  onClick={() => setPaymentStatusFilter(st)}
                  className={`px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer ${
                    paymentStatusFilter === st
                      ? st === 'Pending Admin Verification'
                        ? 'bg-amber-600 text-white shadow-sm'
                        : st === 'Paid'
                        ? 'bg-emerald-600 text-white shadow-sm'
                        : st === 'Rejected'
                        ? 'bg-rose-600 text-white shadow-sm'
                        : 'bg-primary text-white shadow-sm'
                      : 'bg-surface-container-high text-secondary hover:text-on-surface'
                  }`}
                >
                  {st === 'ALL' && 'All Payments'}
                  {st === 'Pending Admin Verification' && `Pending Admin Verification (${pendingPaymentsCount})`}
                  {st === 'Paid' && 'Verified & Paid'}
                  {st === 'Rejected' && 'Rejected'}
                </button>
              ))}
            </div>

            <div className="text-xs font-mono font-bold text-emerald-800 bg-emerald-50 px-3 py-1.5 rounded-xl border border-emerald-200">
              Total Offline Pending: ₹{invoices.filter((i) => i.status === 'Pending Admin Verification').reduce((sum, i) => sum + i.amount, 0).toLocaleString()}
            </div>
          </div>

          {/* Payment Verification Cards Grid */}
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {invoices
              .filter((inv) => {
                if (paymentStatusFilter === 'ALL') return true;
                return inv.status === paymentStatusFilter;
              })
              .map((inv) => {
                const cat = inv.paymentMethodCategory;
                const isPending = inv.status === 'Pending Admin Verification';

                return (
                  <div
                    key={inv.id}
                    className="bg-white rounded-2xl border border-outline-variant p-5 shadow-xs hover:shadow-md transition-all flex flex-col justify-between space-y-4"
                  >
                    <div className="space-y-3">
                      {/* Top Header */}
                      <div className="flex items-start justify-between">
                        <div>
                          <span className="text-[10px] font-mono text-secondary block font-bold">{inv.invoiceNumber}</span>
                          <h4 className="font-bold text-sm text-on-surface truncate">{inv.advertiserName || 'Nike Global'}</h4>
                        </div>
                        {isPending ? (
                          <span className="px-2.5 py-1 bg-amber-500 text-white text-[10px] font-black rounded-full animate-pulse flex items-center gap-1">
                            <Clock className="w-3 h-3" /> PENDING VERIFICATION
                          </span>
                        ) : inv.status === 'Paid' ? (
                          <span className="px-2.5 py-1 bg-emerald-600 text-white text-[10px] font-black rounded-full flex items-center gap-1">
                            <CheckCircle2 className="w-3 h-3" /> VERIFIED
                          </span>
                        ) : (
                          <span className="px-2.5 py-1 bg-rose-600 text-white text-[10px] font-black rounded-full flex items-center gap-1">
                            <XCircle className="w-3 h-3" /> REJECTED
                          </span>
                        )}
                      </div>

                      {/* Payment Method Badge & Amount */}
                      <div className="p-3 bg-slate-50 rounded-xl border border-slate-200 space-y-2">
                        <div className="flex items-center justify-between">
                          <span className="text-xs font-bold text-secondary flex items-center gap-1.5 font-sans">
                            {cat === 'NEFT' && <Building className="w-4 h-4 text-blue-600" />}
                            {cat === 'UPI_SCANNER' && <QrCode className="w-4 h-4 text-emerald-600" />}
                            {cat === 'CHEQUE' && <FileCheck2 className="w-4 h-4 text-indigo-600" />}
                            {(!cat || cat === 'CARD') && <Wallet className="w-4 h-4 text-slate-600" />}
                            {inv.paymentMethod}
                          </span>
                        </div>

                        <div className="flex justify-between items-center pt-1 border-t border-slate-200">
                          <span className="text-[11px] text-secondary font-mono">Wallet Top-up Amount:</span>
                          <strong className="text-lg font-black font-mono text-emerald-700">
                            ₹{inv.amount.toLocaleString('en-IN')}
                          </strong>
                        </div>
                      </div>

                      {/* Submitted Proof Details Box */}
                      <div className="p-3 bg-blue-50/60 border border-blue-200 rounded-xl text-xs space-y-1.5 font-mono">
                        <span className="text-[10px] font-bold text-blue-900 uppercase block font-sans">
                          Submitted Reference Proof
                        </span>

                        {inv.paymentDetails?.utrNumber && (
                          <div className="flex justify-between">
                            <span className="text-secondary">NEFT / RTGS UTR #:</span>
                            <strong className="text-blue-900 font-bold">{inv.paymentDetails.utrNumber}</strong>
                          </div>
                        )}

                        {inv.paymentDetails?.upiTxnId && (
                          <div className="flex justify-between">
                            <span className="text-secondary">UPI Txn Ref ID:</span>
                            <strong className="text-emerald-900 font-bold">{inv.paymentDetails.upiTxnId}</strong>
                          </div>
                        )}

                        {inv.paymentDetails?.chequeNumber && (
                          <div className="flex justify-between">
                            <span className="text-secondary">Cheque / DD #:</span>
                            <strong className="text-indigo-900 font-bold">{inv.paymentDetails.chequeNumber}</strong>
                          </div>
                        )}

                        {inv.paymentDetails?.bankName && (
                          <div className="flex justify-between">
                            <span className="text-secondary">Drawn / Remitter Bank:</span>
                            <strong className="text-on-surface">{inv.paymentDetails.bankName}</strong>
                          </div>
                        )}

                        {inv.paymentDetails?.remitterName && (
                          <div className="flex justify-between">
                            <span className="text-secondary">Payer / Remitter Name:</span>
                            <strong className="text-on-surface">{inv.paymentDetails.remitterName}</strong>
                          </div>
                        )}

                        <div className="flex justify-between text-[10px] pt-1 text-slate-500 border-t border-blue-100">
                          <span>Submission Date:</span>
                          <span>{inv.date}</span>
                        </div>
                      </div>

                      {/* Rejection Note if any */}
                      {inv.rejectionNote && (
                        <div className="p-2.5 bg-rose-50 border border-rose-200 rounded-xl text-xs text-rose-800 space-y-1">
                          <span className="font-bold flex items-center gap-1 text-[11px] text-rose-900">
                            <AlertTriangle className="w-3.5 h-3.5" /> Admin Rejection Reason:
                          </span>
                          <p className="text-[11px] leading-tight">{inv.rejectionNote}</p>
                        </div>
                      )}
                    </div>

                    {/* Read-Only Status Controls for Advertiser */}
                    <div className="pt-3 border-t border-slate-100 flex items-center justify-between">
                      <span className="text-[10px] text-secondary font-mono">Submitted: {inv.date}</span>
                      {isPending ? (
                        <span className="text-[11px] font-bold text-amber-700 bg-amber-50 px-3 py-1 rounded-xl border border-amber-200 inline-flex items-center gap-1">
                          <Clock className="w-3.5 h-3.5 text-amber-600" /> Submitted for Admin Verification
                        </span>
                      ) : inv.status === 'Paid' ? (
                        <span className="text-[11px] font-bold text-emerald-700 bg-emerald-50 px-3 py-1 rounded-xl border border-emerald-200 inline-flex items-center gap-1">
                          <CheckCircle2 className="w-3.5 h-3.5 text-emerald-600" /> Admin Verified & Credited
                        </span>
                      ) : (
                        <span className="text-[11px] font-bold text-rose-700 bg-rose-50 px-3 py-1 rounded-xl border border-rose-200 inline-flex items-center gap-1">
                          <XCircle className="w-3.5 h-3.5 text-rose-600" /> Reference Rejected by Admin
                        </span>
                      )}
                    </div>
                  </div>
                );
              })}
          </div>
        </div>
      )}

      {/* AD CREATIVES GOVERNANCE VIEW */}
      {activeGovernanceTab === 'ADS' && (
        <>
          {/* KPI Stats Overview */}
          <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
            <div className="p-4 bg-amber-50/70 border border-amber-200 rounded-2xl flex items-center gap-3">
              <div className="p-3 bg-amber-500 text-white rounded-xl shadow-sm">
                <Clock className="w-5 h-5" />
              </div>
              <div>
                <p className="text-[10px] font-bold text-amber-800 uppercase tracking-wider">Pending Review</p>
                <p className="text-2xl font-black text-amber-900 font-mono">{pendingCount}</p>
              </div>
            </div>

            <div className="p-4 bg-emerald-50/70 border border-emerald-200 rounded-2xl flex items-center gap-3">
              <div className="p-3 bg-emerald-500 text-white rounded-xl shadow-sm">
                <CheckCircle2 className="w-5 h-5" />
              </div>
              <div>
                <p className="text-[10px] font-bold text-emerald-800 uppercase tracking-wider">Approved & Live</p>
                <p className="text-2xl font-black text-emerald-900 font-mono">{approvedCount}</p>
              </div>
            </div>

            <div className="p-4 bg-rose-50/70 border border-rose-200 rounded-2xl flex items-center gap-3">
              <div className="p-3 bg-rose-500 text-white rounded-xl shadow-sm">
                <XCircle className="w-5 h-5" />
              </div>
              <div>
                <p className="text-[10px] font-bold text-rose-800 uppercase tracking-wider">Rejected Ads</p>
                <p className="text-2xl font-black text-rose-900 font-mono">{rejectedCount}</p>
              </div>
            </div>

            <div className="p-4 bg-blue-50/70 border border-blue-200 rounded-2xl flex items-center gap-3">
              <div className="p-3 bg-blue-600 text-white rounded-xl shadow-sm">
                <Zap className="w-5 h-5" />
              </div>
              <div>
                <p className="text-[10px] font-bold text-blue-800 uppercase tracking-wider">Daily Run Ads</p>
                <p className="text-2xl font-black text-blue-900 font-mono">{dailyRunCount}</p>
              </div>
            </div>

            <div className="p-4 bg-indigo-50/70 border border-indigo-200 rounded-2xl flex items-center gap-3">
              <div className="p-3 bg-indigo-600 text-white rounded-xl shadow-sm">
                <Calendar className="w-5 h-5" />
              </div>
              <div>
                <p className="text-[10px] font-bold text-indigo-800 uppercase tracking-wider">Specific Period</p>
                <p className="text-2xl font-black text-indigo-900 font-mono">{specificPeriodCount}</p>
              </div>
            </div>
          </div>

          {/* Filter & Toolbar Controls */}
          <div className="bg-surface-container-low border border-outline-variant rounded-2xl p-4 space-y-4">
            <div className="flex flex-col lg:flex-row items-stretch lg:items-center justify-between gap-4">
              {/* Status Tabs */}
              <div className="flex items-center gap-1.5 overflow-x-auto pb-1 lg:pb-0">
                {(['ALL', 'PENDING', 'APPROVED', 'REJECTED'] as const).map((status) => (
                  <button
                    key={status}
                    onClick={() => setStatusFilter(status)}
                    className={`px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer ${
                      statusFilter === status
                        ? status === 'PENDING'
                          ? 'bg-amber-600 text-white shadow-sm'
                          : status === 'APPROVED'
                          ? 'bg-emerald-600 text-white shadow-sm'
                          : status === 'REJECTED'
                          ? 'bg-rose-600 text-white shadow-sm'
                          : 'bg-primary text-white shadow-sm'
                        : 'bg-surface-container-high text-secondary hover:text-on-surface'
                    }`}
                  >
                    {status === 'ALL' && 'All Submissions'}
                    {status === 'PENDING' && `Pending Approval (${pendingCount})`}
                    {status === 'APPROVED' && `Approved (${approvedCount})`}
                    {status === 'REJECTED' && `Rejected (${rejectedCount})`}
                  </button>
                ))}
              </div>

              {/* Schedule Filter Toggle */}
              <div className="flex items-center gap-2 border border-outline-variant rounded-xl p-1 bg-surface-container-high shrink-0">
                <span className="text-[10px] font-bold text-secondary uppercase px-2">Run Type:</span>
                <button
                  onClick={() => setScheduleFilter('ALL')}
                  className={`px-2.5 py-1 rounded-lg text-xs font-bold transition-colors cursor-pointer ${
                    scheduleFilter === 'ALL' ? 'bg-white text-on-surface shadow-xs' : 'text-secondary hover:text-on-surface'
                  }`}
                >
                  All
                </button>
                <button
                  onClick={() => setScheduleFilter('DAILY_RUN')}
                  className={`px-2.5 py-1 rounded-lg text-xs font-bold transition-colors flex items-center gap-1 cursor-pointer ${
                    scheduleFilter === 'DAILY_RUN' ? 'bg-blue-600 text-white shadow-xs' : 'text-secondary hover:text-on-surface'
                  }`}
                >
                  <Zap className="w-3 h-3" /> Daily Run
                </button>
                <button
                  onClick={() => setScheduleFilter('SPECIFIC_PERIOD')}
                  className={`px-2.5 py-1 rounded-lg text-xs font-bold transition-colors flex items-center gap-1 cursor-pointer ${
                    scheduleFilter === 'SPECIFIC_PERIOD' ? 'bg-indigo-600 text-white shadow-xs' : 'text-secondary hover:text-on-surface'
                  }`}
                >
                  <Calendar className="w-3 h-3" /> Specific Period
                </button>
              </div>
            </div>

            {/* Search & Advertiser Dropdown */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3 pt-2 border-t border-outline-variant/60">
              <div className="relative md:col-span-2">
                <Search className="w-4 h-4 text-secondary absolute left-3.5 top-3" />
                <input
                  type="text"
                  placeholder="Search by ad name, ID, or advertiser..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="w-full bg-surface-container-high border border-outline-variant rounded-xl pl-9 pr-4 py-2 text-xs outline-none focus:border-primary"
                />
              </div>

              <div className="relative">
                <select
                  value={selectedAdvertiser}
                  onChange={(e) => setSelectedAdvertiser(e.target.value)}
                  className="w-full bg-surface-container-high border border-outline-variant rounded-xl px-3 py-2 text-xs font-bold outline-none cursor-pointer"
                >
                  <option value="ALL">Filter by Advertiser (All)</option>
                  {advertisers.map((adv) => (
                    <option key={adv} value={adv}>
                      {adv}
                    </option>
                  ))}
                </select>
              </div>
            </div>
          </div>

          {/* Main Grid View of Submissions */}
          {loading ? (
            <div className="p-12 text-center bg-surface-container-low rounded-2xl border border-outline-variant">
              <div className="inline-block animate-spin text-primary mb-2">⌛</div>
              <p className="text-xs text-secondary font-mono">Loading submitted ads queue...</p>
            </div>
          ) : filteredCreatives.length === 0 ? (
            <div className="p-12 text-center bg-surface-container-low rounded-2xl border border-outline-variant space-y-2">
              <FileCheck className="w-10 h-10 text-secondary opacity-50 mx-auto" />
              <h3 className="text-sm font-bold text-on-surface">No Submitted Ads Found</h3>
              <p className="text-xs text-secondary">No ad submissions match your current filters.</p>
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {filteredCreatives.map((creative) => {
                const isDaily = creative.scheduleType === 'DAILY_RUN';
                return (
                  <div
                    key={creative.id}
                    className="bg-surface-container-low border border-outline-variant rounded-2xl overflow-hidden shadow-xs hover:shadow-md transition-all flex flex-col justify-between"
                  >
                    {/* Visual Preview Banner & Badges */}
                    <div className="relative h-44 bg-slate-900 overflow-hidden group">
                      <img
                        src={creative.imageUrl}
                        alt={creative.name}
                        className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300 opacity-90"
                      />
                      <div className="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-transparent to-black/30" />

                      {/* Top Status Badge */}
                      <div className="absolute top-3 left-3 flex items-center gap-2">
                        {creative.status === 'PENDING' && (
                          <span className="px-2.5 py-1 bg-amber-500 text-white text-[10px] font-black rounded-full shadow-sm flex items-center gap-1 animate-pulse">
                            <Clock className="w-3 h-3" /> PENDING APPROVAL
                          </span>
                        )}
                        {creative.status === 'APPROVED' && (
                          <span className="px-2.5 py-1 bg-emerald-500 text-white text-[10px] font-black rounded-full shadow-sm flex items-center gap-1">
                            <CheckCircle2 className="w-3 h-3" /> APPROVED & LIVE
                          </span>
                        )}
                        {creative.status === 'REJECTED' && (
                          <span className="px-2.5 py-1 bg-rose-500 text-white text-[10px] font-black rounded-full shadow-sm flex items-center gap-1">
                            <XCircle className="w-3 h-3" /> REJECTED
                          </span>
                        )}
                      </div>

                      {/* Top Right Schedule Badge */}
                      <div className="absolute top-3 right-3">
                        {isDaily ? (
                          <span className="px-2.5 py-1 bg-blue-600/90 backdrop-blur-md text-white text-[10px] font-bold rounded-xl flex items-center gap-1 border border-blue-400/30">
                            <Zap className="w-3 h-3 text-amber-300 fill-amber-300" /> Daily Run
                          </span>
                        ) : (
                          <span className="px-2.5 py-1 bg-indigo-600/90 backdrop-blur-md text-white text-[10px] font-bold rounded-xl flex items-center gap-1 border border-indigo-400/30">
                            <Calendar className="w-3 h-3 text-indigo-200" /> Specific Period
                          </span>
                        )}
                      </div>

                      {/* Quick Format Pill */}
                      <div className="absolute bottom-3 left-3 text-[10px] font-bold font-mono text-white/90 bg-black/60 px-2 py-0.5 rounded-lg border border-white/10">
                        {creative.format} • {creative.dimensions}
                      </div>
                    </div>

                    {/* Body Content & Run Schedule details */}
                    <div className="p-5 space-y-4 flex-1">
                      <div>
                        <h3 className="font-bold text-sm text-on-surface line-clamp-1">{creative.name}</h3>
                        <div className="flex items-center gap-2 mt-1 text-xs text-secondary">
                          <Building2 className="w-3.5 h-3.5 text-primary shrink-0" />
                          <span className="truncate font-semibold text-on-surface/90">
                            {creative.advertiserName || 'Nike Global Media'}
                          </span>
                        </div>
                      </div>

                      {/* Schedule Details Box */}
                      <div className="p-3 bg-slate-50 rounded-xl border border-slate-200 text-xs space-y-2">
                        <div className="flex justify-between items-center text-[11px]">
                          <span className="text-secondary font-bold uppercase tracking-wider">Schedule Type</span>
                          <span className="font-mono font-bold text-on-surface">
                            {isDaily ? 'Daily Continuous Run' : 'Fixed Flight Period'}
                          </span>
                        </div>

                        {isDaily ? (
                          <div className="flex justify-between items-center text-xs">
                            <span className="text-secondary">Daily Active Hours:</span>
                            <span className="font-mono font-bold text-blue-700">
                              {creative.dailyRunHours || '24/7 Continuous'}
                            </span>
                          </div>
                        ) : (
                          <div className="flex justify-between items-center text-xs">
                            <span className="text-secondary">Flight Dates:</span>
                            <span className="font-mono font-bold text-indigo-700">
                              {creative.startDate || 'Immediate'} → {creative.endDate || 'TBD'}
                            </span>
                          </div>
                        )}

                        <div className="flex justify-between items-center text-xs pt-1 border-t border-slate-200">
                          <span className="text-secondary">Target Ad Volume:</span>
                          <span className="font-mono font-black text-amber-700 bg-amber-50 px-2 py-0.5 rounded border border-amber-200">
                            {(creative.adQuantity || 10000).toLocaleString()} Ads ({creative.planName || '10,000 Ads Plan'})
                          </span>
                        </div>

                        <div className="flex justify-between items-center text-xs">
                          <span className="text-secondary">Daily Spend Limit:</span>
                          <span className="font-mono font-black text-emerald-700">
                            ₹{(creative.dailyBudget || 1000).toLocaleString()} / day
                          </span>
                        </div>

                        {creative.totalBudget && (
                          <div className="flex justify-between items-center text-xs">
                            <span className="text-secondary">Total Flight Budget:</span>
                            <span className="font-mono font-black text-indigo-900">
                              ₹{creative.totalBudget.toLocaleString()} total
                            </span>
                          </div>
                        )}
                      </div>

                      {/* Submission date & Rejection reason if any */}
                      {creative.rejectionReason && (
                        <div className="p-2.5 bg-rose-50 border border-rose-200 rounded-xl text-xs text-rose-800 space-y-1">
                          <span className="font-bold flex items-center gap-1 text-[11px] text-rose-900">
                            <AlertTriangle className="w-3.5 h-3.5" /> Rejection Note:
                          </span>
                          <p className="text-[11px] leading-tight">{creative.rejectionReason}</p>
                        </div>
                      )}

                      <div className="text-[10px] text-secondary font-mono flex items-center justify-between pt-1">
                        <span>Submitted: {creative.submissionDate || '2026-08-03'}</span>
                        <span>ID: {creative.id}</span>
                      </div>
                    </div>

                    {/* Footer Action Buttons */}
                    <div className="p-4 bg-surface-container-high border-t border-outline-variant flex items-center justify-between gap-2">
                      <button
                        onClick={() => setInspectCreative(creative)}
                        className="w-full py-2 bg-surface-container-low border border-outline-variant hover:bg-slate-100 text-on-surface text-xs font-bold rounded-xl flex items-center justify-center gap-1 transition-colors cursor-pointer"
                      >
                        <Eye className="w-3.5 h-3.5 text-primary" /> Inspect Submission Specs & Reach
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </>
      )}

      {/* Ad Inspection & Decision Modal */}
      {inspectCreative && (
        <div className="fixed inset-0 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4 z-50 animate-in fade-in">
          <div className="bg-surface-container-low border border-outline-variant rounded-2xl w-full max-w-2xl overflow-hidden shadow-2xl space-y-0">
            {/* Modal Header */}
            <div className="p-5 bg-slate-900 text-white flex items-center justify-between border-b border-slate-800">
              <div className="flex items-center gap-2">
                <FileCheck className="w-5 h-5 text-amber-400" />
                <h3 className="font-bold text-base">Ad Submission Review Matrix</h3>
              </div>
              <button
                onClick={() => setInspectCreative(null)}
                className="text-slate-400 hover:text-white p-1 rounded-lg transition-colors cursor-pointer"
              >
                ✕
              </button>
            </div>

            {/* Modal Content */}
            <div className="p-6 space-y-6 max-h-[75vh] overflow-y-auto">
              <div className="flex flex-col sm:flex-row gap-5">
                <div className="w-full sm:w-1/2 aspect-video bg-slate-950 rounded-xl overflow-hidden border border-slate-800 relative">
                  <img
                    src={inspectCreative.imageUrl}
                    alt={inspectCreative.name}
                    className="w-full h-full object-cover"
                  />
                  <div className="absolute bottom-2 left-2 bg-black/70 text-white text-[10px] font-mono px-2 py-0.5 rounded">
                    {inspectCreative.format}
                  </div>
                </div>

                <div className="w-full sm:w-1/2 space-y-3">
                  <div>
                    <h4 className="font-bold text-base text-on-surface">{inspectCreative.name}</h4>
                    <p className="text-xs text-secondary font-mono">ID: {inspectCreative.id}</p>
                  </div>

                  <div className="space-y-1.5 text-xs">
                    <div className="flex items-center gap-2 text-secondary">
                      <Building2 className="w-4 h-4 text-primary" />
                      <strong className="text-on-surface">{inspectCreative.advertiserName || 'Nike Global'}</strong>
                    </div>
                    <div className="flex items-center gap-2 text-secondary">
                      <Mail className="w-4 h-4 text-primary" />
                      <span>{inspectCreative.advertiserEmail || 'ads@nike.com'}</span>
                    </div>
                    {inspectCreative.destinationUrl && (
                      <div className="flex items-center gap-2 text-primary">
                        <ExternalLink className="w-4 h-4" />
                        <a
                          href={inspectCreative.destinationUrl}
                          target="_blank"
                          rel="noreferrer"
                          className="hover:underline truncate"
                        >
                          {inspectCreative.destinationUrl}
                        </a>
                      </div>
                    )}
                  </div>
                </div>
              </div>

              {/* Run Schedule Specifications */}
              <div className="p-4 bg-blue-50/70 border border-blue-200 rounded-xl space-y-3">
                <h5 className="text-xs font-bold text-blue-900 uppercase tracking-wider flex items-center gap-1.5">
                  {inspectCreative.scheduleType === 'DAILY_RUN' ? (
                    <>
                      <Zap className="w-4 h-4 text-blue-600" /> Daily Run Schedule Specification
                    </>
                  ) : (
                    <>
                      <Calendar className="w-4 h-4 text-indigo-600" /> Fixed Period Flight Specification
                    </>
                  )}
                </h5>

                <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 text-xs font-mono">
                  <div className="p-2.5 bg-white rounded-lg border border-blue-100">
                    <span className="text-secondary block text-[10px]">SCHEDULE MODE</span>
                    <strong className="text-on-surface">
                      {inspectCreative.scheduleType === 'DAILY_RUN' ? 'Daily Continuous' : 'Specific Period'}
                    </strong>
                  </div>
                  <div className="p-2.5 bg-white rounded-lg border border-blue-100">
                    <span className="text-secondary block text-[10px]">DAILY BUDGET</span>
                    <strong className="text-emerald-700">
                      ₹{(inspectCreative.dailyBudget || 1000).toLocaleString()}/day
                    </strong>
                  </div>
                  <div className="p-2.5 bg-white rounded-lg border border-blue-100">
                    <span className="text-secondary block text-[10px]">FLIGHT DATES</span>
                    <strong className="text-indigo-700">
                      {inspectCreative.scheduleType === 'DAILY_RUN'
                        ? inspectCreative.dailyRunHours || '24/7 Hours'
                        : `${inspectCreative.startDate} → ${inspectCreative.endDate || 'Open'}`}
                    </strong>
                  </div>
                </div>
              </div>

            </div>

            {/* Modal Actions */}
            <div className="p-4 bg-surface-container-high border-t border-outline-variant flex items-center justify-between">
              <span className="text-[11px] font-mono text-secondary">
                Status: {inspectCreative.status === 'PENDING' ? 'Pending Admin Flighting Review' : inspectCreative.status === 'APPROVED' ? 'Approved & Live' : 'Rejected / Needs Revision'}
              </span>
              <button
                onClick={() => setInspectCreative(null)}
                className="px-6 py-2 bg-primary text-white rounded-xl text-xs font-bold hover:bg-primary-container shadow-sm cursor-pointer"
              >
                Close Window
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
