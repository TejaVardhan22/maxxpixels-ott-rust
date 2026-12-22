import { RTBAuctionLog } from '../types';
import { mockRTBLogs } from '../data/mockData';

export const telemetryService = {
  async getInitialLogs(): Promise<RTBAuctionLog[]> {
    await new Promise((res) => setTimeout(res, 300));
    return mockRTBLogs;
  },

  generateLiveBidLog(): RTBAuctionLog {
    const now = new Date();
    const timestamp =
      now.toTimeString().split(' ')[0] +
      '.' +
      now.getMilliseconds().toString().padStart(3, '0');

    const campaigns = [
      'Nike Global - Summer Air Max',
      'Nike Global - Fall Video',
      'Nike Global - Retargeting',
      'Nike Global - APAC Growth'
    ];

    const formats = ['300x250 Banner', '16:9 Video', '728x90 Leaderboard', 'Native Card'];
    const regions = ['us-east-1a', 'us-west-2b', 'eu-central-1', 'ap-northeast-1'];

    const campaign = campaigns[Math.floor(Math.random() * campaigns.length)];
    const format = formats[Math.floor(Math.random() * formats.length)];
    const region = regions[Math.floor(Math.random() * regions.length)];

    const bidCpm = Number((3.0 + Math.random() * 6.5).toFixed(2));
    const clearedCpm = Number((bidCpm * (0.88 + Math.random() * 0.1)).toFixed(2));
    const estimatedCpc = Number((0.08 + Math.random() * 0.12).toFixed(2));
    const latencyMs = Number((1.8 + Math.random() * 4.5).toFixed(1));

    const statusRoll = Math.random();
    const status: RTBAuctionLog['status'] =
      statusRoll > 0.3 ? 'WINNER' : statusRoll > 0.1 ? 'OUTBID' : 'FLOOR_UNMET';

    return {
      id: 'log_' + Date.now() + '_' + Math.floor(Math.random() * 1000),
      timestamp,
      bidId: 'auc_' + Math.random().toString(36).substring(2, 10),
      campaign,
      format,
      bidCpm,
      clearedCpm,
      estimatedCpc,
      nodeRegion: region,
      latencyMs,
      status
    };
  }
};
