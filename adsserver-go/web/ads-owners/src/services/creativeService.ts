import { AdCreative } from '../types';
import { mockCreatives } from '../data/mockData';
import { apiClient } from './apiClient';

export const creativeService = {
  async getCreatives(): Promise<AdCreative[]> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 300));
      return mockCreatives;
    }

    const response = await apiClient.get('/creatives');
    return response.data.map((c: any) => {
      let format: AdCreative['format'] = 'Display Banner';
      if (c.type === 'VIDEO') format = 'Video Pre-roll';
      else if (c.type === 'HTML5') format = 'HTML5 Rich Media';
      else if (c.type === 'NATIVE') format = 'Native Card';

      const w = c.width || 300;
      const h = c.height || 250;

      return {
        id: c.id,
        name: c.name,
        advertiserName: 'Nike Global Media',
        advertiserEmail: 'ads@nike.com',
        format,
        dimensions: `${w}x${h}`,
        status: c.approval_status || 'APPROVED',
        scheduleType: 'DAILY_RUN',
        dailyRunHours: '24/7 Continuous',
        startDate: c.created_at ? c.created_at.split('T')[0] : new Date().toISOString().split('T')[0],
        dailyBudget: 1000,
        imageUrl: c.asset_url || '',
        destinationUrl: c.destination_url || '',
        ctr: 0,
        cpm: 4.20
      };
    });
  },

  async uploadFile(file: File): Promise<string> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      return URL.createObjectURL(file);
    }
    const formData = new FormData();
    formData.append('file', file);
    const response = await apiClient.post('/creatives/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
    return response.data.asset_url;
  },

  async uploadCreative(
    name: string,
    format: AdCreative['format'],
    dimensions: string,
    customImageUrl?: string,
    options?: {
      scheduleType?: AdCreative['scheduleType'];
      dailyRunHours?: string;
      startDate?: string;
      endDate?: string;
      dailyBudget?: number;
      totalBudget?: number;
      advertiserName?: string;
      advertiserEmail?: string;
      destinationUrl?: string;
    }
  ): Promise<AdCreative> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    const fallbackImage =
      format === 'Video Pre-roll'
        ? 'https://lh3.googleusercontent.com/aida-public/AB6AXuD73c6LdCRW2uLy4NmeMw77CTOjbELwZYhyYWTojrOT3dQOFFXOMPR5D5221ipRgypTa1q4OPcu4-fWUrGRO__pl8bGzTDbrKG5RxwE86wfe-g_Z9GbybddRDvLX7JkYAanvnp6-2Mgn3jS4ZY9JKpK-52qecFOvnAfqKhcv4aJMrz6mZezS2HnKFzZePGPIudx4nQ9qACjzO732VIuCNOGvv-5X58jgnL4YDRCY7OFXjAPniiEhqhotA'
        : format === 'HTML5 Rich Media'
        ? 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=600&q=80'
        : 'https://lh3.googleusercontent.com/aida-public/AB6AXuBIJ5FxVGs5px2l2Wzcu0d0WGdybx_zMfPAPilniOF5QOzUZCfQJCox6Bu5Wdv2I-kCmB3lnJuiryyIgCws9HqAjC1ym9onSJKHBFjWLNktv6wEBiu55RSw3l7-HtYEWs_0-uhRK2FoNieXChc5z42Nfi9MujU9cbY1z6tWzGLLWUvf8zo11AEjAzm6Zd-MDmXIMhz4DgVpuZwSk0gA37d5LtB9nSJWsoAt7NzTDwl670A9dAkIDh-SRA';

    const assetUrl = customImageUrl || fallbackImage;

    if (isMock) {
      await new Promise((res) => setTimeout(res, 500));
      const newCreative: AdCreative = {
        id: 'cr_' + Math.random().toString(36).substring(2, 10),
        name,
        format,
        dimensions,
        status: 'PENDING',
        scheduleType: options?.scheduleType || 'DAILY_RUN',
        dailyRunHours: options?.dailyRunHours || '24/7 Continuous',
        startDate: options?.startDate || new Date().toISOString().split('T')[0],
        endDate: options?.endDate,
        dailyBudget: options?.dailyBudget || 1000,
        totalBudget: options?.totalBudget,
        advertiserName: options?.advertiserName || 'Nike Global Media',
        advertiserEmail: options?.advertiserEmail || 'ads@nike.com',
        submissionDate: new Date().toISOString().split('T')[0],
        destinationUrl: options?.destinationUrl || 'https://www.nike.com',
        ctr: 0,
        cpm: Number((3.5 + Math.random() * 5.0).toFixed(2)),
        imageUrl: assetUrl
      };
      mockCreatives.unshift(newCreative);
      return newCreative;
    }

    // 1. Create advertiser
    const advRes = await apiClient.post('/advertisers', {
      name: options?.advertiserName || 'Nike Global Media',
      legal_name: options?.advertiserName || 'Nike Global Media LLC',
      status: 'ACTIVE',
      industry: 'Retail',
      website: 'https://nike.com',
      billing_email: options?.advertiserEmail || 'ads@nike.com',
      timezone: 'UTC',
      currency: 'USD'
    });
    const advertiserId = advRes.data.id;

    // 2. Parse dimensions
    const parts = dimensions.toLowerCase().split('x');
    const width = parts.length > 0 ? parseInt(parts[0]) || 300 : 300;
    const height = parts.length > 1 ? parseInt(parts[1]) || 250 : 250;

    let type = 'IMAGE';
    if (format === 'Video Pre-roll') type = 'VIDEO';
    else if (format === 'HTML5 Rich Media') type = 'HTML5';
    else if (format === 'Native Card') type = 'NATIVE';

    // 3. Create creative
    const creativePayload = {
      advertiser_id: advertiserId,
      name,
      type,
      status: 'ACTIVE',
      asset_url: assetUrl,
      destination_url: options?.destinationUrl || 'https://www.nike.com',
      width,
      height,
      approval_status: 'APPROVED'
    };

    const response = await apiClient.post('/creatives', creativePayload);
    const c = response.data;

    return {
      id: c.id,
      name: c.name,
      advertiserName: options?.advertiserName,
      advertiserEmail: options?.advertiserEmail,
      format,
      dimensions,
      status: 'APPROVED',
      scheduleType: options?.scheduleType || 'DAILY_RUN',
      dailyRunHours: options?.dailyRunHours || '24/7 Continuous',
      startDate: options?.startDate || new Date().toISOString().split('T')[0],
      dailyBudget: options?.dailyBudget || 1000,
      imageUrl: c.asset_url,
      destinationUrl: c.destination_url,
      ctr: 0,
      cpm: 4.20
    };
  },

  async approveCreative(id: string): Promise<AdCreative> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCreatives.findIndex((c) => c.id === id);
    if (index === -1) throw new Error('Creative not found');
    mockCreatives[index].status = 'APPROVED';
    delete mockCreatives[index].rejectionReason;
    return mockCreatives[index];
  },

  async rejectCreative(id: string, reason: string): Promise<AdCreative> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCreatives.findIndex((c) => c.id === id);
    if (index === -1) throw new Error('Creative not found');
    mockCreatives[index].status = 'REJECTED';
    mockCreatives[index].rejectionReason = reason;
    return mockCreatives[index];
  },

  async updateCreative(id: string, updates: Partial<AdCreative>): Promise<AdCreative> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCreatives.findIndex((c) => c.id === id);
    if (index === -1) throw new Error('Creative not found');

    mockCreatives[index] = { ...mockCreatives[index], ...updates };
    return mockCreatives[index];
  },

  async deleteCreative(id: string): Promise<boolean> {
    await new Promise((res) => setTimeout(res, 300));
    const index = mockCreatives.findIndex((c) => c.id === id);
    if (index !== -1) {
      mockCreatives.splice(index, 1);
      return true;
    }
    return false;
  }
};
