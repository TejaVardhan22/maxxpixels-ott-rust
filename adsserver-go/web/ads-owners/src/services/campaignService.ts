import { Campaign } from '../types';
import { mockCampaigns } from '../data/mockData';
import { apiClient } from './apiClient';

export const campaignService = {
  async getCampaigns(): Promise<Campaign[]> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 300));
      return mockCampaigns;
    }

    const response = await apiClient.get('/campaigns');
    // Map backend campaign format to frontend campaign format
    return response.data.map((c: any) => ({
      id: c.id,
      name: c.name,
      advertiserName: 'Nike Global Media',
      advertiserEmail: 'ads@nike.com',
      status: c.status === 'APPROVED' || c.status === 'ACTIVE' ? 'Active' : 'Pending Approval',
      approvalStatus: c.status === 'APPROVED' || c.status === 'ACTIVE' ? 'APPROVED' : 'PENDING',
      scheduleType: 'DAILY_RUN',
      dailyRunHours: '24/7 Continuous',
      spend: 0.00,
      impressions: 0,
      clicks: 0,
      conversions: 0,
      ctr: 0.00,
      cpm: 4.50,
      cpc: 0.12,
      cpa: 3.50,
      roas: 0.0,
      objective: c.objective || 'Conversions',
      dailyBudget: parseFloat(c.daily_budget) || 500,
      startDate: c.start_at ? c.start_at.split('T')[0] : new Date().toISOString().split('T')[0],
      endDate: c.end_at ? c.end_at.split('T')[0] : undefined
    }));
  },

  async createCampaign(data: Partial<Campaign>): Promise<Campaign> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 500));
      const newCampaign: Campaign = {
        id: 'cmp_' + Date.now(),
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
    }

    // 1. Get/Create a default advertiser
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

    // 2. Create the campaign
    const campaignPayload = {
      advertiser_id: advertiserId,
      name: data.name || 'Untitled Campaign',
      objective: data.objective || 'Conversions',
      status: 'APPROVED',
      start_at: data.startDate ? new Date(data.startDate).toISOString() : new Date().toISOString(),
      end_at: data.endDate ? new Date(data.endDate).toISOString() : new Date(Date.now() + 30*24*60*60*1000).toISOString(),
      daily_budget: String(data.dailyBudget || 500),
      total_budget: String(data.totalBudget || (data.dailyBudget ? data.dailyBudget * 30 : 15000)),
      currency: 'USD',
      bid_strategy: 'AUTO',
      billing_model: 'CPM',
      priority: 1,
      pacing_mode: 'STANDARD',
      timezone: 'UTC'
    };

    const response = await apiClient.post('/campaigns', campaignPayload);
    const c = response.data;

    return {
      id: c.id,
      name: c.name,
      advertiserName: data.advertiserName,
      advertiserEmail: data.advertiserEmail,
      status: 'Active',
      approvalStatus: 'APPROVED',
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
      objective: c.objective,
      dailyBudget: parseFloat(c.daily_budget),
      startDate: c.start_at.split('T')[0],
      endDate: c.end_at ? c.end_at.split('T')[0] : undefined
    };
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
