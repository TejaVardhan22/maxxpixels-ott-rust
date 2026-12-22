import { Campaign, AdCreative, RTBAuctionLog, AudienceSegment, OrganizationMember, ApiKey, User, PaymentMethod, Invoice, AdPlan } from '../types';

export const mockUser: User = {
  id: 'usr_nike_01',
  name: 'Nike Enterprise Manager',
  email: 'nike.admin@maxads.com',
  organization: 'Nike Global',
  role: 'admin',
  avatarUrl: 'NK'
};

export const mockAdPlans: AdPlan[] = [
  {
    id: 'plan_1k',
    name: '1,000 Ads Impression Plan',
    adQuantity: 1000,
    price: 500,
    discountPercent: 0,
    description: 'Ideal for local launches & small test campaigns.',
    badge: 'STARTER'
  },
  {
    id: 'plan_10k',
    name: '10,000 Ads Impression Plan',
    adQuantity: 10000,
    price: 4500,
    discountPercent: 10,
    description: 'Popular choice for regional growth & brand awareness.',
    badge: 'POPULAR (10% OFF)'
  },
  {
    id: 'plan_50k',
    name: '50,000 Ads Impression Plan',
    adQuantity: 50000,
    price: 20000,
    discountPercent: 20,
    description: 'Enterprise scale high-volume RTB bidding flight.',
    badge: 'BEST VALUE (20% OFF)'
  }
];

export const mockCampaigns: Campaign[] = [
  {
    id: 'cmp_sum_01',
    name: 'Summer Sale 2026 - US & EU',
    advertiserName: 'Nike Global Media',
    advertiserEmail: 'ads@nike.com',
    status: 'Active',
    approvalStatus: 'APPROVED',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '08:00 - 23:00',
    spend: 12450.00,
    impressions: 2978470,
    clicks: 101863,
    conversions: 4120,
    ctr: 3.42,
    cpm: 4.18,
    cpc: 0.12,
    cpa: 3.02,
    roas: 4.8,
    objective: 'Conversions',
    dailyBudget: 1500,
    startDate: '2026-06-01',
    submissionDate: '2026-05-28'
  },
  {
    id: 'cmp_fall_02',
    name: 'Fall Preview - Video Pre-roll',
    advertiserName: 'Adidas Originals',
    advertiserEmail: 'campaigns@adidas.com',
    status: 'Active',
    approvalStatus: 'APPROVED',
    scheduleType: 'SPECIFIC_PERIOD',
    spend: 8210.30,
    impressions: 922500,
    clicks: 47232,
    conversions: 1840,
    ctr: 5.12,
    cpm: 8.90,
    cpc: 0.17,
    cpa: 4.46,
    roas: 3.2,
    objective: 'Brand Awareness',
    dailyBudget: 1000,
    totalBudget: 25000,
    startDate: '2026-08-01',
    endDate: '2026-08-31',
    submissionDate: '2026-07-29'
  },
  {
    id: 'cmp_pend_03',
    name: 'Diwali Festive Mega Launch',
    advertiserName: 'Puma India Retail',
    advertiserEmail: 'mktg@puma.co.in',
    status: 'Pending Approval',
    approvalStatus: 'PENDING',
    scheduleType: 'SPECIFIC_PERIOD',
    spend: 0.00,
    impressions: 0,
    clicks: 0,
    conversions: 0,
    ctr: 0.00,
    cpm: 5.20,
    cpc: 0.15,
    cpa: 4.00,
    roas: 0.0,
    objective: 'Conversions',
    dailyBudget: 3500,
    totalBudget: 50000,
    startDate: '2026-10-15',
    endDate: '2026-11-05',
    submissionDate: '2026-08-03'
  },
  {
    id: 'cmp_retag_04',
    name: 'Continuous Dynamic Retargeting',
    advertiserName: 'TechGadgets Direct',
    advertiserEmail: 'adops@techgadgets.io',
    status: 'Learning',
    approvalStatus: 'APPROVED',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '24/7 Continuous',
    spend: 3405.00,
    impressions: 523840,
    clicks: 43980,
    conversions: 822,
    ctr: 8.40,
    cpm: 6.50,
    cpc: 0.08,
    cpa: 4.14,
    roas: 5.4,
    objective: 'Conversions',
    dailyBudget: 800,
    startDate: '2026-06-15',
    submissionDate: '2026-06-12'
  }
];

export const mockCreatives: AdCreative[] = [
  {
    id: 'cr_9f82a10b',
    name: 'Summer Air Max Hero Banner',
    advertiserName: 'Nike Global Media',
    advertiserEmail: 'ads@nike.com',
    format: 'Display Banner',
    dimensions: '1200x628',
    status: 'APPROVED',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '08:00 - 22:00',
    startDate: '2026-06-01',
    dailyBudget: 1500,
    submissionDate: '2026-05-29',
    ctr: 3.42,
    cpm: 4.18,
    imageUrl: 'https://lh3.googleusercontent.com/aida-public/AB6AXuBIJ5FxVGs5px2l2Wzcu0d0WGdybx_zMfPAPilniOF5QOzUZCfQJCox6Bu5Wdv2I-kCmB3lnJuiryyIgCws9HqAjC1ym9onSJKHBFjWLNktv6wEBiu55RSw3l7-HtYEWs_0-uhRK2FoNieXChc5z42Nfi9MujU9cbY1z6tWzGLLWUvf8zo11AEjAzm6Zd-MDmXIMhz4DgVpuZwSk0gA37d5LtB9nSJWsoAt7NzTDwl670A9dAkIDh-SRA',
    destinationUrl: 'https://www.nike.com/airmax'
  },
  {
    id: 'cr_pend_89a',
    name: 'Cyber Flash Sale 30-Sec Video',
    advertiserName: 'Samsung Electronics',
    advertiserEmail: 'ad-approval@samsung.com',
    format: 'Video Pre-roll',
    dimensions: '16:9 HD Video',
    status: 'PENDING',
    scheduleType: 'SPECIFIC_PERIOD',
    startDate: '2026-08-15',
    endDate: '2026-08-25',
    dailyBudget: 4000,
    totalBudget: 40000,
    submissionDate: '2026-08-03',
    ctr: 0,
    cpm: 9.50,
    imageUrl: 'https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?auto=format&fit=crop&w=600&q=80',
    destinationUrl: 'https://www.samsung.com/galaxy'
  },
  {
    id: 'cr_pend_92b',
    name: 'Interactive 3D Apparel Fitter',
    advertiserName: 'Zara Fashion Group',
    advertiserEmail: 'marketing@zara.com',
    format: 'HTML5 Rich Media',
    dimensions: 'Responsive 3D',
    status: 'PENDING',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '09:00 - 21:00',
    startDate: '2026-08-05',
    dailyBudget: 2500,
    submissionDate: '2026-08-03',
    ctr: 0,
    cpm: 7.80,
    imageUrl: 'https://images.unsplash.com/photo-1441986300917-64674bd600d8?auto=format&fit=crop&w=600&q=80',
    destinationUrl: 'https://www.zara.com/new-collection'
  },
  {
    id: 'cr_8c71b04f',
    name: 'Fall Preview Pre-Roll Video',
    advertiserName: 'Adidas Originals',
    advertiserEmail: 'campaigns@adidas.com',
    format: 'Video Pre-roll',
    dimensions: '16:9 HD Video',
    status: 'APPROVED',
    scheduleType: 'SPECIFIC_PERIOD',
    startDate: '2026-08-01',
    endDate: '2026-08-31',
    dailyBudget: 1000,
    submissionDate: '2026-07-30',
    ctr: 5.12,
    cpm: 8.90,
    imageUrl: 'https://lh3.googleusercontent.com/aida-public/AB6AXuD73c6LdCRW2uLy4NmeMw77CTOjbELwZYhyYWTojrOT3dQOFFXOMPR5D5221ipRgypTa1q4OPcu4-fWUrGRO__pl8bGzTDbrKG5RxwE86wfe-g_Z9GbybddRDvLX7JkYAanvnp6-2Mgn3jS4ZY9JKpK-52qecFOvnAfqKhcv4aJMrz6mZezS2HnKFzZePGPIudx4nQ9qACjzO732VIuCNOGvv-5X58jgnL4YDRCY7OFXjAPniiEhqhotA',
    destinationUrl: 'https://www.adidas.com/fall-collection'
  },
  {
    id: 'cr_rej_44x',
    name: 'Crypto Instant Wealth Promo Banner',
    advertiserName: 'Unverified Advertiser',
    advertiserEmail: 'contact@unknown-crypto.biz',
    format: 'Display Banner',
    dimensions: '300x250',
    status: 'REJECTED',
    scheduleType: 'DAILY_RUN',
    startDate: '2026-08-01',
    dailyBudget: 10000,
    submissionDate: '2026-08-02',
    rejectionReason: 'Violates financial safety policy and unverified advertiser background.',
    ctr: 0,
    cpm: 12.00,
    imageUrl: 'https://images.unsplash.com/photo-1621416894569-0f39ed31d247?auto=format&fit=crop&w=600&q=80'
  }
];

export const mockRTBLogs: RTBAuctionLog[] = [
  {
    id: 'log_01',
    timestamp: '21:25:48.102',
    bidId: 'auc_9f82a10b',
    campaign: 'Nike Global - Summer Air Max',
    format: '300x250 Banner',
    bidCpm: 4.50,
    clearedCpm: 4.12,
    estimatedCpc: 0.12,
    nodeRegion: 'us-east-1a',
    latencyMs: 2.4,
    status: 'WINNER'
  },
  {
    id: 'log_02',
    timestamp: '21:25:48.118',
    bidId: 'auc_8c71b04f',
    campaign: 'Nike Global - Fall Video',
    format: '16:9 Video',
    bidCpm: 9.10,
    clearedCpm: 8.85,
    estimatedCpc: 0.17,
    nodeRegion: 'us-west-2b',
    latencyMs: 3.1,
    status: 'WINNER'
  },
  {
    id: 'log_03',
    timestamp: '21:25:48.140',
    bidId: 'auc_7a60d92e',
    campaign: 'Nike Global - Retargeting',
    format: '728x90 Leaderboard',
    bidCpm: 2.80,
    clearedCpm: 2.80,
    estimatedCpc: 0.08,
    nodeRegion: 'eu-central-1',
    latencyMs: 4.2,
    status: 'OUTBID'
  }
];

export const mockAudiences: AudienceSegment[] = [
  {
    id: 'aud_01',
    name: 'High-Intent Athletic Buyers - US & EU',
    reach: 4820000,
    interests: ['Marathon Runners', 'Athletic Apparel', 'Fitness Apps'],
    ageMin: 18,
    ageMax: 44,
    genders: 'All Genders',
    geography: ['US', 'UK', 'DE', 'FR']
  },
  {
    id: 'aud_02',
    name: 'Sneakerhead Collector Retargeting',
    reach: 1250000,
    interests: ['Sneaker Releases', 'Streetwear Culture', 'Limited Edition'],
    ageMin: 16,
    ageMax: 35,
    genders: 'All Genders',
    geography: ['US', 'CA', 'JP']
  }
];

export const mockTeamMembers: OrganizationMember[] = [
  {
    id: 'mem_01',
    name: 'Sarah Chen',
    email: 'sarah.chen@nike.com',
    role: 'Lead MaxAds Engineer',
    status: 'Active',
    lastActive: '2 mins ago'
  },
  {
    id: 'mem_02',
    name: 'Marcus Vance',
    email: 'marcus.v@nike.com',
    role: 'Campaign Strategist',
    status: 'Active',
    lastActive: '1 hour ago'
  },
  {
    id: 'mem_03',
    name: 'Elena Rostova',
    email: 'elena.r@nike.com',
    role: 'Media Buyer',
    status: 'Pending',
    lastActive: 'Invited 1 day ago'
  }
];

export const mockApiKeys: ApiKey[] = [
  {
    id: 'key_01',
    name: 'Production Server RTB Node',
    keyPrefix: 'maxads_live_pk_9f82...',
    createdAt: '2026-01-15',
    lastUsed: 'Just now'
  },
  {
    id: 'key_02',
    name: 'Reporting Pipeline Integration',
    keyPrefix: 'maxads_live_pk_4c10...',
    createdAt: '2026-03-01',
    lastUsed: '12 mins ago'
  }
];

export const mockPaymentMethods: PaymentMethod[] = [
  {
    id: 'pm_01',
    brand: 'visa',
    last4: '4242',
    expMonth: 9,
    expYear: 2028,
    holderName: 'Nike Global Admin',
    isPrimary: true
  },
  {
    id: 'pm_02',
    brand: 'mastercard',
    last4: '8812',
    expMonth: 12,
    expYear: 2027,
    holderName: 'Nike Global Corporate',
    isPrimary: false
  }
];

export const mockInvoices: Invoice[] = [
  {
    id: 'inv_neft_991',
    invoiceNumber: 'INV-2026-0803',
    date: '2026-08-03',
    amount: 25000.00,
    status: 'Pending Admin Verification',
    paymentMethod: 'NEFT / RTGS Wire Transfer',
    paymentMethodCategory: 'NEFT',
    advertiserName: 'Nike Global Media',
    description: 'Prepaid Wallet Credit Top-up (NEFT)',
    paymentDetails: {
      utrNumber: 'HDFCN26215984712',
      bankName: 'HDFC Bank Ltd',
      remitterName: 'Nike India Private Limited',
      submissionDate: '2026-08-03'
    }
  },
  {
    id: 'inv_upi_882',
    invoiceNumber: 'INV-2026-0802',
    date: '2026-08-03',
    amount: 10000.00,
    status: 'Pending Admin Verification',
    paymentMethod: 'Scanner UPI QR Payment',
    paymentMethodCategory: 'UPI_SCANNER',
    advertiserName: 'Puma Retail India',
    description: 'Campaign Budget Deposit (UPI)',
    paymentDetails: {
      upiTxnId: '421689510294',
      remitterName: 'Puma Mktg VPA',
      submissionDate: '2026-08-03'
    }
  },
  {
    id: 'inv_chq_773',
    invoiceNumber: 'INV-2026-0801',
    date: '2026-08-02',
    amount: 50000.00,
    status: 'Pending Admin Verification',
    paymentMethod: 'Corporate Cheque / Bank Draft',
    paymentMethodCategory: 'CHEQUE',
    advertiserName: 'Samsung Electronics',
    description: 'Q3 Enterprise Campaign Credit (Cheque)',
    paymentDetails: {
      chequeNumber: '004821',
      bankName: 'State Bank of India',
      chequeDate: '2026-08-01',
      remitterName: 'Samsung India Corp',
      submissionDate: '2026-08-02'
    }
  },
  {
    id: 'inv_01',
    invoiceNumber: 'INV-2026-0601',
    date: '2026-06-01',
    amount: 5000.00,
    status: 'Paid',
    paymentMethod: 'Visa ending in 4242',
    paymentMethodCategory: 'CARD',
    advertiserName: 'Nike Global Media',
    description: 'MaxAds Wallet Credit Top-up (₹)'
  },
  {
    id: 'inv_02',
    invoiceNumber: 'INV-2026-0515',
    date: '2026-05-15',
    amount: 2500.00,
    status: 'Paid',
    paymentMethod: 'Mastercard ending in 8812',
    paymentMethodCategory: 'CARD',
    advertiserName: 'Adidas Originals',
    description: 'Programmatic Ad Server Reservation (₹)'
  }
];
