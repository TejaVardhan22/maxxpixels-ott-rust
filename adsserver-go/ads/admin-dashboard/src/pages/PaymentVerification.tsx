import React, { useEffect, useState } from 'react';
import {
  XCircle,
  Search
} from 'lucide-react';
import { adminService } from '../services/adminService';
import { InvoicePayment } from '../types';
import { useNotification } from '../context/NotificationContext';
import { useAdminAuth } from '../context/AdminAuthContext';

export const PaymentVerification: React.FC = () => {
  const { authState } = useAdminAuth();
  const { showToast } = useNotification();

  const [invoices, setInvoices] = useState<InvoicePayment[]>([]);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState<string>('Pending Admin Verification');
  const [searchQuery, setSearchQuery] = useState('');

  // Rejection note modal
  const [rejectingInvoice, setRejectingInvoice] = useState<InvoicePayment | null>(null);
  const [rejectNote, setRejectNote] = useState('');

  const loadInvoices = async () => {
    setLoading(true);
    try {
      const data = await adminService.getInvoices();
      setInvoices(data);
    } catch (err) {
      console.error(err);
      showToast('Error', 'Failed to load payments queue', 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadInvoices();
  }, []);

  const handleVerify = async (inv: InvoicePayment) => {
    try {
      await adminService.verifyPayment(
        inv.id,
        'Paid',
        'UTR verified against treasury statement.',
        authState.user?.name,
        authState.user?.role
      );
      showToast(
        'Payment Verified',
        `Invoice ${inv.invoiceNumber} ($${inv.amount.toLocaleString()}) approved and credited.`,
        'success'
      );
      loadInvoices();
    } catch (err) {
      showToast('Error', 'Failed to verify payment', 'error');
    }
  };

  const handleOpenRejectModal = (inv: InvoicePayment) => {
    setRejectingInvoice(inv);
    setRejectNote('Bank UTR number unverified on bank portal or deposit failed.');
  };

  const handleConfirmReject = async () => {
    if (!rejectingInvoice) return;
    try {
      await adminService.verifyPayment(
        rejectingInvoice.id,
        'Rejected',
        rejectNote,
        authState.user?.name,
        authState.user?.role
      );
      showToast('Payment Rejected', `Invoice ${rejectingInvoice.invoiceNumber} rejected.`, 'warning');
      setRejectingInvoice(null);
      setRejectNote('');
      loadInvoices();
    } catch (err) {
      showToast('Error', 'Failed to reject payment', 'error');
    }
  };

  const filteredInvoices = invoices.filter((i) => {
    const matchesStatus = statusFilter === 'ALL' || i.status === statusFilter;
    const matchesSearch =
      i.invoiceNumber.toLowerCase().includes(searchQuery.toLowerCase()) ||
      i.advertiserName.toLowerCase().includes(searchQuery.toLowerCase()) ||
      (i.paymentDetails.utrNumber && i.paymentDetails.utrNumber.toLowerCase().includes(searchQuery.toLowerCase()));
    return matchesStatus && matchesSearch;
  });

  const pendingCount = invoices.filter((i) => i.status === 'Pending Admin Verification').length;
  const verifiedCount = invoices.filter((i) => i.status === 'Paid').length;
  const rejectedCount = invoices.filter((i) => i.status === 'Rejected').length;

  return (
    <div className="space-y-6 pb-12">
      {/* Page Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="px-2.5 py-1 bg-emerald-500/20 text-emerald-400 text-xs font-bold rounded-full border border-emerald-500/30 font-mono">
              Financial Treasury Governance
            </span>
            <span className="text-xs text-slate-400 font-mono">Offline Payment Audits</span>
          </div>
          <h1 className="text-2xl font-extrabold text-white mt-1">Bank UTR & Cheque Verification</h1>
          <p className="text-sm text-slate-400">
            Audit offline NEFT, Cheque, and UPI scanner deposits submitted by advertisers to credit ad balances.
          </p>
        </div>

        {/* Quick Counters */}
        <div className="flex items-center gap-3">
          <div className="px-3.5 py-2 bg-emerald-500/10 border border-emerald-500/20 rounded-xl text-center">
            <span className="text-xs text-emerald-400 font-bold block uppercase tracking-wider">Pending UTR</span>
            <span className="text-lg font-black text-emerald-400 font-mono">{pendingCount}</span>
          </div>
          <div className="px-3.5 py-2 bg-sky-500/10 border border-sky-500/20 rounded-xl text-center">
            <span className="text-xs text-sky-400 font-bold block uppercase tracking-wider">Verified Deposits</span>
            <span className="text-lg font-black text-sky-400 font-mono">{verifiedCount}</span>
          </div>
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
            placeholder="Search by Invoice #, Advertiser Name, UTR Number..."
            className="w-full bg-slate-950/80 border border-slate-800 rounded-xl pl-10 pr-4 py-2 text-xs text-slate-200 focus:outline-none focus:border-emerald-500/50"
          />
        </div>

        <div className="flex items-center gap-2">
          <span className="text-xs text-slate-400 font-medium">Filter Status:</span>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-xl px-3 py-1.5 text-xs text-slate-200 font-semibold focus:outline-none focus:border-emerald-500"
          >
            <option value="ALL">All Statuses ({invoices.length})</option>
            <option value="Pending Admin Verification">Pending Verification ({pendingCount})</option>
            <option value="Paid">Verified & Paid ({verifiedCount})</option>
            <option value="Rejected">Rejected ({rejectedCount})</option>
          </select>
        </div>
      </div>

      {/* Payment Verification Cards */}
      <div className="space-y-4">
        {loading ? (
          <div className="p-12 text-center text-slate-400 font-mono text-sm">Loading treasury invoices...</div>
        ) : filteredInvoices.length === 0 ? (
          <div className="p-12 text-center text-slate-400 text-sm glass-panel rounded-2xl border border-slate-800">
            No payments match your filter.
          </div>
        ) : (
          filteredInvoices.map((inv) => (
            <div
              key={inv.id}
              className="glass-panel p-5 rounded-2xl border border-slate-800 hover:border-slate-700 transition-all flex flex-col md:flex-row md:items-center justify-between gap-6"
            >
              <div className="space-y-2 flex-1">
                <div className="flex items-center gap-3">
                  <span className="px-2.5 py-1 rounded bg-slate-800 text-slate-200 font-mono font-extrabold text-xs border border-slate-700">
                    {inv.invoiceNumber}
                  </span>
                  <span className="px-2.5 py-0.5 rounded text-[11px] font-bold font-mono bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                    {inv.paymentMethodCategory}
                  </span>
                  <span
                    className={`px-2.5 py-0.5 rounded text-[11px] font-bold font-mono ${
                      inv.status === 'Paid'
                        ? 'bg-emerald-500/20 text-emerald-400'
                        : inv.status === 'Rejected'
                        ? 'bg-rose-500/20 text-rose-400'
                        : 'bg-amber-500/20 text-amber-400'
                    }`}
                  >
                    {inv.status}
                  </span>
                </div>

                <div className="flex flex-wrap items-center gap-x-6 gap-y-1 text-xs">
                  <span className="text-slate-300 font-bold">
                    Advertiser: <strong className="text-white">{inv.advertiserName}</strong> ({inv.advertiserEmail})
                  </span>
                  <span className="text-slate-400">Description: {inv.description}</span>
                  <span className="text-slate-400 font-mono">Date: {inv.date}</span>
                </div>

                {/* Bank / UTR Reference Details Panel */}
                <div className="p-3 rounded-xl bg-slate-950/80 border border-slate-800/80 text-xs font-mono text-slate-300 flex flex-wrap items-center gap-x-6 gap-y-2">
                  {inv.paymentDetails.utrNumber && (
                    <div>
                      <span className="text-slate-500 block text-[10px]">BANK UTR NUMBER</span>
                      <span className="font-bold text-amber-400">{inv.paymentDetails.utrNumber}</span>
                    </div>
                  )}
                  {inv.paymentDetails.chequeNumber && (
                    <div>
                      <span className="text-slate-500 block text-[10px]">CHEQUE NUMBER</span>
                      <span className="font-bold text-amber-400">{inv.paymentDetails.chequeNumber}</span>
                    </div>
                  )}
                  {inv.paymentDetails.upiTxnId && (
                    <div>
                      <span className="text-slate-500 block text-[10px]">UPI TXN REFERENCE</span>
                      <span className="font-bold text-amber-400">{inv.paymentDetails.upiTxnId}</span>
                    </div>
                  )}
                  {inv.paymentDetails.bankName && (
                    <div>
                      <span className="text-slate-500 block text-[10px]">REMITTING BANK</span>
                      <span className="font-semibold text-slate-200">{inv.paymentDetails.bankName}</span>
                    </div>
                  )}
                  {inv.paymentDetails.remitterName && (
                    <div>
                      <span className="text-slate-500 block text-[10px]">REMITTER ACCOUNT NAME</span>
                      <span className="font-semibold text-slate-200">{inv.paymentDetails.remitterName}</span>
                    </div>
                  )}
                </div>

                {inv.paymentDetails.verificationNote && (
                  <p className="text-[11px] text-slate-400 font-mono italic">
                    Note: {inv.paymentDetails.verificationNote}
                  </p>
                )}
              </div>

              {/* Amount & Actions */}
              <div className="flex md:flex-col items-end justify-between md:justify-center gap-3 shrink-0 pt-4 md:pt-0 border-t md:border-t-0 border-slate-800">
                <div className="text-right">
                  <span className="text-2xl font-black text-white font-mono block">
                    ${inv.amount.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                  <span className="text-[10px] text-slate-400">Total Deposit Amount</span>
                </div>

                {inv.status === 'Pending Admin Verification' && (
                  <div className="flex items-center gap-2">
                    <button
                      onClick={() => handleVerify(inv)}
                      className="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-extrabold shadow-lg shadow-emerald-500/20 transition-all"
                    >
                      Verify & Credit Account
                    </button>
                    <button
                      onClick={() => handleOpenRejectModal(inv)}
                      className="px-3 py-2 rounded-xl bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 border border-rose-500/30 text-xs font-bold transition-colors"
                    >
                      Reject
                    </button>
                  </div>
                )}
              </div>
            </div>
          ))
        )}
      </div>

      {/* Reject Payment Modal */}
      {rejectingInvoice && (
        <div className="fixed inset-0 z-50 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl max-w-md w-full p-6 space-y-4 shadow-2xl">
            <h3 className="text-lg font-bold text-white flex items-center gap-2">
              <XCircle className="w-5 h-5 text-rose-400" />
              Reject Payment Submission
            </h3>
            <p className="text-xs text-slate-400">
              Provide reason for rejecting deposit for invoice <strong>{rejectingInvoice.invoiceNumber}</strong>.
            </p>

            <textarea
              rows={4}
              value={rejectNote}
              onChange={(e) => setRejectNote(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl p-3 text-xs text-slate-200 focus:outline-none focus:border-rose-500"
              placeholder="Enter rejection reason or bank statement mismatch..."
            />

            <div className="flex items-center justify-end gap-3 pt-2">
              <button
                onClick={() => setRejectingInvoice(null)}
                className="px-4 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-bold hover:bg-slate-700"
              >
                Cancel
              </button>
              <button
                onClick={handleConfirmReject}
                className="px-4 py-2 rounded-xl bg-rose-500 hover:bg-rose-400 text-white text-xs font-bold"
              >
                Reject Deposit
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
