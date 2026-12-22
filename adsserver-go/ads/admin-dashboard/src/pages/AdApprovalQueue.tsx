import React, { useEffect, useState } from 'react';
import {
  CheckCircle2,
  XCircle,
  Clock,
  Search,
  Eye,
  AlertTriangle,
  ShieldAlert,
  X
} from 'lucide-react';
import { adminService } from '../services/adminService';
import { AdCreative, ApprovalStatus, ScheduleType } from '../types';
import { useNotification } from '../context/NotificationContext';
import { useAdminAuth } from '../context/AdminAuthContext';

export const AdApprovalQueue: React.FC = () => {
  const { authState } = useAdminAuth();
  const { showToast } = useNotification();

  const [creatives, setCreatives] = useState<AdCreative[]>([]);
  const [loading, setLoading] = useState(true);

  // Filters
  const [statusFilter, setStatusFilter] = useState<ApprovalStatus | 'ALL'>('PENDING');
  const [formatFilter, setFormatFilter] = useState<string>('ALL');
  const [scheduleFilter, setScheduleFilter] = useState<ScheduleType | 'ALL'>('ALL');
  const [searchQuery, setSearchQuery] = useState('');

  // Modal inspection state
  const [inspectCreative, setInspectCreative] = useState<AdCreative | null>(null);

  // Rejection modal state
  const [rejectingCreative, setRejectingCreative] = useState<AdCreative | null>(null);
  const [rejectionReasonInput, setRejectionReasonInput] = useState('');

  const loadData = async () => {
    setLoading(true);
    try {
      const data = await adminService.getCreatives();
      setCreatives(data);
    } catch (err) {
      console.error(err);
      showToast('Error', 'Failed to load ad queue', 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleApprove = async (id: string, name: string) => {
    try {
      await adminService.updateCreativeStatus(
        id,
        'APPROVED',
        undefined,
        authState.user?.name,
        authState.user?.role
      );
      showToast('Ad Approved', `Creative "${name}" has been approved and moved to active delivery.`, 'success');
      loadData();
      if (inspectCreative?.id === id) setInspectCreative(null);
    } catch (err) {
      showToast('Action Failed', 'Could not approve creative', 'error');
    }
  };

  const handleOpenRejectModal = (creative: AdCreative) => {
    setRejectingCreative(creative);
    setRejectionReasonInput('Violates Ad Quality Guidelines: Missing mandatory regulatory disclosures.');
  };

  const handleConfirmReject = async () => {
    if (!rejectingCreative) return;
    try {
      await adminService.updateCreativeStatus(
        rejectingCreative.id,
        'REJECTED',
        rejectionReasonInput,
        authState.user?.name,
        authState.user?.role
      );
      showToast('Ad Rejected', `Creative "${rejectingCreative.name}" has been rejected.`, 'warning');
      setRejectingCreative(null);
      setRejectionReasonInput('');
      loadData();
      if (inspectCreative?.id === rejectingCreative.id) setInspectCreative(null);
    } catch (err) {
      showToast('Action Failed', 'Could not reject creative', 'error');
    }
  };

  // Filter calculations
  const filteredCreatives = creatives.filter((c) => {
    const matchesStatus = statusFilter === 'ALL' || c.status === statusFilter;
    const matchesFormat = formatFilter === 'ALL' || c.format === formatFilter;
    const matchesSchedule = scheduleFilter === 'ALL' || c.scheduleType === scheduleFilter;
    const matchesSearch =
      c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.advertiserName.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.id.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesStatus && matchesFormat && matchesSchedule && matchesSearch;
  });

  const pendingCount = creatives.filter((c) => c.status === 'PENDING').length;
  const approvedCount = creatives.filter((c) => c.status === 'APPROVED').length;
  const rejectedCount = creatives.filter((c) => c.status === 'REJECTED').length;

  return (
    <div className="space-y-6 pb-12">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="px-2.5 py-1 bg-amber-500/20 text-amber-400 text-xs font-bold rounded-full border border-amber-500/30 font-mono">
              Ad Moderation Queue
            </span>
            <span className="text-xs text-slate-400 font-mono">Real-time Policy QA</span>
          </div>
          <h1 className="text-2xl font-extrabold text-white mt-1">Ad Creative Approval Manager</h1>
          <p className="text-sm text-slate-400">
            Review creative submissions, verify daily run schedules, inspect image specs, and issue policy decisions.
          </p>
        </div>

        {/* Quick KPI Badges */}
        <div className="flex items-center gap-3">
          <div className="px-3.5 py-2 bg-amber-500/10 border border-amber-500/20 rounded-xl text-center">
            <span className="text-xs text-amber-400 font-bold block uppercase tracking-wider">Pending</span>
            <span className="text-lg font-black text-amber-400 font-mono">{pendingCount}</span>
          </div>
          <div className="px-3.5 py-2 bg-emerald-500/10 border border-emerald-500/20 rounded-xl text-center">
            <span className="text-xs text-emerald-400 font-bold block uppercase tracking-wider">Approved</span>
            <span className="text-lg font-black text-emerald-400 font-mono">{approvedCount}</span>
          </div>
          <div className="px-3.5 py-2 bg-rose-500/10 border border-rose-500/20 rounded-xl text-center">
            <span className="text-xs text-rose-400 font-bold block uppercase tracking-wider">Rejected</span>
            <span className="text-lg font-black text-rose-400 font-mono">{rejectedCount}</span>
          </div>
        </div>
      </div>

      {/* Filter Controls Bar */}
      <div className="glass-panel p-4 rounded-2xl border border-slate-800 flex flex-col md:flex-row md:items-center justify-between gap-4">
        {/* Search Input */}
        <div className="relative flex-1">
          <Search className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search by Creative Name, Advertiser, ID..."
            className="w-full bg-slate-950/80 border border-slate-800 rounded-xl pl-10 pr-4 py-2 text-xs text-slate-200 focus:outline-none focus:border-amber-500/50"
          />
        </div>

        {/* Dropdown Filters */}
        <div className="flex flex-wrap items-center gap-3">
          {/* Status Filter */}
          <div className="flex items-center gap-2">
            <span className="text-xs text-slate-400 font-medium">Status:</span>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value as any)}
              className="bg-slate-900 border border-slate-700 rounded-xl px-3 py-1.5 text-xs text-slate-200 font-semibold focus:outline-none focus:border-amber-500"
            >
              <option value="ALL">All Statuses ({creatives.length})</option>
              <option value="PENDING">Pending Moderation ({pendingCount})</option>
              <option value="APPROVED">Approved ({approvedCount})</option>
              <option value="REJECTED">Rejected ({rejectedCount})</option>
            </select>
          </div>

          {/* Format Filter */}
          <div className="flex items-center gap-2">
            <span className="text-xs text-slate-400 font-medium">Format:</span>
            <select
              value={formatFilter}
              onChange={(e) => setFormatFilter(e.target.value)}
              className="bg-slate-900 border border-slate-700 rounded-xl px-3 py-1.5 text-xs text-slate-200 font-semibold focus:outline-none focus:border-amber-500"
            >
              <option value="ALL">All Formats</option>
              <option value="Display Banner">Display Banner</option>
              <option value="Video Pre-roll">Video Pre-roll</option>
              <option value="HTML5 Rich Media">HTML5 Rich Media</option>
              <option value="Native Card">Native Card</option>
            </select>
          </div>

          {/* Schedule Filter */}
          <div className="flex items-center gap-2">
            <span className="text-xs text-slate-400 font-medium">Schedule:</span>
            <select
              value={scheduleFilter}
              onChange={(e) => setScheduleFilter(e.target.value as any)}
              className="bg-slate-900 border border-slate-700 rounded-xl px-3 py-1.5 text-xs text-slate-200 font-semibold focus:outline-none focus:border-amber-500"
            >
              <option value="ALL">All Schedules</option>
              <option value="DAILY_RUN">Daily Run Hours</option>
              <option value="SPECIFIC_PERIOD">Specific Date Period</option>
            </select>
          </div>
        </div>
      </div>

      {/* Creatives Queue Table / Grid */}
      <div className="glass-panel rounded-2xl border border-slate-800 overflow-hidden">
        {loading ? (
          <div className="p-12 text-center text-slate-400 font-mono text-sm">Loading creative moderation queue...</div>
        ) : filteredCreatives.length === 0 ? (
          <div className="p-12 text-center text-slate-400 text-sm">No creatives match the selected filters.</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs text-slate-300">
              <thead className="bg-slate-900/90 text-slate-400 uppercase font-mono font-bold text-[11px] border-b border-slate-800">
                <tr>
                  <th className="py-3.5 px-4">Creative & Preview</th>
                  <th className="py-3.5 px-4">Advertiser</th>
                  <th className="py-3.5 px-4">Schedule & Hours</th>
                  <th className="py-3.5 px-4">Daily Budget</th>
                  <th className="py-3.5 px-4">Compliance Flags</th>
                  <th className="py-3.5 px-4">Status</th>
                  <th className="py-3.5 px-4 text-right">Moderation Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/80 font-sans">
                {filteredCreatives.map((creative) => (
                  <tr key={creative.id} className="hover:bg-slate-900/50 transition-colors">
                    {/* Creative info */}
                    <td className="py-3.5 px-4">
                      <div className="flex items-center gap-3">
                        <img
                          src={creative.imageUrl}
                          alt={creative.name}
                          className="w-12 h-12 rounded-lg object-cover border border-slate-700 bg-slate-950 shrink-0 cursor-pointer hover:scale-105 transition-transform"
                          onClick={() => setInspectCreative(creative)}
                        />
                        <div>
                          <span className="font-bold text-slate-100 block text-sm">{creative.name}</span>
                          <div className="flex items-center gap-2 mt-1">
                            <span className="px-2 py-0.5 text-[10px] font-mono font-bold rounded bg-slate-800 text-slate-300 border border-slate-700">
                              {creative.format}
                            </span>
                            <span className="text-[10px] text-slate-400 font-mono">{creative.dimensions}</span>
                          </div>
                        </div>
                      </div>
                    </td>

                    {/* Advertiser */}
                    <td className="py-3.5 px-4">
                      <span className="font-bold text-slate-200 block">{creative.advertiserName}</span>
                      <span className="text-[11px] text-slate-400 truncate block">{creative.advertiserEmail}</span>
                    </td>

                    {/* Schedule */}
                    <td className="py-3.5 px-4 font-mono text-[11px]">
                      <div className="flex items-center gap-1.5 text-slate-200 font-bold">
                        <Clock className="w-3.5 h-3.5 text-amber-400" />
                        <span>{creative.dailyRunHours || creative.scheduleType}</span>
                      </div>
                      <span className="text-slate-400 block mt-0.5 text-[10px]">
                        {creative.startDate} to {creative.endDate || 'Ongoing'}
                      </span>
                    </td>

                    {/* Budget */}
                    <td className="py-3.5 px-4 font-mono">
                      <span className="font-bold text-white text-sm block">${creative.dailyBudget}/day</span>
                      <span className="text-[10px] text-slate-400">Total: ${creative.totalBudget}</span>
                    </td>

                    {/* Compliance flags */}
                    <td className="py-3.5 px-4">
                      {creative.complianceFlags && creative.complianceFlags.length > 0 ? (
                        <div className="space-y-1">
                          {creative.complianceFlags.map((flag, idx) => (
                            <span
                              key={idx}
                              className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-bold bg-amber-500/10 text-amber-400 border border-amber-500/20"
                            >
                              <AlertTriangle className="w-3 h-3" />
                              {flag}
                            </span>
                          ))}
                        </div>
                      ) : (
                        <span className="text-slate-500 text-[11px]">Clean</span>
                      )}
                    </td>

                    {/* Status */}
                    <td className="py-3.5 px-4">
                      <span
                        className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-bold font-mono border ${
                          creative.status === 'APPROVED'
                            ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                            : creative.status === 'REJECTED'
                            ? 'bg-rose-500/10 text-rose-400 border-rose-500/30'
                            : 'bg-amber-500/10 text-amber-400 border-amber-500/30'
                        }`}
                      >
                        {creative.status === 'APPROVED' && <CheckCircle2 className="w-3.5 h-3.5" />}
                        {creative.status === 'REJECTED' && <XCircle className="w-3.5 h-3.5" />}
                        {creative.status === 'PENDING' && <Clock className="w-3.5 h-3.5 animate-spin" />}
                        {creative.status}
                      </span>
                    </td>

                    {/* Actions */}
                    <td className="py-3.5 px-4 text-right">
                      <div className="flex items-center justify-end gap-2">
                        <button
                          onClick={() => setInspectCreative(creative)}
                          className="p-1.5 rounded-lg bg-slate-800 text-slate-300 hover:text-white hover:bg-slate-700 transition-colors"
                          title="Inspect Details"
                        >
                          <Eye className="w-4 h-4" />
                        </button>
                        {creative.status !== 'APPROVED' && (
                          <button
                            onClick={() => handleApprove(creative.id, creative.name)}
                            className="px-3 py-1.5 rounded-lg bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 font-bold transition-colors"
                          >
                            Approve
                          </button>
                        )}
                        {creative.status !== 'REJECTED' && (
                          <button
                            onClick={() => handleOpenRejectModal(creative)}
                            className="px-3 py-1.5 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 border border-rose-500/30 font-bold transition-colors"
                          >
                            Reject
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Inspect Modal */}
      {inspectCreative && (
        <div className="fixed inset-0 z-50 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl max-w-2xl w-full p-6 space-y-6 shadow-2xl relative">
            <button
              onClick={() => setInspectCreative(null)}
              className="absolute top-4 right-4 text-slate-400 hover:text-white"
            >
              <X className="w-5 h-5" />
            </button>

            <div className="flex items-center gap-3">
              <span className="px-2.5 py-1 rounded bg-amber-500/10 text-amber-400 font-mono font-bold text-xs border border-amber-500/20">
                {inspectCreative.id}
              </span>
              <h3 className="text-lg font-bold text-white">{inspectCreative.name}</h3>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              {/* Creative Preview */}
              <div className="space-y-3">
                <span className="text-xs font-bold text-slate-400 uppercase font-mono">Creative Media Render</span>
                <div className="rounded-xl border border-slate-800 bg-slate-950 p-2 overflow-hidden flex items-center justify-center min-h-[180px]">
                  <img
                    src={inspectCreative.imageUrl}
                    alt={inspectCreative.name}
                    className="max-h-56 rounded object-contain"
                  />
                </div>
                <div className="flex items-center justify-between text-xs font-mono text-slate-400">
                  <span>Format: {inspectCreative.format}</span>
                  <span>Dimensions: {inspectCreative.dimensions}</span>
                </div>
              </div>

              {/* Specification Specs */}
              <div className="space-y-3 text-xs">
                <span className="text-xs font-bold text-slate-400 uppercase font-mono">Campaign Specs & Rules</span>
                <div className="p-4 rounded-xl bg-slate-950 border border-slate-800 space-y-2 font-mono">
                  <div className="flex justify-between">
                    <span className="text-slate-400">Advertiser:</span>
                    <span className="text-slate-200 font-bold">{inspectCreative.advertiserName}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-slate-400">Schedule Type:</span>
                    <span className="text-amber-400 font-bold">{inspectCreative.scheduleType}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-slate-400">Daily Hours:</span>
                    <span className="text-slate-200">{inspectCreative.dailyRunHours || '24/7'}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-slate-400">Daily Budget:</span>
                    <span className="text-emerald-400 font-bold">${inspectCreative.dailyBudget}/day</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-slate-400">Destination URL:</span>
                    <a
                      href={inspectCreative.destinationUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="text-sky-400 hover:underline truncate max-w-[150px]"
                    >
                      {inspectCreative.destinationUrl}
                    </a>
                  </div>
                </div>

                {inspectCreative.rejectionReason && (
                  <div className="p-3 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-300">
                    <strong className="block text-[11px] uppercase font-mono">Rejection Note:</strong>
                    <p className="mt-1">{inspectCreative.rejectionReason}</p>
                  </div>
                )}
              </div>
            </div>

            <div className="flex items-center justify-end gap-3 pt-4 border-t border-slate-800">
              <button
                onClick={() => setInspectCreative(null)}
                className="px-4 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-bold hover:bg-slate-700"
              >
                Close
              </button>
              {inspectCreative.status !== 'APPROVED' && (
                <button
                  onClick={() => handleApprove(inspectCreative.id, inspectCreative.name)}
                  className="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold"
                >
                  Approve Creative
                </button>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Reject Reason Modal */}
      {rejectingCreative && (
        <div className="fixed inset-0 z-50 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl max-w-md w-full p-6 space-y-4 shadow-2xl">
            <h3 className="text-lg font-bold text-white flex items-center gap-2">
              <ShieldAlert className="w-5 h-5 text-rose-400" />
              Reject Creative Submission
            </h3>
            <p className="text-xs text-slate-400">
              Provide a clear compliance or quality reason for rejecting <strong>{rejectingCreative.name}</strong>.
            </p>

            <textarea
              rows={4}
              value={rejectionReasonInput}
              onChange={(e) => setRejectionReasonInput(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl p-3 text-xs text-slate-200 focus:outline-none focus:border-rose-500"
              placeholder="Enter rejection reason or policy citation..."
            />

            <div className="flex items-center justify-end gap-3 pt-2">
              <button
                onClick={() => setRejectingCreative(null)}
                className="px-4 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-bold hover:bg-slate-700"
              >
                Cancel
              </button>
              <button
                onClick={handleConfirmReject}
                className="px-4 py-2 rounded-xl bg-rose-500 hover:bg-rose-400 text-white text-xs font-bold"
              >
                Confirm Rejection
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
