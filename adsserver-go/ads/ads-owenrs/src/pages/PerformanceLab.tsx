import React, { useState } from 'react';
import { Sparkles, Sliders, CheckCircle2, Play } from 'lucide-react';
import { useNotification } from '../context/NotificationContext';

export const PerformanceLab: React.FC = () => {
  const [targetCpa, setTargetCpa] = useState<number>(250);
  const [cpmFloor, setCpmFloor] = useState<number>(350);
  const [p99Target, setP99Target] = useState<number>(4.0);
  const [isOptimizing, setIsOptimizing] = useState(false);

  const { showToast } = useNotification();

  const handleRunOptimizer = () => {
    setIsOptimizing(true);
    setTimeout(() => {
      setIsOptimizing(false);
      showToast('AI Optimization Applied', 'Adjusted bidding multipliers across RTB nodes for maximum ROAS.', 'success');
    }, 1200);
  };

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface flex items-center gap-2">
            <Sparkles className="w-6 h-6 text-primary" /> AI Bid & Latency Performance Lab
          </h1>
          <p className="text-xs text-secondary mt-1">Simulate real-time auction algorithms, Target CPA parameters (₹), and automated ROAS optimization.</p>
        </div>
        <button
          onClick={handleRunOptimizer}
          disabled={isOptimizing}
          className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm flex items-center gap-2 cursor-pointer disabled:opacity-50"
        >
          {isOptimizing ? 'Running Neural Simulator...' : <><Play className="w-4 h-4" /> Run AI Performance Optimizer</>}
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Simulation Controls */}
        <div className="lg:col-span-2 bg-white p-6 rounded-2xl border border-outline-variant space-y-6 shadow-sm">
          <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider flex items-center gap-2 border-b border-slate-100 pb-3">
            <Sliders className="w-4 h-4 text-primary" /> Algorithm Parameter Controls
          </h3>

          <div className="space-y-4">
            <div className="space-y-2">
              <div className="flex justify-between items-center text-xs">
                <label className="font-bold text-on-surface">Target CPA Cap (₹)</label>
                <span className="font-mono text-primary font-bold">₹{targetCpa}</span>
              </div>
              <input
                type="range"
                min="50"
                max="1000"
                step="10"
                value={targetCpa}
                onChange={(e) => setTargetCpa(Number(e.target.value))}
                className="w-full h-2 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-primary"
              />
            </div>

            <div className="space-y-2">
              <div className="flex justify-between items-center text-xs">
                <label className="font-bold text-on-surface">Minimum Bid CPM Floor (₹)</label>
                <span className="font-mono text-indigo-600 font-bold">₹{cpmFloor}</span>
              </div>
              <input
                type="range"
                min="100"
                max="1500"
                step="50"
                value={cpmFloor}
                onChange={(e) => setCpmFloor(Number(e.target.value))}
                className="w-full h-2 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-primary"
              />
            </div>

            <div className="space-y-2">
              <div className="flex justify-between items-center text-xs">
                <label className="font-bold text-on-surface">Max p99 Latency SLA (ms)</label>
                <span className="font-mono text-emerald-600 font-bold">{p99Target} ms</span>
              </div>
              <input
                type="range"
                min="1.0"
                max="10.0"
                step="0.5"
                value={p99Target}
                onChange={(e) => setP99Target(Number(e.target.value))}
                className="w-full h-2 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-primary"
              />
            </div>
          </div>
        </div>

        {/* Projected Simulation Yield Output */}
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
          <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider border-b border-slate-100 pb-3">Projected ROAS Yield</h3>
          <div className="space-y-3">
            <div className="p-4 bg-emerald-50 border border-emerald-200 rounded-xl space-y-1 text-center">
              <span className="text-[10px] font-bold text-emerald-800 uppercase">Estimated ROAS Multiplier</span>
              <p className="text-3xl font-extrabold font-mono text-emerald-700">4.82x</p>
              <p className="text-[10px] text-emerald-600 font-semibold flex items-center justify-center gap-1">
                <CheckCircle2 className="w-3.5 h-3.5" /> +14.2% yield improvement
              </p>
            </div>

            <div className="space-y-2 text-xs text-secondary font-mono pt-2">
              <div className="flex justify-between"><span>Est. Daily Conversions:</span><strong className="text-on-surface">1,480</strong></div>
              <div className="flex justify-between"><span>Win-Rate Ratio:</span><strong className="text-on-surface">88.4%</strong></div>
              <div className="flex justify-between"><span>Est. Daily Spend:</span><strong className="text-on-surface">₹12,450</strong></div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
