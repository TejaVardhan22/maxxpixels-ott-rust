import React, { useState, useEffect } from 'react';
import { FileText, Download, CheckCircle2, Clock, XCircle, Building, QrCode, FileCheck2, CreditCard } from 'lucide-react';
import { paymentService } from '../services/paymentService';
import { Invoice } from '../types';

export const PaymentHistory: React.FC = () => {
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedInvoice, setSelectedInvoice] = useState<Invoice | null>(null);

  const loadInvoices = async () => {
    setLoading(true);
    try {
      const data = await paymentService.getInvoices();
      setInvoices(data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadInvoices();
  }, []);

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface flex items-center gap-2">
            <FileText className="w-6 h-6 text-primary" /> Tax Invoices & Payment Verification History
          </h1>
          <p className="text-xs text-secondary mt-1">
            Track wallet top-up transactions, check Admin verification status for NEFT/UPI/Cheque payments, and download receipts (₹ INR).
          </p>
        </div>
      </div>

      <div className="bg-white rounded-2xl border border-outline-variant shadow-sm overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-xs text-secondary">Loading payment statements...</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-surface-container-low text-secondary uppercase font-semibold text-[10px] tracking-wider">
                <tr>
                  <th className="py-3.5 px-4">Invoice #</th>
                  <th className="py-3.5 px-4">Date</th>
                  <th className="py-3.5 px-4">Advertiser</th>
                  <th className="py-3.5 px-4">Payment Method</th>
                  <th className="py-3.5 px-4">Ref / Proof Details</th>
                  <th className="py-3.5 px-4 text-right">Amount (₹)</th>
                  <th className="py-3.5 px-4 text-center">Admin Status</th>
                  <th className="py-3.5 px-4 text-right">Receipt</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 font-mono text-[11px]">
                {invoices.map((inv) => {
                  const cat = inv.paymentMethodCategory;
                  return (
                    <tr key={inv.id} className="hover:bg-slate-50 transition-colors">
                      <td className="py-3.5 px-4 font-bold text-primary">{inv.invoiceNumber}</td>
                      <td className="py-3.5 px-4 text-slate-600">{inv.date}</td>
                      <td className="py-3.5 px-4 font-sans font-bold text-on-surface">
                        {inv.advertiserName || 'Nike Global Media'}
                      </td>
                      <td className="py-3.5 px-4 font-sans text-slate-700">
                        <span className="flex items-center gap-1.5 font-medium">
                          {cat === 'NEFT' && <Building className="w-3.5 h-3.5 text-blue-600 shrink-0" />}
                          {cat === 'UPI_SCANNER' && <QrCode className="w-3.5 h-3.5 text-emerald-600 shrink-0" />}
                          {cat === 'CHEQUE' && <FileCheck2 className="w-3.5 h-3.5 text-indigo-600 shrink-0" />}
                          {(!cat || cat === 'CARD') && <CreditCard className="w-3.5 h-3.5 text-slate-600 shrink-0" />}
                          {inv.paymentMethod}
                        </span>
                      </td>
                      <td className="py-3.5 px-4 text-slate-600 text-[10px]">
                        {inv.paymentDetails?.utrNumber && (
                          <span className="bg-blue-50 text-blue-800 px-2 py-0.5 rounded font-bold">
                            UTR: {inv.paymentDetails.utrNumber}
                          </span>
                        )}
                        {inv.paymentDetails?.upiTxnId && (
                          <span className="bg-emerald-50 text-emerald-800 px-2 py-0.5 rounded font-bold">
                            UPI Ref: {inv.paymentDetails.upiTxnId}
                          </span>
                        )}
                        {inv.paymentDetails?.chequeNumber && (
                          <span className="bg-indigo-50 text-indigo-800 px-2 py-0.5 rounded font-bold">
                            Cheque No: {inv.paymentDetails.chequeNumber}
                          </span>
                        )}
                        {!inv.paymentDetails?.utrNumber && !inv.paymentDetails?.upiTxnId && !inv.paymentDetails?.chequeNumber && (
                          <span className="text-slate-400">Instant Card Authorization</span>
                        )}
                      </td>
                      <td className="py-3.5 px-4 text-right font-bold text-on-surface">
                        ₹{inv.amount.toLocaleString('en-IN', { minimumFractionDigits: 2 })}
                      </td>
                      <td className="py-3.5 px-4 text-center font-sans">
                        {inv.status === 'Paid' && (
                          <span className="bg-emerald-100 text-emerald-800 text-[10px] font-bold px-2.5 py-0.5 rounded-full inline-flex items-center gap-1 border border-emerald-300">
                            <CheckCircle2 className="w-3 h-3 text-emerald-600" /> VERIFIED & PAID
                          </span>
                        )}
                        {inv.status === 'Pending Admin Verification' && (
                          <span className="bg-amber-100 text-amber-900 text-[10px] font-black px-2.5 py-0.5 rounded-full inline-flex items-center gap-1 border border-amber-300 animate-pulse">
                            <Clock className="w-3 h-3 text-amber-700" /> PENDING ADMIN VERIFICATION
                          </span>
                        )}
                        {inv.status === 'Rejected' && (
                          <span className="bg-rose-100 text-rose-800 text-[10px] font-bold px-2.5 py-0.5 rounded-full inline-flex items-center gap-1 border border-rose-300">
                            <XCircle className="w-3 h-3 text-rose-600" /> REJECTED / MISMATCH
                          </span>
                        )}
                      </td>
                      <td className="py-3.5 px-4 text-right font-sans">
                        <button
                          onClick={() => setSelectedInvoice(inv)}
                          className="text-primary hover:underline font-bold text-[11px] inline-flex items-center gap-1 cursor-pointer"
                        >
                          <Download className="w-3.5 h-3.5" /> PDF
                        </button>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {selectedInvoice && (
        <div className="fixed inset-0 bg-slate-900/40 backdrop-blur-sm flex items-center justify-center p-4 z-50 animate-in fade-in duration-200">
          <div className="bg-white rounded-2xl border border-slate-200 max-w-2xl w-full p-6 shadow-xl space-y-6 relative text-slate-800">
            <button
              onClick={() => setSelectedInvoice(null)}
              className="absolute top-4 right-4 text-slate-400 hover:text-slate-600 font-bold text-sm cursor-pointer"
            >
              ✕ Close
            </button>
            <div id="printable-invoice" className="space-y-6 p-4">
              <div className="flex justify-between items-start border-b border-slate-100 pb-4">
                <div>
                  <h2 className="text-xl font-bold text-primary">MAXADS ENTERPRISE LTD</h2>
                  <p className="text-[10px] text-secondary mt-0.5">GSTIN: 27AAAAA1111A1Z1</p>
                  <p className="text-[10px] text-secondary">Mumbai Corporate Office, Maharashtra, India</p>
                </div>
                <div className="text-right">
                  <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider">Tax Invoice</h3>
                  <p className="text-xs font-mono font-bold text-primary mt-1">{selectedInvoice.invoiceNumber}</p>
                  <p className="text-[10px] text-secondary mt-0.5">Date: {selectedInvoice.date}</p>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4 text-xs">
                <div>
                  <p className="font-bold text-secondary uppercase text-[10px] tracking-wider">Bill From</p>
                  <p className="font-bold text-on-surface mt-1">MaxAds Enterprise Ltd</p>
                  <p className="text-slate-600 mt-0.5">102 Apex Towers, Bandra Kurla Complex</p>
                  <p className="text-slate-600">Mumbai, MH 400051</p>
                </div>
                <div>
                  <p className="font-bold text-secondary uppercase text-[10px] tracking-wider">Bill To</p>
                  <p className="font-bold text-on-surface mt-1">{selectedInvoice.advertiserName || 'Nike Global Media'}</p>
                  <p className="text-slate-600 mt-0.5">Corporate Prepaid Ad Wallet Top-Up</p>
                </div>
              </div>

              <table className="w-full text-xs text-left border-y border-slate-100 py-2">
                <thead>
                  <tr className="text-secondary uppercase text-[10px] font-bold tracking-wider">
                    <th className="py-2">Description</th>
                    <th className="py-2 text-right">Base Amount (₹)</th>
                    <th className="py-2 text-right">GST Rate</th>
                    <th className="py-2 text-right">Tax (₹)</th>
                    <th className="py-2 text-right">Total (₹)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr className="font-medium text-slate-700">
                    <td className="py-3 text-left">
                      {selectedInvoice.description || 'Prepaid Ad Credit Deposit'}
                    </td>
                    <td className="py-3 text-right font-mono">
                      ₹{(selectedInvoice.amount / 1.18).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </td>
                    <td className="py-3 text-right">18% GST</td>
                    <td className="py-3 text-right font-mono">
                      ₹{(selectedInvoice.amount - (selectedInvoice.amount / 1.18)).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </td>
                    <td className="py-3 text-right font-mono font-bold text-on-surface">
                      ₹{selectedInvoice.amount.toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </td>
                  </tr>
                </tbody>
              </table>

              <div className="flex justify-end text-xs">
                <div className="w-64 space-y-1.5 border-t border-slate-100 pt-3">
                  <div className="flex justify-between">
                    <span className="text-secondary">Subtotal (Base):</span>
                    <span className="font-mono font-bold">₹{(selectedInvoice.amount / 1.18).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-secondary">CGST (9.0%):</span>
                    <span className="font-mono font-bold">₹{((selectedInvoice.amount - (selectedInvoice.amount / 1.18)) / 2).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-secondary">SGST (9.0%):</span>
                    <span className="font-mono font-bold">₹{((selectedInvoice.amount - (selectedInvoice.amount / 1.18)) / 2).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                  <div className="flex justify-between border-t border-slate-100 pt-2 text-sm font-bold">
                    <span className="text-on-surface">Total (Paid):</span>
                    <span className="text-primary font-mono">₹{selectedInvoice.amount.toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                </div>
              </div>

              <div className="text-[10px] text-secondary text-center border-t border-slate-100 pt-4">
                Thank you for choosing MaxAds. This is a computer-generated tax invoice and requires no physical signature.
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-2 border-t border-slate-100">
              <button
                onClick={() => setSelectedInvoice(null)}
                className="px-4 py-2 border border-slate-200 rounded-xl text-xs font-bold hover:bg-slate-50 transition-all cursor-pointer"
              >
                Close
              </button>
              <button
                onClick={() => {
                  const printContents = document.getElementById('printable-invoice')?.innerHTML;
                  if (printContents) {
                    const printWindow = window.open('', '_blank');
                    if (printWindow) {
                      printWindow.document.write(`
                        <html>
                          <head>
                            <title>GST Invoice ${selectedInvoice.invoiceNumber}</title>
                            <link href="https://cdn.jsdelivr.net/npm/tailwindcss@2.2.19/dist/tailwind.min.css" rel="stylesheet">
                          </head>
                          <body class="p-8 font-sans">
                            ${printContents}
                            <script>window.onload = function() { window.print(); window.close(); }</script>
                          </body>
                        </html>
                      `);
                      printWindow.document.close();
                    }
                  }
                }}
                className="bg-primary text-white px-4 py-2 rounded-xl text-xs font-bold hover:bg-primary-container transition-all flex items-center gap-1.5 cursor-pointer animate-pulse"
              >
                <Download className="w-3.5 h-3.5" /> Print / Save as PDF
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
