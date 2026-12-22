import React, { useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Lock, ShieldCheck, QrCode, Building, FileCheck2, AlertCircle, CreditCard } from 'lucide-react';
import { useNotification } from '../context/NotificationContext';
import { paymentService } from '../services/paymentService';
import { PaymentMethodCategory } from '../types';

export const PaymentCheckout: React.FC = () => {
  const [searchParams] = useSearchParams();
  const initialAmount = Number(searchParams.get('amount')) || 5000;

  const [topUpAmount, setTopUpAmount] = useState<number>(initialAmount);
  const [adQuantity, setAdQuantity] = useState<number>(10000);
  const [planName, setPlanName] = useState<string>('10,000 Ads Plan');
  const [paymentCategory, setPaymentCategory] = useState<PaymentMethodCategory>('CARD');

  // Card fields
  const [cardHolder, setCardHolder] = useState('Nike Global Corporate');
  const [cardNumber, setCardNumber] = useState('4242 •••• •••• 4242');
  const [expiry, setExpiry] = useState('09/28');
  const [cvv, setCvv] = useState('888');

  // NEFT fields
  const [neftUtr, setNeftUtr] = useState('');
  const [neftBank, setNeftBank] = useState('HDFC Bank Ltd');
  const [neftRemitter, setNeftRemitter] = useState('Nike India Private Limited');

  // Scanner UPI fields
  const [upiTxnId, setUpiTxnId] = useState('');
  const [upiRemitter, setUpiRemitter] = useState('Nike Global VPA');

  // Cheque fields
  const [chequeNumber, setChequeNumber] = useState('');
  const [chequeBank, setChequeBank] = useState('State Bank of India');
  const [chequeDate, setChequeDate] = useState(new Date().toISOString().split('T')[0]);
  const [chequeDrawer, setChequeDrawer] = useState('Nike India Corp');

  const [advertiserName, setAdvertiserName] = useState('Nike Global Media');
  const [isProcessing, setIsProcessing] = useState(false);

  const navigate = useNavigate();
  const { showToast } = useNotification();

  const handlePaySubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsProcessing(true);

    let paymentMethodName = 'Credit / Debit Card';
    let paymentDetails = {};

    if (paymentCategory === 'NEFT') {
      if (!neftUtr.trim()) {
        showToast('UTR Required', 'Please enter your bank NEFT / RTGS Reference UTR Number.', 'warning');
        setIsProcessing(false);
        return;
      }
      paymentMethodName = `NEFT Wire Transfer (UTR: ${neftUtr})`;
      paymentDetails = {
        utrNumber: neftUtr,
        bankName: neftBank,
        remitterName: neftRemitter,
        submissionDate: new Date().toISOString().split('T')[0]
      };
    } else if (paymentCategory === 'UPI_SCANNER') {
      if (!upiTxnId.trim()) {
        showToast('UPI Ref Required', 'Please enter the 12-digit UPI Transaction Ref ID after scanning QR.', 'warning');
        setIsProcessing(false);
        return;
      }
      paymentMethodName = `Scanner UPI Payment (Ref: ${upiTxnId})`;
      paymentDetails = {
        upiTxnId,
        remitterName: upiRemitter,
        submissionDate: new Date().toISOString().split('T')[0]
      };
    } else if (paymentCategory === 'CHEQUE') {
      if (!chequeNumber.trim()) {
        showToast('Cheque Number Required', 'Please enter your 6-digit Cheque or DD Number.', 'warning');
        setIsProcessing(false);
        return;
      }
      paymentMethodName = `Corporate Cheque (No: ${chequeNumber})`;
      paymentDetails = {
        chequeNumber,
        bankName: chequeBank,
        chequeDate,
        remitterName: chequeDrawer,
        submissionDate: new Date().toISOString().split('T')[0]
      };
    }

    try {
      await paymentService.processPayment(
        topUpAmount,
        paymentMethodName,
        `${planName} (${adQuantity.toLocaleString()} Ads) - ₹${topUpAmount.toLocaleString()}`,
        {
          category: paymentCategory,
          advertiserName,
          adQuantity,
          planName,
          paymentDetails
        }
      );

      setIsProcessing(false);

      if (paymentCategory === 'CARD') {
        showToast('Payment Successful!', `Added ₹${topUpAmount.toLocaleString()} to prepaid wallet balance.`, 'success');
      } else {
        showToast(
          'Payment Submitted for Admin Verification!',
          `Your payment reference via ${paymentCategory} has been queued for Administrator verification.`,
          'info'
        );
      }

      navigate('/payment-history');
    } catch {
      setIsProcessing(false);
      showToast('Payment Failure', 'Failed to submit payment details.', 'error');
    }
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      <div className="border-b border-outline-variant pb-6">
        <div className="flex items-center gap-2">
          <span className="px-2 py-0.5 bg-primary/10 text-primary text-[10px] font-bold rounded-md uppercase">
            Multi-Channel Billing
          </span>
        </div>
        <h1 className="text-2xl font-black text-on-surface tracking-tight mt-1">Secure Wallet Top-Up Checkout</h1>
        <p className="text-xs text-secondary">
          Top-up your RTB bidding balance via Card, NEFT Wire, Scanner UPI QR, or Bank Cheque (₹ INR).
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {/* Checkout Form */}
        <div className="md:col-span-2 bg-white p-6 rounded-2xl border border-outline-variant space-y-6 shadow-sm">
          <form onSubmit={handlePaySubmit} className="space-y-5">
            {/* Ad Package & Quantity Selection */}
            <div className="space-y-3 p-4 bg-slate-900 text-white rounded-2xl border border-slate-800 shadow-xs">
              <div className="flex items-center justify-between border-b border-slate-800 pb-2.5">
                <div>
                  <span className="px-2 py-0.5 bg-amber-400 text-slate-950 font-black text-[9px] uppercase rounded">
                    AD VOLUME PACKAGES
                  </span>
                  <h4 className="text-xs font-bold text-white mt-1">Select Ad Impression Plan / Quantity</h4>
                </div>
                <div className="text-right">
                  <span className="text-[10px] text-slate-400 font-mono block">Package Volume:</span>
                  <strong className="text-sm font-black text-amber-400 font-mono">
                    {adQuantity.toLocaleString()} Ads
                  </strong>
                </div>
              </div>

              {/* Package Tiles */}
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
                <button
                  type="button"
                  onClick={() => {
                    setAdQuantity(1000);
                    setPlanName('1,000 Ads Plan');
                    setTopUpAmount(500);
                  }}
                  className={`p-2.5 rounded-xl border-2 text-left transition-all cursor-pointer ${
                    adQuantity === 1000
                      ? 'border-emerald-400 bg-emerald-950/70 text-white font-bold'
                      : 'border-slate-800 bg-slate-800/80 text-slate-300 hover:border-slate-600'
                  }`}
                >
                  <span className="text-[9px] text-slate-400 uppercase block">1K Package</span>
                  <strong className="text-xs block text-white">1,000 Ads</strong>
                  <span className="text-emerald-400 font-mono font-bold text-[11px]">₹500</span>
                </button>

                <button
                  type="button"
                  onClick={() => {
                    setAdQuantity(10000);
                    setPlanName('10,000 Ads Plan');
                    setTopUpAmount(4500);
                  }}
                  className={`p-2.5 rounded-xl border-2 text-left transition-all cursor-pointer ${
                    adQuantity === 10000
                      ? 'border-amber-400 bg-amber-950/70 text-white font-bold'
                      : 'border-slate-800 bg-slate-800/80 text-slate-300 hover:border-slate-600'
                  }`}
                >
                  <span className="text-[9px] text-amber-300 uppercase font-bold block">10% OFF</span>
                  <strong className="text-xs block text-white">10,000 Ads</strong>
                  <span className="text-amber-400 font-mono font-bold text-[11px]">₹4,500</span>
                </button>

                <button
                  type="button"
                  onClick={() => {
                    setAdQuantity(50000);
                    setPlanName('50,000 Ads Plan');
                    setTopUpAmount(20000);
                  }}
                  className={`p-2.5 rounded-xl border-2 text-left transition-all cursor-pointer ${
                    adQuantity === 50000
                      ? 'border-indigo-400 bg-indigo-950/70 text-white font-bold'
                      : 'border-slate-800 bg-slate-800/80 text-slate-300 hover:border-slate-600'
                  }`}
                >
                  <span className="text-[9px] text-indigo-300 uppercase font-bold block">20% OFF</span>
                  <strong className="text-xs block text-white">50,000 Ads</strong>
                  <span className="text-indigo-300 font-mono font-bold text-[11px]">₹20,000</span>
                </button>

                <button
                  type="button"
                  onClick={() => {
                    if (adQuantity === 1000 || adQuantity === 10000 || adQuantity === 50000) {
                      setAdQuantity(2500);
                      setPlanName('Custom Quantity Plan');
                      setTopUpAmount(1125);
                    }
                  }}
                  className={`p-2.5 rounded-xl border-2 text-left transition-all cursor-pointer ${
                    adQuantity !== 1000 && adQuantity !== 10000 && adQuantity !== 50000
                      ? 'border-cyan-400 bg-cyan-950/70 text-white font-bold'
                      : 'border-slate-800 bg-slate-800/80 text-slate-300 hover:border-slate-600'
                  }`}
                >
                  <span className="text-[9px] text-cyan-300 uppercase font-bold block">CUSTOM</span>
                  <strong className="text-xs block text-white">Custom Ads</strong>
                  <span className="text-cyan-300 font-mono font-bold text-[11px]">₹0.45/ad</span>
                </button>
              </div>

              {/* Custom Quantity Stepper */}
              {adQuantity !== 1000 && adQuantity !== 10000 && adQuantity !== 50000 && (
                <div className="p-2.5 bg-slate-800/90 rounded-xl border border-slate-700 space-y-1">
                  <label className="text-[10px] font-bold text-slate-300 uppercase tracking-wider block">
                    Custom Ads Quantity Input
                  </label>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        const newQty = Math.max(100, adQuantity - 500);
                        setAdQuantity(newQty);
                        setPlanName(`Custom ${newQty.toLocaleString()} Ads Plan`);
                        setTopUpAmount(Math.round(newQty * 0.45));
                      }}
                      className="w-8 h-8 bg-slate-700 hover:bg-slate-600 rounded-lg text-sm font-bold flex items-center justify-center shrink-0 cursor-pointer"
                    >
                      -
                    </button>
                    <input
                      type="number"
                      step="100"
                      value={adQuantity}
                      onChange={(e) => {
                        const val = Number(e.target.value) || 100;
                        setAdQuantity(val);
                        setPlanName(`Custom ${val.toLocaleString()} Ads Plan`);
                        setTopUpAmount(Math.round(val * 0.45));
                      }}
                      className="w-full bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-center text-sm font-mono font-bold text-amber-400 outline-none"
                    />
                    <button
                      type="button"
                      onClick={() => {
                        const newQty = adQuantity + 500;
                        setAdQuantity(newQty);
                        setPlanName(`Custom ${newQty.toLocaleString()} Ads Plan`);
                        setTopUpAmount(Math.round(newQty * 0.45));
                      }}
                      className="w-8 h-8 bg-slate-700 hover:bg-slate-600 rounded-lg text-sm font-bold flex items-center justify-center shrink-0 cursor-pointer"
                    >
                      +
                    </button>
                  </div>
                </div>
              )}
            </div>

            {/* Advertiser Name Input */}
            <div>
              <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Advertiser Organization Name</label>
              <input
                type="text"
                required
                value={advertiserName}
                onChange={(e) => setAdvertiserName(e.target.value)}
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-semibold outline-none"
              />
            </div>

            {/* Payment Category Selection (Card, NEFT, Scanner UPI, Cheque) */}
            <div className="space-y-2 pt-2">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider block">
                Select Payment Channel
              </label>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5 text-xs font-bold">
                <button
                  type="button"
                  onClick={() => setPaymentCategory('CARD')}
                  className={`py-3 px-2 rounded-xl border text-xs flex flex-col items-center gap-1 transition-all cursor-pointer ${
                    paymentCategory === 'CARD'
                      ? 'border-primary bg-primary text-white shadow-sm'
                      : 'border-slate-200 bg-slate-50 text-secondary hover:bg-slate-100'
                  }`}
                >
                  <CreditCard className="w-4 h-4" /> Credit Card
                </button>

                <button
                  type="button"
                  onClick={() => setPaymentCategory('NEFT')}
                  className={`py-3 px-2 rounded-xl border text-xs flex flex-col items-center gap-1 transition-all cursor-pointer ${
                    paymentCategory === 'NEFT'
                      ? 'border-blue-600 bg-blue-600 text-white shadow-sm'
                      : 'border-slate-200 bg-slate-50 text-secondary hover:bg-slate-100'
                  }`}
                >
                  <Building className="w-4 h-4" /> NEFT / RTGS
                </button>

                <button
                  type="button"
                  onClick={() => setPaymentCategory('UPI_SCANNER')}
                  className={`py-3 px-2 rounded-xl border text-xs flex flex-col items-center gap-1 transition-all cursor-pointer ${
                    paymentCategory === 'UPI_SCANNER'
                      ? 'border-emerald-600 bg-emerald-600 text-white shadow-sm'
                      : 'border-slate-200 bg-slate-50 text-secondary hover:bg-slate-100'
                  }`}
                >
                  <QrCode className="w-4 h-4" /> Scanner UPI
                </button>

                <button
                  type="button"
                  onClick={() => setPaymentCategory('CHEQUE')}
                  className={`py-3 px-2 rounded-xl border text-xs flex flex-col items-center gap-1 transition-all cursor-pointer ${
                    paymentCategory === 'CHEQUE'
                      ? 'border-indigo-600 bg-indigo-600 text-white shadow-sm'
                      : 'border-slate-200 bg-slate-50 text-secondary hover:bg-slate-100'
                  }`}
                >
                  <FileCheck2 className="w-4 h-4" /> Cheque / DD
                </button>
              </div>
            </div>

            {/* Admin Verification Governance Notice for Offline Channels */}
            {paymentCategory !== 'CARD' && (
              <div className="p-3.5 bg-amber-50 border border-amber-300 rounded-xl space-y-1 text-xs text-amber-900">
                <span className="font-bold flex items-center gap-1.5 text-amber-950">
                  <AlertCircle className="w-4 h-4 text-amber-600" /> Requires Admin Verification
                </span>
                <p className="text-[11px] leading-relaxed text-amber-800">
                  Submissions via {paymentCategory === 'NEFT' ? 'NEFT / RTGS' : paymentCategory === 'UPI_SCANNER' ? 'Scanner UPI' : 'Cheque'} enter a <strong>Pending Admin Verification</strong> queue. Prepaid wallet balance is released upon Administrator confirmation.
                </p>
              </div>
            )}

            {/* METHOD 1: CARD INPUTS */}
            {paymentCategory === 'CARD' && (
              <div className="space-y-3 pt-2">
                <div>
                  <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Cardholder Name</label>
                  <input
                    type="text"
                    required
                    value={cardHolder}
                    onChange={(e) => setCardHolder(e.target.value)}
                    className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-medium outline-none"
                  />
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Card Number</label>
                  <input
                    type="text"
                    required
                    value={cardNumber}
                    onChange={(e) => setCardNumber(e.target.value)}
                    className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono outline-none"
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Expiry Date</label>
                    <input
                      type="text"
                      required
                      value={expiry}
                      onChange={(e) => setExpiry(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono outline-none"
                    />
                  </div>
                  <div>
                    <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Security Code (CVV)</label>
                    <input
                      type="password"
                      required
                      maxLength={4}
                      value={cvv}
                      onChange={(e) => setCvv(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono outline-none"
                    />
                  </div>
                </div>
              </div>
            )}

            {/* METHOD 2: NEFT / RTGS WIRE TRANSFER */}
            {paymentCategory === 'NEFT' && (
              <div className="space-y-4 pt-2">
                <div className="p-4 bg-blue-50/70 border border-blue-200 rounded-xl space-y-2 font-mono text-xs">
                  <h4 className="font-bold text-blue-900 uppercase tracking-wider font-sans text-[11px]">
                    Company Bank Account Details (Transfer To)
                  </h4>
                  <div className="grid grid-cols-2 gap-2 text-[11px]">
                    <div><span className="text-secondary block">ACCOUNT NAME:</span><strong>MaxAds Enterprise Media Ltd</strong></div>
                    <div><span className="text-secondary block">ACCOUNT NUMBER:</span><strong className="text-primary">99820158493012</strong></div>
                    <div><span className="text-secondary block">IFSC CODE:</span><strong>ICIC0000982</strong></div>
                    <div><span className="text-secondary block">BANK BRANCH:</span><strong>ICIC Bank, Corporate Towers</strong></div>
                  </div>
                </div>

                <div className="space-y-3">
                  <div>
                    <label className="block text-[11px] font-bold text-on-surface uppercase mb-1">
                      Bank Reference / UTR Number <span className="text-rose-600">*</span>
                    </label>
                    <input
                      type="text"
                      required
                      placeholder="e.g. HDFCN26215984712"
                      value={neftUtr}
                      onChange={(e) => setNeftUtr(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono font-bold outline-none focus:border-blue-500"
                    />
                  </div>

                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Remitter Bank Name</label>
                      <input
                        type="text"
                        value={neftBank}
                        onChange={(e) => setNeftBank(e.target.value)}
                        className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs outline-none"
                      />
                    </div>
                    <div>
                      <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Remitter Account Name</label>
                      <input
                        type="text"
                        value={neftRemitter}
                        onChange={(e) => setNeftRemitter(e.target.value)}
                        className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs outline-none"
                      />
                    </div>
                  </div>
                </div>
              </div>
            )}

            {/* METHOD 3: SCANNER UPI / QR CODE */}
            {paymentCategory === 'UPI_SCANNER' && (
              <div className="space-y-4 pt-2">
                <div className="p-4 bg-emerald-50/70 border border-emerald-200 rounded-xl flex flex-col sm:flex-row items-center gap-4">
                  {/* Dynamic QR Code Canvas */}
                  <div className="w-32 h-32 bg-white p-2 rounded-xl border border-emerald-300 shadow-sm flex flex-col items-center justify-center shrink-0 text-center">
                    <QrCode className="w-24 h-24 text-slate-800" />
                  </div>
                  <div className="space-y-1.5 text-xs">
                    <span className="px-2 py-0.5 bg-emerald-600 text-white font-bold text-[10px] rounded">
                      UPI QR SCAN & PAY
                    </span>
                    <p className="font-bold text-slate-900 font-mono">VPA ID: maxads.pay@icici</p>
                    <p className="text-slate-600 text-[11px]">
                      Scan with Google Pay, PhonePe, Paytm, BHIM, or any UPI app to pay ₹{(topUpAmount * 1.18).toLocaleString()}.
                    </p>
                  </div>
                </div>

                <div className="space-y-3">
                  <div>
                    <label className="block text-[11px] font-bold text-on-surface uppercase mb-1">
                      12-Digit UPI Ref ID / Transaction ID <span className="text-rose-600">*</span>
                    </label>
                    <input
                      type="text"
                      required
                      placeholder="e.g. 421689510294"
                      value={upiTxnId}
                      onChange={(e) => setUpiTxnId(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono font-bold outline-none focus:border-emerald-500"
                    />
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Payer VPA / Account Name</label>
                    <input
                      type="text"
                      value={upiRemitter}
                      onChange={(e) => setUpiRemitter(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs outline-none"
                    />
                  </div>
                </div>
              </div>
            )}

            {/* METHOD 4: CHEQUE / BANK DRAFT */}
            {paymentCategory === 'CHEQUE' && (
              <div className="space-y-3 pt-2">
                <div>
                  <label className="block text-[11px] font-bold text-on-surface uppercase mb-1">
                    Cheque / Demand Draft Number <span className="text-rose-600">*</span>
                  </label>
                  <input
                    type="text"
                    required
                    placeholder="e.g. 004821"
                    value={chequeNumber}
                    onChange={(e) => setChequeNumber(e.target.value)}
                    className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono font-bold outline-none focus:border-indigo-500"
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Drawn Bank Name</label>
                    <input
                      type="text"
                      required
                      value={chequeBank}
                      onChange={(e) => setChequeBank(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs outline-none"
                    />
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Cheque Issue Date</label>
                    <input
                      type="date"
                      required
                      value={chequeDate}
                      onChange={(e) => setChequeDate(e.target.value)}
                      className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs font-mono outline-none"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-secondary uppercase mb-1">Drawer / Account Holder Name</label>
                  <input
                    type="text"
                    value={chequeDrawer}
                    onChange={(e) => setChequeDrawer(e.target.value)}
                    className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs outline-none"
                  />
                </div>
              </div>
            )}

            <button
              type="submit"
              disabled={isProcessing}
              className="w-full bg-primary text-white font-bold text-xs py-3.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center justify-center gap-2 cursor-pointer mt-4 disabled:opacity-50"
            >
              {isProcessing ? (
                'Submitting Payment Request...'
              ) : paymentCategory === 'CARD' ? (
                <>
                  <Lock className="w-4 h-4" /> Authorize & Top-Up ₹{topUpAmount.toLocaleString()}
                </>
              ) : (
                <>
                  <FileCheck2 className="w-4 h-4" /> Submit for Admin Verification (₹{topUpAmount.toLocaleString()})
                </>
              )}
            </button>
          </form>
        </div>

        {/* Summary Card */}
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm h-fit">
          <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider border-b border-slate-100 pb-3">Order Summary</h3>
          <div className="space-y-2 text-xs text-secondary font-mono">
            <div className="flex justify-between"><span>Top-up Credit:</span><strong className="text-on-surface">₹{topUpAmount.toLocaleString()}</strong></div>
            <div className="flex justify-between"><span>GST Tax (18%):</span><strong className="text-on-surface">₹{(topUpAmount * 0.18).toLocaleString()}</strong></div>
            <div className="pt-2 border-t border-slate-100 flex justify-between text-sm text-primary font-bold">
              <span>Total Payable:</span>
              <span>₹{(topUpAmount * 1.18).toLocaleString()}</span>
            </div>
          </div>
          <div className="p-3 bg-blue-50 text-blue-900 rounded-xl text-[11px] space-y-1">
            <span className="font-bold flex items-center gap-1"><ShieldCheck className="w-4 h-4 text-blue-600" /> Governance Standard</span>
            <p className="text-blue-800 leading-relaxed">
              {paymentCategory === 'CARD'
                ? 'Card payments are instantly credited to your RTB balance.'
                : 'Offline channels (NEFT, UPI, Cheque) require Admin UTR/Ref verification before credit release.'}
            </p>
          </div>
        </div>
      </div>
    </div>
  );
};

