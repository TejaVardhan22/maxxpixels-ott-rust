import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { CreditCard, ArrowUpRight, ShieldCheck, Zap, Receipt, Wallet } from 'lucide-react';
import { paymentService } from '../services/paymentService';
import { apiClient } from '../services/apiClient';

export const Billing: React.FC = () => {
  const [balance, setBalance] = useState<string>('0.00');
  const [spend, setSpend] = useState<string>('0.00');
  const [runway, setRunway] = useState<string>('30+ Days');

  useEffect(() => {
    const fetchBalance = async () => {
      await paymentService.getInvoices();
      const savedBal = localStorage.getItem('adops_wallet_balance') || '0';
      const balanceNum = parseFloat(savedBal);
      setBalance(balanceNum.toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }));

      const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
      if (isMock) {
        setSpend('240.00');
        setRunway('30+ Days');
        return;
      }

      try {
        const repRes = await apiClient.get('/reports');
        const spendNum = repRes.data.spend || 0.0;
        setSpend(spendNum.toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }));
        if (spendNum > 0) {
          const days = (balanceNum / (spendNum / 30)).toFixed(1);
          setRunway(`${days} Days`);
        } else {
          setRunway('30+ Days');
        }
      } catch (err) {
        console.warn(err);
      }
    };
    fetchBalance();
  }, []);

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface">Billing & Account Liquidity</h1>
          <p className="text-xs text-secondary mt-1">Manage prepaid ad credits, wallet liquidity, payment methods, and automated billing invoicing.</p>
        </div>
        <Link
          to="/checkout"
          className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm flex items-center gap-2 cursor-pointer"
        >
          <Zap className="w-4 h-4" /> Instant Wallet Top-Up (₹)
        </Link>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Wallet Balance Card */}
        <div className="lg:col-span-2 bg-gradient-to-br from-primary to-primary-container text-white p-6 rounded-2xl space-y-6 shadow-md relative overflow-hidden">
          <div className="flex justify-between items-start">
            <div>
              <p className="text-xs font-bold text-white/80 uppercase tracking-wider">Available Prepaid Balance</p>
              <h2 className="text-4xl font-extrabold font-mono mt-1">₹{balance}</h2>
            </div>
            <div className="p-3 bg-white/10 rounded-2xl backdrop-blur-md">
              <Wallet className="w-8 h-8 text-white" />
            </div>
          </div>

          <div className="grid grid-cols-3 gap-4 pt-4 border-t border-white/20 text-xs">
            <div>
              <span className="text-white/70 block text-[10px]">MONTHLY SPEND</span>
              <strong className="font-mono text-sm">₹{spend}</strong>
            </div>
            <div>
              <span className="text-white/70 block text-[10px]">AUTO TOP-UP</span>
              <strong className="text-emerald-300 font-semibold">Enabled (₹1,000 threshold)</strong>
            </div>
            <div>
              <span className="text-white/70 block text-[10px]">ESTIMATED RUNWAY</span>
              <strong className="font-mono text-sm">{runway}</strong>
            </div>
          </div>
        </div>

        {/* Quick Top-Up Package Cards */}
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
          <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider">Quick Liquidity Packages</h3>
          <div className="space-y-2">
            {[
              { amount: 1000, label: 'Starter Package', bonus: '+0% bonus' },
              { amount: 5000, label: 'Growth Tier', bonus: '+5% free credit' },
              { amount: 25000, label: 'Enterprise SLA', bonus: '+10% free credit' },
            ].map((pkg) => (
              <Link
                key={pkg.amount}
                to={`/checkout?amount=${pkg.amount}`}
                className="flex items-center justify-between p-3 rounded-xl border border-slate-200 hover:border-primary hover:bg-blue-50/50 transition-all text-xs group"
              >
                <div>
                  <p className="font-bold text-on-surface">₹{pkg.amount.toLocaleString()} <span className="text-[10px] text-emerald-600 font-normal">{pkg.bonus}</span></p>
                  <p className="text-[10px] text-secondary">{pkg.label}</p>
                </div>
                <ArrowUpRight className="w-4 h-4 text-outline group-hover:text-primary transition-colors" />
              </Link>
            ))}
          </div>
        </div>
      </div>

      {/* Payment Methods & Quick Links */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
          <div className="flex items-center justify-between border-b border-slate-100 pb-3">
            <h3 className="font-bold text-xs text-on-surface uppercase tracking-wider flex items-center gap-2">
              <CreditCard className="w-4 h-4 text-primary" /> Active Payment Methods
            </h3>
            <Link to="/checkout" className="text-xs text-primary font-bold hover:underline">+ Add Card</Link>
          </div>
          <div className="space-y-3">
            <div className="flex items-center justify-between p-3 rounded-xl border border-slate-200 bg-slate-50 text-xs">
              <div className="flex items-center gap-3">
                <div className="w-10 h-6 bg-slate-900 text-white rounded font-mono font-bold flex items-center justify-center text-[10px]">VISA</div>
                <div>
                  <p className="font-bold text-on-surface">Visa ending in 4242</p>
                  <p className="text-[10px] text-secondary">Expires 09/28 • Primary Payment Method</p>
                </div>
              </div>
              <span className="bg-emerald-100 text-emerald-800 text-[10px] font-bold px-2 py-0.5 rounded">PRIMARY</span>
            </div>
          </div>
        </div>

        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
          <div className="flex items-center justify-between border-b border-slate-100 pb-3">
            <h3 className="font-bold text-xs text-on-surface uppercase tracking-wider flex items-center gap-2">
              <Receipt className="w-4 h-4 text-primary" /> Tax Invoices & Statements
            </h3>
            <Link to="/payment-history" className="text-xs text-primary font-bold hover:underline">View History</Link>
          </div>
          <div className="space-y-3 text-xs text-secondary">
            <p>Download official GST compliant invoices and fiscal statements for tax accounting.</p>
            <Link
              to="/payment-history"
              className="inline-flex items-center gap-1 text-xs font-bold text-primary hover:underline pt-2"
            >
              <ShieldCheck className="w-4 h-4 text-emerald-600" /> Inspect Paid Tax Receipts
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
};
