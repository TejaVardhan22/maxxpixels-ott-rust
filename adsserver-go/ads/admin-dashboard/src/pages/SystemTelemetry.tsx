import React, { useEffect, useState } from 'react';
import {
  Activity,
  Server,
  Zap,
  Globe,
  Cpu,
  HardDrive,
  RefreshCw,
  Power
} from 'lucide-react';
import { adminService } from '../services/adminService';
import { SystemNodeMetric } from '../types';
import { useNotification } from '../context/NotificationContext';

export const SystemTelemetry: React.FC = () => {
  const { showToast } = useNotification();
  const [nodes, setNodes] = useState<SystemNodeMetric[]>([]);

  const loadNodes = async () => {
    try {
      const data = await adminService.getNodeMetrics();
      setNodes(data);
    } catch (err) {
      console.error(err);
      showToast('Error', 'Failed to load telemetry nodes', 'error');
    }
  };

  useEffect(() => {
    loadNodes();
    const interval = setInterval(loadNodes, 6000);
    return () => clearInterval(interval);
  }, []);

  const handleToggleNode = async (id: string, name: string) => {
    try {
      const updated = await adminService.toggleNodeStatus(id);
      showToast(
        'Node Status Toggled',
        `Node ${name} status is now ${updated.status}.`,
        updated.status === 'HEALTHY' ? 'success' : 'warning'
      );
      loadNodes();
    } catch (err) {
      showToast('Error', 'Failed to toggle node', 'error');
    }
  };

  const totalQPS = nodes.reduce((sum, n) => sum + n.qps, 0);
  const avgLatency = (nodes.reduce((sum, n) => sum + n.latencyMs, 0) / (nodes.length || 1)).toFixed(1);

  return (
    <div className="space-y-6 pb-12">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="px-2.5 py-1 bg-indigo-500/20 text-indigo-400 text-xs font-bold rounded-full border border-indigo-500/30 font-mono">
              Infrastructure Telemetry
            </span>
            <span className="text-xs text-slate-400 font-mono">RTB Core Cluster Monitor</span>
          </div>
          <h1 className="text-2xl font-extrabold text-white mt-1">Auction Node Latency & Load</h1>
          <p className="text-sm text-slate-400">
            Real-time auction worker cluster health, RTB bid response latencies, and regional load metrics.
          </p>
        </div>

        <button
          onClick={loadNodes}
          className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 font-bold text-xs rounded-xl border border-slate-700 transition-all flex items-center gap-2 self-start md:self-auto"
        >
          <RefreshCw className="w-3.5 h-3.5 text-indigo-400" />
          Refresh Metrics
        </button>
      </div>

      {/* Cluster KPI Summary */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="glass-panel p-5 rounded-2xl border border-slate-800">
          <div className="flex items-center justify-between text-slate-400 text-xs font-bold uppercase font-mono">
            <span>Global QPS Load</span>
            <Zap className="w-4 h-4 text-amber-400" />
          </div>
          <span className="text-3xl font-black text-white font-mono mt-3 block">
            {totalQPS.toLocaleString()} req/s
          </span>
          <span className="text-[11px] text-slate-400 mt-1 block">Across {nodes.length} regional clusters</span>
        </div>

        <div className="glass-panel p-5 rounded-2xl border border-slate-800">
          <div className="flex items-center justify-between text-slate-400 text-xs font-bold uppercase font-mono">
            <span>Average Cluster Latency</span>
            <Activity className="w-4 h-4 text-indigo-400" />
          </div>
          <span className="text-3xl font-black text-white font-mono mt-3 block">{avgLatency} ms</span>
          <span className="text-[11px] text-emerald-400 mt-1 block font-mono">Sub-50ms SLA Compliant</span>
        </div>

        <div className="glass-panel p-5 rounded-2xl border border-slate-800">
          <div className="flex items-center justify-between text-slate-400 text-xs font-bold uppercase font-mono">
            <span>Active Worker Threads</span>
            <Server className="w-4 h-4 text-sky-400" />
          </div>
          <span className="text-3xl font-black text-white font-mono mt-3 block">
            {nodes.reduce((sum, n) => sum + n.activeWorkers, 0)} Threads
          </span>
          <span className="text-[11px] text-slate-400 mt-1 block font-mono">Auto-scaled dynamic pool</span>
        </div>
      </div>

      {/* Node Cards List */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {nodes.map((node) => (
          <div
            key={node.id}
            className="glass-panel p-6 rounded-2xl border border-slate-800 space-y-4 hover:border-slate-700 transition-all"
          >
            <div className="flex items-start justify-between">
              <div>
                <div className="flex items-center gap-2">
                  <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 font-mono text-[10px] font-bold border border-slate-700">
                    {node.id}
                  </span>
                  <span
                    className={`px-2.5 py-0.5 rounded text-[10px] font-bold font-mono ${
                      node.status === 'HEALTHY'
                        ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20'
                        : node.status === 'DEGRADED'
                        ? 'bg-rose-500/10 text-rose-400 border border-rose-500/20'
                        : 'bg-amber-500/10 text-amber-400 border border-amber-500/20'
                    }`}
                  >
                    {node.status}
                  </span>
                </div>
                <h3 className="text-base font-bold text-white mt-1">{node.nodeName}</h3>
                <p className="text-xs text-slate-400 font-mono flex items-center gap-1.5 mt-0.5">
                  <Globe className="w-3.5 h-3.5 text-indigo-400" />
                  {node.region}
                </p>
              </div>

              <button
                onClick={() => handleToggleNode(node.id, node.nodeName)}
                className={`p-2 rounded-xl border text-xs font-bold transition-colors ${
                  node.status === 'HEALTHY'
                    ? 'bg-slate-800 hover:bg-rose-500/10 text-slate-300 hover:text-rose-400 border-slate-700'
                    : 'bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 border-emerald-500/30'
                }`}
                title="Toggle Maintenance Mode"
              >
                <Power className="w-4 h-4" />
              </button>
            </div>

            {/* Metrics Breakdown */}
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 p-3.5 rounded-xl bg-slate-950/80 border border-slate-800/80 text-xs font-mono">
              <div>
                <span className="text-slate-500 block text-[10px]">LATENCY</span>
                <span className="font-bold text-indigo-400 text-sm">{node.latencyMs} ms</span>
              </div>
              <div>
                <span className="text-slate-500 block text-[10px]">QPS</span>
                <span className="font-bold text-white text-sm">{node.qps.toLocaleString()}</span>
              </div>
              <div>
                <span className="text-slate-500 block text-[10px]">WIN RATE</span>
                <span className="font-bold text-emerald-400 text-sm">{node.auctionWinRate}%</span>
              </div>
              <div>
                <span className="text-slate-500 block text-[10px]">WORKERS</span>
                <span className="font-bold text-slate-200 text-sm">{node.activeWorkers}</span>
              </div>
            </div>

            {/* CPU & Memory Progress Bars */}
            <div className="space-y-2 pt-2 border-t border-slate-800/80 text-xs font-mono">
              <div>
                <div className="flex justify-between text-[11px] text-slate-400 mb-1">
                  <span className="flex items-center gap-1">
                    <Cpu className="w-3 h-3 text-amber-400" /> CPU Utilization
                  </span>
                  <span>{node.cpuUsagePercent}%</span>
                </div>
                <div className="w-full h-1.5 bg-slate-950 rounded-full overflow-hidden border border-slate-800">
                  <div
                    className={`h-full transition-all duration-500 ${
                      node.cpuUsagePercent > 80 ? 'bg-rose-500' : 'bg-amber-500'
                    }`}
                    style={{ width: `${node.cpuUsagePercent}%` }}
                  ></div>
                </div>
              </div>

              <div>
                <div className="flex justify-between text-[11px] text-slate-400 mb-1">
                  <span className="flex items-center gap-1">
                    <HardDrive className="w-3 h-3 text-sky-400" /> RAM Memory Usage
                  </span>
                  <span>{node.memUsagePercent}%</span>
                </div>
                <div className="w-full h-1.5 bg-slate-950 rounded-full overflow-hidden border border-slate-800">
                  <div
                    className={`h-full transition-all duration-500 ${
                      node.memUsagePercent > 80 ? 'bg-rose-500' : 'bg-sky-500'
                    }`}
                    style={{ width: `${node.memUsagePercent}%` }}
                  ></div>
                </div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
