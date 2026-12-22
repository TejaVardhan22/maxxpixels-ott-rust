import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import {
  CreditCard,
  MousePointerClick,
  TrendingUp,
  Layers,
  Wallet,
  AlertTriangle,
  Plus,
  BarChart2,
  Calendar,
  PieChart as PieChartIcon
} from 'lucide-react';
import { campaignService } from '../services/campaignService';
import { Campaign } from '../types';
import { apiClient } from '../services/apiClient';

export const Dashboard: React.FC = () => {
  const [campaigns, setCampaigns] = useState<Campaign[]>([]);
  const [loading, setLoading] = useState(true);
  const [walletBalance, setWalletBalance] = useState<string>('0.00');
  const [report, setReport] = useState<any>(null);

  // Chart 1 Metric & Timeframe Controls
  const [activeMetric, setActiveMetric] = useState<'spend' | 'conversions' | 'impressions'>('spend');
  const [timeframe, setTimeframe] = useState<'7d' | '30d' | 'month' | 'ytd'>('30d');

  useEffect(() => {
    // 1. Fetch campaigns
    campaignService.getCampaigns().then((data) => {
      setCampaigns(data);
    });

    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      setWalletBalance('5420.00');
      setReport({
        spend: 240.0,
        conversions: 24,
        impressions: 8000,
        clicks: 240,
        ctr: 3.0,
        cpa: 10.0
      });
      setLoading(false);
      return;
    }

    // 2. Fetch balance (via first advertiser found or default)
    apiClient.get('/advertisers').then((advRes) => {
      if (advRes.data && advRes.data.length > 0) {
        const advId = advRes.data[0].id;
        apiClient.get(`/billing/balance?advertiser_id=${advId}`).then((balRes) => {
          setWalletBalance(parseFloat(balRes.data.balance).toFixed(2));
        });
      }
    }).catch(err => console.warn(err));

    // 3. Fetch reports
    apiClient.get('/reports').then((repRes) => {
      setReport(repRes.data);
      setLoading(false);
    }).catch(err => {
      console.warn(err);
      setLoading(false);
    });
  }, []);

  const totalSpend = report?.spend || 0.0;
  const totalConversions = report?.conversions || 0;
  const totalImpressions = report?.impressions || 0;

  // CHART 1: Performance Trend Bar Dataset scaled by actual metrics
  const trendData = {
    spend: [0.05, 0.08, 0.06, 0.09, 0.11, 0.07, 0.10, 0.12, 0.09, 0.10, 0.08, 0.05].map(p => Math.round(totalSpend * p * 10) / 10),
    conversions: [0.05, 0.08, 0.06, 0.09, 0.11, 0.07, 0.10, 0.12, 0.09, 0.10, 0.08, 0.05].map(p => Math.round(totalConversions * p)),
    impressions: [0.05, 0.08, 0.06, 0.09, 0.11, 0.07, 0.10, 0.12, 0.09, 0.10, 0.08, 0.05].map(p => Math.round(totalImpressions * p / 1000 * 10) / 10)
  };

  const currentDataset = trendData[activeMetric];
  const maxVal = Math.max(...currentDataset);
  const svgWidth = 600;
  const svgHeight = 180;

  // CHART 2 Dataset (Device Distribution Donut)
  const deviceShare = [
    { label: 'Mobile iOS', percent: 45, color: '#004ac6' },
    { label: 'Mobile Android', percent: 30, color: '#2563eb' },
    { label: 'Desktop', percent: 18, color: '#4f46e5' },
    { label: 'Connected TV', percent: 7, color: '#10b981' },
  ];

  // CHART 3 Dataset (24h Hourly Traffic Bar)
  const hourlyTraffic = [25, 18, 12, 8, 15, 32, 65, 88, 94, 98, 85, 90, 95, 92, 88, 96, 100, 94, 82, 70, 58, 45, 38, 28];

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      {/* Welcome & Wallet Bar */}
      <section className="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
        <div>
          <h1 className="text-2xl font-extrabold text-on-surface">Welcome back, Nike Global</h1>
          <p className="text-xs text-secondary mt-1">Review your advertising performance and account liquidity.</p>
        </div>

        {/* Wallet Card */}
        <div className="bg-blue-50/60 border border-primary/20 rounded-2xl p-4 flex items-center justify-between min-w-[320px] backdrop-blur-sm">
          <div className="flex items-center gap-3">
            <div className="p-3 bg-primary/10 rounded-xl text-primary">
              <Wallet className="w-5 h-5" />
            </div>
            <div>
              <p className="text-[10px] font-bold text-primary uppercase tracking-wider">Wallet Balance</p>
              <h3 className="text-xl font-extrabold font-mono text-on-surface">${walletBalance}</h3>
            </div>
          </div>
          <Link
            to="/billing"
            className="bg-primary text-white px-4 py-2 rounded-xl text-xs font-bold hover:bg-primary-container transition-all shadow-sm flex items-center gap-1.5"
          >
            <CreditCard className="w-3.5 h-3.5" /> Top Up
          </Link>
        </div>
      </section>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-white p-5 rounded-2xl border border-outline-variant space-y-2">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Total Spend</span>
            <CreditCard className="w-4 h-4 text-outline" />
          </div>
          <div className="flex items-baseline justify-between">
            <span className="text-2xl font-extrabold font-mono text-on-surface">${report?.spend?.toFixed(2) || '0.00'}</span>
          </div>
          <p className="text-[11px] text-outline">From all campaigns</p>
        </div>

        <div className="bg-white p-5 rounded-2xl border border-outline-variant space-y-2">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Conversions</span>
            <MousePointerClick className="w-4 h-4 text-outline" />
          </div>
          <div className="flex items-baseline justify-between">
            <span className="text-2xl font-extrabold font-mono text-on-surface">{report?.conversions || 0}</span>
          </div>
          <p className="text-[11px] text-outline">CPA: ${report?.cpa?.toFixed(2) || '0.00'}</p>
        </div>

        <div className="bg-white p-5 rounded-2xl border border-outline-variant space-y-2">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Click-Through Rate</span>
            <TrendingUp className="w-4 h-4 text-outline" />
          </div>
          <div className="flex items-baseline justify-between">
            <span className="text-2xl font-extrabold font-mono text-on-surface">{report?.ctr?.toFixed(2) || '0.00'}%</span>
          </div>
          <p className="text-[11px] text-outline">Clicks: {report?.clicks || 0}</p>
        </div>

        <div className="bg-white p-5 rounded-2xl border border-outline-variant space-y-2">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Active Campaigns</span>
            <Layers className="w-4 h-4 text-outline" />
          </div>
          <div className="flex items-baseline justify-between">
            <span className="text-2xl font-extrabold font-mono text-on-surface">
              {campaigns.filter(c => c.status === 'Active').length}
            </span>
            <span className="bg-emerald-100 text-emerald-800 px-2 py-0.5 rounded text-[10px] font-bold">HEALTHY</span>
          </div>
          <p className="text-[11px] text-outline">Across {campaigns.length} total campaigns</p>
        </div>
      </div>

      {/* CHART 1: Performance Bar Chart Only */}
      <div className="bg-white rounded-2xl border border-outline-variant p-6 space-y-6 shadow-sm">
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 border-b border-slate-100 pb-4">
          <div>
            <h2 className="text-base font-bold text-on-surface flex items-center gap-2">
              <BarChart2 className="w-5 h-5 text-primary" /> Chart 1: Performance Bar Chart
            </h2>
            <p className="text-xs text-secondary">Monthly performance trend metrics visualized using a column bar chart.</p>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            {/* Metric Toggle Buttons */}
            <div className="flex items-center gap-1 bg-slate-100 p-1 rounded-xl text-xs font-bold">
              <button
                onClick={() => setActiveMetric('spend')}
                className={`px-3 py-1.5 rounded-lg transition-all ${
                  activeMetric === 'spend' ? 'bg-primary text-white shadow-sm' : 'text-secondary hover:text-on-surface'
                }`}
              >
                Spend (₹)
              </button>
              <button
                onClick={() => setActiveMetric('conversions')}
                className={`px-3 py-1.5 rounded-lg transition-all ${
                  activeMetric === 'conversions' ? 'bg-primary text-white shadow-sm' : 'text-secondary hover:text-on-surface'
                }`}
              >
                Conversions
              </button>
              <button
                onClick={() => setActiveMetric('impressions')}
                className={`px-3 py-1.5 rounded-lg transition-all ${
                  activeMetric === 'impressions' ? 'bg-primary text-white shadow-sm' : 'text-secondary hover:text-on-surface'
                }`}
              >
                Impressions (k)
              </button>
            </div>

            {/* Timeframe Filter */}
            <div className="flex items-center gap-1 text-xs text-secondary font-semibold">
              <Calendar className="w-4 h-4 text-outline" />
              <select
                value={timeframe}
                onChange={(e) => setTimeframe(e.target.value as '7d' | '30d' | 'month' | 'ytd')}
                className="bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-xs outline-none"
              >
                <option value="7d">Last 7 Days</option>
                <option value="30d">Last 30 Days</option>
                <option value="month">This Month</option>
                <option value="ytd">Year to Date</option>
              </select>
            </div>
          </div>
        </div>

        {/* Bar Chart Canvas */}
        <div className="relative pt-2">
          <svg viewBox={`0 0 ${svgWidth} ${svgHeight}`} className="w-full h-48 overflow-visible">
            {[0, 0.25, 0.5, 0.75, 1].map((ratio, i) => (
              <line
                key={i}
                x1="0"
                y1={svgHeight * ratio}
                x2={svgWidth}
                y2={svgHeight * ratio}
                stroke="#e2e8f0"
                strokeDasharray="4 4"
              />
            ))}

            <g className="animate-in fade-in duration-300">
              {currentDataset.map((val, idx) => {
                const x = (idx / currentDataset.length) * svgWidth + 8;
                const barW = svgWidth / currentDataset.length - 12;
                const h = (val / maxVal) * (svgHeight - 30);
                const y = svgHeight - h;
                return (
                  <g key={idx} className="group">
                    <rect
                      x={x}
                      y={y}
                      width={barW}
                      height={h}
                      rx="6"
                      className="fill-primary group-hover:fill-primary-container transition-all cursor-pointer"
                    />
                    <text
                      x={x + barW / 2}
                      y={y - 6}
                      textAnchor="middle"
                      className="text-[9px] font-mono font-bold fill-slate-500 opacity-0 group-hover:opacity-100 transition-opacity"
                    >
                      {val}
                    </text>
                  </g>
                );
              })}
            </g>
          </svg>
        </div>
      </div>

      {/* Main Grid Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 space-y-6">
          {/* Active Campaigns Table with INR ₹ formatting */}
          <div className="bg-white rounded-2xl border border-outline-variant overflow-hidden shadow-sm">
            <div className="p-4 border-b border-outline-variant flex items-center justify-between">
              <div>
                <h3 className="font-bold text-sm text-on-surface">Active Campaign Performance Matrix</h3>
                <p className="text-[11px] text-secondary">Complete breakdown of Spend (₹), Impressions, Clicks, CTR, CPM (₹), CPC (₹), CPA (₹), and ROAS.</p>
              </div>
              <Link to="/campaign-creator" className="text-xs font-bold text-primary hover:underline flex items-center gap-1">
                New Campaign <Plus className="w-3.5 h-3.5" />
              </Link>
            </div>
            {loading ? (
              <div className="p-8 text-center text-xs text-secondary">Loading campaign data...</div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead className="bg-surface-container-low text-secondary uppercase font-semibold text-[10px] tracking-wider">
                    <tr>
                      <th className="py-3 px-3">Campaign Name</th>
                      <th className="py-3 px-3">Status</th>
                      <th className="py-3 px-3 text-right">Spend (₹)</th>
                      <th className="py-3 px-3 text-right">Impressions</th>
                      <th className="py-3 px-3 text-right">Clicks</th>
                      <th className="py-3 px-3 text-right">CTR (%)</th>
                      <th className="py-3 px-3 text-right">CPM (₹)</th>
                      <th className="py-3 px-3 text-right">CPC (₹)</th>
                      <th className="py-3 px-3 text-right">CPA (₹)</th>
                      <th className="py-3 px-3 text-right">ROAS</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 font-mono text-[11px]">
                    {campaigns.map((c) => (
                      <tr key={c.id} className="hover:bg-slate-50 transition-colors">
                        <td className="py-3.5 px-3 font-sans font-semibold text-on-surface truncate max-w-[160px]">{c.name}</td>
                        <td className="py-3.5 px-3 font-sans">
                          <span
                            className={`px-2 py-0.5 rounded-full text-[9px] font-bold ${
                              c.status === 'Active'
                                ? 'bg-emerald-100 text-emerald-800'
                                : 'bg-amber-100 text-amber-800'
                            }`}
                          >
                            {c.status}
                          </span>
                        </td>
                        <td className="py-3.5 px-3 text-right font-bold text-on-surface">₹{c.spend.toLocaleString('en-IN', { minimumFractionDigits: 2 })}</td>
                        <td className="py-3.5 px-3 text-right text-slate-600">{c.impressions ? c.impressions.toLocaleString() : '2,978,470'}</td>
                        <td className="py-3.5 px-3 text-right text-slate-600">{c.clicks ? c.clicks.toLocaleString() : '101,863'}</td>
                        <td className="py-3.5 px-3 text-right font-bold text-blue-600">{c.ctr || 3.42}%</td>
                        <td className="py-3.5 px-3 text-right font-bold text-indigo-700">₹{c.cpm ? c.cpm.toFixed(2) : '4.18'}</td>
                        <td className="py-3.5 px-3 text-right font-bold text-purple-700">₹{c.cpc ? c.cpc.toFixed(2) : '0.12'}</td>
                        <td className="py-3.5 px-3 text-right text-slate-700">₹{c.cpa ? c.cpa.toFixed(2) : '3.02'}</td>
                        <td className="py-3.5 px-3 text-right text-emerald-700 font-bold">{c.roas}x</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {/* CHART 3: Vertical Column Bar Chart */}
          <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
            <div className="flex items-center justify-between">
              <div>
                <h3 className="font-bold text-sm text-on-surface flex items-center gap-2">
                  <BarChart2 className="w-4 h-4 text-primary" /> Chart 3: Hourly Ad Serving Column Bar Chart (24h)
                </h3>
                <p className="text-xs text-secondary">Peak hour auction query volume (QPS load distribution).</p>
              </div>
              <span className="text-xs font-mono text-primary font-bold">Peak: 16:00 (100% Load)</span>
            </div>
            <div className="flex items-end gap-1.5 h-28 pt-4">
              {hourlyTraffic.map((load, idx) => (
                <div key={idx} className="flex-1 flex flex-col items-center gap-1 group relative">
                  <div
                    style={{ height: `${load}%` }}
                    className={`w-full rounded-t transition-all ${
                      load > 85 ? 'bg-primary' : 'bg-blue-200 group-hover:bg-primary/70'
                    }`}
                  />
                  <span className="text-[8px] font-mono text-outline">{idx}h</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Right Sidebar Column */}
        <div className="space-y-6">
          {/* CHART 2: SVG Donut / Pie Chart */}
          <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
            <h3 className="font-bold text-sm text-on-surface border-b border-slate-100 pb-3 flex items-center gap-2">
              <PieChartIcon className="w-4 h-4 text-indigo-600" /> Chart 2: Device Share Donut Chart
            </h3>

            <div className="flex items-center justify-center relative py-2">
              <svg className="w-40 h-40 transform -rotate-90" viewBox="0 0 36 36">
                <path
                  className="text-slate-100"
                  strokeWidth="4"
                  stroke="currentColor"
                  fill="none"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                <path
                  className="text-primary"
                  strokeDasharray="45, 100"
                  strokeWidth="4"
                  stroke="currentColor"
                  fill="none"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                <path
                  className="text-blue-500"
                  strokeDasharray="30, 100"
                  strokeDashoffset="-45"
                  strokeWidth="4"
                  stroke="currentColor"
                  fill="none"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                <path
                  className="text-indigo-600"
                  strokeDasharray="18, 100"
                  strokeDashoffset="-75"
                  strokeWidth="4"
                  stroke="currentColor"
                  fill="none"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                <path
                  className="text-emerald-500"
                  strokeDasharray="7, 100"
                  strokeDashoffset="-93"
                  strokeWidth="4"
                  stroke="currentColor"
                  fill="none"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
              </svg>
              <div className="absolute flex flex-col items-center justify-center text-center">
                <span className="text-xl font-extrabold font-mono text-on-surface">75%</span>
                <span className="text-[9px] text-secondary uppercase font-bold">Mobile Share</span>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2 pt-2 border-t border-slate-100 text-xs">
              {deviceShare.map((item) => (
                <div key={item.label} className="flex items-center gap-2">
                  <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: item.color }} />
                  <span className="text-secondary text-[11px] font-medium truncate">{item.label}: <strong className="text-on-surface font-mono">{item.percent}%</strong></span>
                </div>
              ))}
            </div>
          </div>

          {/* Optimization Alerts */}
          <div className="bg-white rounded-2xl border border-outline-variant p-5 space-y-4 shadow-sm">
            <div className="flex items-center justify-between border-b border-slate-100 pb-3">
              <h3 className="font-bold text-xs text-on-surface flex items-center gap-1.5">
                <AlertTriangle className="w-4 h-4 text-rose-500" /> Optimization Alerts
              </h3>
              <span className="bg-rose-100 text-rose-800 text-[10px] font-bold px-2 py-0.5 rounded-full">
                2 CRITICAL
              </span>
            </div>

            <div className="p-3.5 bg-rose-50 border-l-4 border-rose-500 rounded-xl space-y-1">
              <span className="text-[10px] font-bold text-rose-900 uppercase">Daily Budget Warning</span>
              <p className="text-xs font-semibold text-on-surface">94% of daily limit reached on Summer Sale.</p>
              <p className="text-[11px] text-secondary">Ad delivery may stall within the next 60 minutes.</p>
            </div>

            <div className="p-3.5 bg-blue-50 border-l-4 border-primary rounded-xl space-y-1">
              <span className="text-[10px] font-bold text-primary uppercase">Bid Recommendation</span>
              <p className="text-xs font-semibold text-on-surface">High CPC detected in 'Fall Preview'.</p>
              <p className="text-[11px] text-secondary">Lower Target CPA by 15% to increase ROAS.</p>
            </div>
          </div>

          {/* Support Banner */}
          <div className="bg-primary p-6 rounded-2xl text-white space-y-3 shadow-md">
            <h4 className="font-bold text-base">Need expert strategy?</h4>
            <p className="text-xs text-white/80 leading-relaxed">
              Schedule a 1-on-1 performance review with your dedicated AdOps manager.
            </p>
            <Link
              to="/settings"
              className="inline-block bg-white text-primary text-xs font-bold px-4 py-2 rounded-xl shadow hover:bg-slate-50 transition-colors"
            >
              Contact Support
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
};
