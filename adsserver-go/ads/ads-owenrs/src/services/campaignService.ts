import { Campaign } from '../types';
import { mockCampaigns } from '../data/mockData';

export const campaignService = {
  async getCampaigns(): Promise<Campaign[]> {
    await new Promise((res) => setTimeout(res, 300));
    return mockCampaigns;
  },

  async createCampaign(data: Partial<Campaign>): Promise<Campaign> {
    await new Promise((res) => setTimeout(res, 500));
    
    const listRes = await apiClient.get('/advertisers');
    let advertiserId = "";
    if (listRes.data && listRes.data.length > 0) {
      advertiserId = listRes.data[0].id;
    } else {
      const advRes = await apiClient.post('/advertisers', {
        name: data.advertiserName || 'Nike Global Media',
        legal_name: (data.advertiserName || 'Nike Global Media') + ' LLC',
        status: 'ACTIVE',
        industry: 'Retail',
        website: 'https://nike.com',
        billing_email: data.advertiserEmail || 'ads@nike.com',
        timezone: 'UTC',
        currency: 'USD'
      });
      advertiserId = advRes.data.id;
    }

    const newCampaign: Campaign = {
      id: 'cmp_' + Date.now(),
      advertiserId: advertiserId,
      name: data.name || 'Untitled Campaign',
      advertiserName: data.advertiserName || 'Nike Global Media',
      advertiserEmail: data.advertiserEmail || 'ads@nike.com',
      status: 'Pending Approval',
      approvalStatus: 'PENDING',
      scheduleType: data.scheduleType || 'DAILY_RUN',
      dailyRunHours: data.dailyRunHours || '24/7 Continuous',
      spend: 0.00,
      impressions: 0,
      clicks: 0,
      conversions: 0,
      ctr: 0.00,
      cpm: 4.50,
      cpc: 0.12,
      cpa: 3.50,
      roas: 0.0,
      objective: data.objective || 'Conversions',
      dailyBudget: data.dailyBudget || 500,
      totalBudget: data.totalBudget,
      adQuantity: data.adQuantity || 1000,
      planName: data.planName || '1,000 Ads Plan',
      startDate: data.startDate || new Date().toISOString().split('T')[0],
      endDate: data.endDate,
      submissionDate: new Date().toISOString().split('T')[0]
    };
    mockCampaigns.unshift(newCampaign);
    return newCampaign;
  },

  async approveCampaign(id: string): Promise<Campaign> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCampaigns.findIndex((c) => c.id === id);
    if (index === -1) throw new Error('Campaign not found');
    mockCampaigns[index].approvalStatus = 'APPROVED';
    mockCampaigns[index].status = 'Active';
    delete mockCampaigns[index].rejectionReason;
    return mockCampaigns[index];
  },

  async rejectCampaign(id: string, reason: string): Promise<Campaign> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCampaigns.findIndex((c) => c.id === id);
    if (index === -1) throw new Error('Campaign not found');
    mockCampaigns[index].approvalStatus = 'REJECTED';
    mockCampaigns[index].status = 'Rejected';
    mockCampaigns[index].rejectionReason = reason;
    return mockCampaigns[index];
  }
};
