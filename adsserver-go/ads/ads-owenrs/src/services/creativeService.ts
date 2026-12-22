import { AdCreative } from '../types';
import { mockCreatives } from '../data/mockData';

export const creativeService = {
  async getCreatives(): Promise<AdCreative[]> {
    await new Promise((res) => setTimeout(res, 300));
    return mockCreatives;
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
    await new Promise((res) => setTimeout(res, 500));
    
    const fallbackImage =
      format === 'Video Pre-roll'
        ? 'https://lh3.googleusercontent.com/aida-public/AB6AXuD73c6LdCRW2uLy4NmeMw77CTOjbELwZYhyYWTojrOT3dQOFFXOMPR5D5221ipRgypTa1q4OPcu4-fWUrGRO__pl8bGzTDbrKG5RxwE86wfe-g_Z9GbybddRDvLX7JkYAanvnp6-2Mgn3jS4ZY9JKpK-52qecFOvnAfqKhcv4aJMrz6mZezS2HnKFzZePGPIudx4nQ9qACjzO732VIuCNOGvv-5X58jgnL4YDRCY7OFXjAPniiEhqhotA'
        : format === 'HTML5 Rich Media'
        ? 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=600&q=80'
        : 'https://lh3.googleusercontent.com/aida-public/AB6AXuBIJ5FxVGs5px2l2Wzcu0d0WGdybx_zMfPAPilniOF5QOzUZCfQJCox6Bu5Wdv2I-kCmB3lnJuiryyIgCws9HqAjC1ym9onSJKHBFjWLNktv6wEBiu55RSw3l7-HtYEWs_0-uhRK2FoNieXChc5z42Nfi9MujU9cbY1z6tWzGLLWUvf8zo11AEjAzm6Zd-MDmXIMhz4DgVpuZwSk0gA37d5LtB9nSJWsoAt7NzTDwl670A9dAkIDh-SRA';

    const newCreative: AdCreative = {
      id: 'cr_' + Math.random().toString(36).substring(2, 10),
      name,
      format,
      dimensions,
      status: 'PENDING', // Default to submitted for admin approval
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
      imageUrl: customImageUrl || fallbackImage
    };

    mockCreatives.unshift(newCreative);
    return newCreative;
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
