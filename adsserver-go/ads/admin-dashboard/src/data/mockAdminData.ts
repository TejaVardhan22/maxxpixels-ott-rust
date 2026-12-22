import {
  AdminUser,
  AdCreative,
  InvoicePayment,
  TenantAccount,
  SystemNodeMetric,
  AuditLogEntry,
  GlobalSystemConfig
} from '../types';

export const INITIAL_ADMIN_USER: AdminUser = {
  id: 'adm-001',
  name: 'Alex Vance',
  email: 'alex.vance@stitch-adserver.io',
  role: 'SUPER_ADMIN',
  avatarUrl: 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&q=80&w=250',
  department: 'Global Operations & Governance',
  permissions: ['APPROVE_ADS', 'VERIFY_PAYMENTS', 'MANAGE_TENANTS', 'SYSTEM_TELEMETRY', 'AUDIT_LOGS', 'SYSTEM_SETTINGS']
};

export const INITIAL_CREATIVES: AdCreative[] = [
  {
    id: 'CR-8921',
    name: 'Cyber Monday Promo 300x250',
    advertiserName: 'Apex Media Dynamics',
    advertiserEmail: 'billing@apexmedia.com',
    format: 'Display Banner',
    dimensions: '300x250',
    status: 'PENDING',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '08:00 - 22:00',
    startDate: '2026-08-05',
    endDate: '2026-08-20',
    dailyBudget: 450,
    totalBudget: 6750,
    adQuantity: 15,
    planName: 'Enterprise Growth Tier',
    submissionDate: '2026-08-03 14:15',
    ctr: 2.85,
    cpm: 4.20,
    imageUrl: 'https://images.unsplash.com/photo-1550745165-9bc0b252726f?auto=format&fit=crop&q=80&w=600',
    destinationUrl: 'https://apexmedia.example.com/cyber-deal',
    targetAudience: 'Tech Enthusiasts, 25-45, North America',
    complianceFlags: []
  },
  {
    id: 'CR-8922',
    name: 'Summer SaaS Launch Video',
    advertiserName: 'CloudSphere Tech',
    advertiserEmail: 'campaigns@cloudsphere.io',
    format: 'Video Pre-roll',
    dimensions: '1920x1080',
    status: 'PENDING',
    scheduleType: 'SPECIFIC_PERIOD',
    dailyRunHours: '24/7 Continuous',
    startDate: '2026-08-10',
    endDate: '2026-08-25',
    dailyBudget: 1200,
    totalBudget: 18000,
    adQuantity: 40,
    planName: 'Scale Up Pro Pack',
    submissionDate: '2026-08-03 12:40',
    ctr: 4.12,
    cpm: 12.50,
    imageUrl: 'https://images.unsplash.com/photo-1518770660439-4636190af475?auto=format&fit=crop&q=80&w=600',
    destinationUrl: 'https://cloudsphere.io/launch',
    targetAudience: 'DevOps Professionals, Global',
    complianceFlags: ['High Budget Review Required']
  },
  {
    id: 'CR-8923',
    name: 'FinTech Mobile App Install Interstitial',
    advertiserName: 'VaultPay Global',
    advertiserEmail: 'adops@vaultpay.app',
    format: 'HTML5 Rich Media',
    dimensions: '320x480',
    status: 'PENDING',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '06:00 - 23:00',
    startDate: '2026-08-04',
    endDate: '2026-08-31',
    dailyBudget: 800,
    totalBudget: 21600,
    adQuantity: 30,
    planName: 'Enterprise Growth Tier',
    submissionDate: '2026-08-03 11:05',
    ctr: 3.40,
    cpm: 8.90,
    imageUrl: 'https://images.unsplash.com/photo-1559526324-4b87b5e36e44?auto=format&fit=crop&q=80&w=600',
    destinationUrl: 'https://vaultpay.app/download',
    targetAudience: 'Mobile Banking Users, Europe',
    complianceFlags: ['Financial Services Disclosures Check']
  },
  {
    id: 'CR-8910',
    name: 'Automotive Electric SUV Banner',
    advertiserName: 'VoltMotors Inc',
    advertiserEmail: 'ads@voltmotors.com',
    format: 'Display Banner',
    dimensions: '728x90',
    status: 'APPROVED',
    scheduleType: 'SPECIFIC_PERIOD',
    dailyRunHours: '24/7 Continuous',
    startDate: '2026-08-01',
    endDate: '2026-08-15',
    dailyBudget: 600,
    totalBudget: 8400,
    adQuantity: 20,
    planName: 'Enterprise Growth Tier',
    submissionDate: '2026-08-02 09:30',
    ctr: 2.10,
    cpm: 5.40,
    imageUrl: 'https://images.unsplash.com/photo-1503376780353-7e6692767b70?auto=format&fit=crop&q=80&w=600',
    destinationUrl: 'https://voltmotors.com/suv'
  },
  {
    id: 'CR-8899',
    name: 'Unverified Crypto Airdrop Banner',
    advertiserName: 'MoonToken DAO',
    advertiserEmail: 'promo@moontoken.xyz',
    format: 'Native Card',
    dimensions: '600x400',
    status: 'REJECTED',
    scheduleType: 'DAILY_RUN',
    dailyRunHours: '12:00 - 20:00',
    startDate: '2026-08-01',
    endDate: '2026-08-10',
    dailyBudget: 250,
    totalBudget: 2250,
    adQuantity: 5,
    submissionDate: '2026-08-01 16:45',
    rejectionReason: 'Violates Section 4.2: Unauthorized crypto asset promotion without verified regulatory license.',
    ctr: 0.95,
    cpm: 2.10,
    imageUrl: 'https://images.unsplash.com/photo-1621416894569-0f39ed31d247?auto=format&fit=crop&q=80&w=600',
    destinationUrl: 'https://moontoken.xyz/airdrop'
  }
];

export const INITIAL_INVOICES: InvoicePayment[] = [
  {
    id: 'INV-2026-0881',
    invoiceNumber: 'INV-2026-0881',
    advertiserName: 'Apex Media Dynamics',
    advertiserEmail: 'billing@apexmedia.com',
    date: '2026-08-03',
    amount: 6750.00,
    status: 'Pending Admin Verification',
    paymentMethodCategory: 'NEFT',
    description: 'Enterprise Growth Tier - 15 Ad Slot Package',
    paymentDetails: {
      utrNumber: 'HDFCN26215984712',
      bankName: 'HDFC Bank',
      remitterName: 'Apex Media Dynamics Private Ltd',
      submissionDate: '2026-08-03 13:40',
      verificationNote: 'UTR matches bank statement deposit of $6,750 on Aug 3.'
    }
  },
  {
    id: 'INV-2026-0882',
    invoiceNumber: 'INV-2026-0882',
    advertiserName: 'CloudSphere Tech',
    advertiserEmail: 'campaigns@cloudsphere.io',
    date: '2026-08-03',
    amount: 18000.00,
    status: 'Pending Admin Verification',
    paymentMethodCategory: 'CHEQUE',
    description: 'Scale Up Pro Pack - 40 Video Pre-roll Slot Package',
    paymentDetails: {
      chequeNumber: 'CHQ-8849102',
      bankName: 'JPMorgan Chase Bank',
      remitterName: 'CloudSphere Technologies Inc',
      chequeDate: '2026-08-02',
      submissionDate: '2026-08-03 10:15',
      verificationNote: 'Physical cheque received by treasury team. Pending clearance confirmation.'
    }
  },
  {
    id: 'INV-2026-0883',
    invoiceNumber: 'INV-2026-0883',
    advertiserName: 'VaultPay Global',
    advertiserEmail: 'adops@vaultpay.app',
    date: '2026-08-02',
    amount: 5400.00,
    status: 'Pending Admin Verification',
    paymentMethodCategory: 'UPI_SCANNER',
    description: 'HTML5 Rich Media Campaign Placement',
    paymentDetails: {
      upiTxnId: 'UPI/621894102941/STITCH',
      remitterName: 'VaultPay Corp Operations',
      submissionDate: '2026-08-02 18:22'
    }
  },
  {
    id: 'INV-2026-0870',
    invoiceNumber: 'INV-2026-0870',
    advertiserName: 'VoltMotors Inc',
    advertiserEmail: 'ads@voltmotors.com',
    date: '2026-08-01',
    amount: 8400.00,
    status: 'Paid',
    paymentMethodCategory: 'CARD',
    description: 'Automotive SUV Display Placement',
    paymentDetails: {
      remitterName: 'VoltMotors Treasury',
      submissionDate: '2026-08-01 09:00'
    },
    verifiedBy: 'Alex Vance',
    verifiedAt: '2026-08-01 09:05'
  }
];

export const INITIAL_TENANTS: TenantAccount[] = [
  {
    id: 'TNT-101',
    name: 'Apex Media Dynamics',
    companyName: 'Apex Media Dynamics LLC',
    email: 'billing@apexmedia.com',
    status: 'Active',
    totalSpend: 142500,
    activeCampaigns: 4,
    accountManager: 'Sarah Jenkins',
    createdAt: '2025-11-12',
    creditLimit: 50000,
    complianceLevel: 'Tier 1 (Verified)'
  },
  {
    id: 'TNT-102',
    name: 'CloudSphere Tech',
    companyName: 'CloudSphere Technologies Inc',
    email: 'campaigns@cloudsphere.io',
    status: 'Active',
    totalSpend: 289000,
    activeCampaigns: 8,
    accountManager: 'Marcus Vance',
    createdAt: '2025-09-01',
    creditLimit: 100000,
    complianceLevel: 'Tier 1 (Verified)'
  },
  {
    id: 'TNT-103',
    name: 'VaultPay Global',
    companyName: 'VaultPay Financial Services',
    email: 'adops@vaultpay.app',
    status: 'Pending Verification',
    totalSpend: 34000,
    activeCampaigns: 2,
    accountManager: 'David Chen',
    createdAt: '2026-07-20',
    creditLimit: 25000,
    complianceLevel: 'Tier 2 (Standard)'
  },
  {
    id: 'TNT-104',
    name: 'MoonToken DAO',
    companyName: 'MoonToken Web3 Corp',
    email: 'promo@moontoken.xyz',
    status: 'Suspended',
    totalSpend: 4500,
    activeCampaigns: 0,
    accountManager: 'Unassigned',
    createdAt: '2026-07-28',
    creditLimit: 0,
    complianceLevel: 'High Risk'
  }
];

export const INITIAL_SYSTEM_NODES: SystemNodeMetric[] = [
  {
    id: 'ND-US-EAST-01',
    region: 'us-east-1 (N. Virginia)',
    nodeName: 'Ad-Auction-Worker-Alpha',
    status: 'HEALTHY',
    latencyMs: 14.2,
    qps: 18450,
    auctionWinRate: 38.6,
    activeWorkers: 64,
    cpuUsagePercent: 42,
    memUsagePercent: 58
  },
  {
    id: 'ND-US-WEST-02',
    region: 'us-west-2 (Oregon)',
    nodeName: 'Ad-Auction-Worker-Beta',
    status: 'HEALTHY',
    latencyMs: 16.8,
    qps: 14200,
    auctionWinRate: 35.1,
    activeWorkers: 48,
    cpuUsagePercent: 39,
    memUsagePercent: 51
  },
  {
    id: 'ND-EU-CENTRAL-01',
    region: 'eu-central-1 (Frankfurt)',
    nodeName: 'Ad-Auction-Worker-Gamma',
    status: 'HEALTHY',
    latencyMs: 19.4,
    qps: 12800,
    auctionWinRate: 34.8,
    activeWorkers: 40,
    cpuUsagePercent: 47,
    memUsagePercent: 62
  },
  {
    id: 'ND-AP-SOUTH-01',
    region: 'ap-south-1 (Mumbai)',
    nodeName: 'Ad-Auction-Worker-Delta',
    status: 'DEGRADED',
    latencyMs: 48.5,
    qps: 9600,
    auctionWinRate: 28.2,
    activeWorkers: 32,
    cpuUsagePercent: 88,
    memUsagePercent: 84
  }
];

export const INITIAL_AUDIT_LOGS: AuditLogEntry[] = [
  {
    id: 'LOG-9004',
    timestamp: '2026-08-03 14:20:12',
    actorName: 'Alex Vance',
    actorRole: 'SUPER_ADMIN',
    action: 'APPROVED_AD_CREATIVE',
    targetId: 'CR-8910',
    targetType: 'AD_CREATIVE',
    details: 'Approved automotive SUV banner after verifying compliance disclaimers.',
    ipAddress: '192.168.1.104'
  },
  {
    id: 'LOG-9003',
    timestamp: '2026-08-03 13:45:00',
    actorName: 'Elena Rostova',
    actorRole: 'FINANCE_AUDITOR',
    action: 'VERIFIED_OFFLINE_PAYMENT',
    targetId: 'INV-2026-0870',
    targetType: 'INVOICE',
    details: 'Verified UTR #HDFCN26215984712 for $8,400. Account credited.',
    ipAddress: '192.168.1.112'
  },
  {
    id: 'LOG-9002',
    timestamp: '2026-08-03 11:30:22',
    actorName: 'Alex Vance',
    actorRole: 'SUPER_ADMIN',
    action: 'SUSPENDED_TENANT',
    targetId: 'TNT-104',
    targetType: 'TENANT',
    details: 'Suspended MoonToken DAO due to unverified crypto promo submissions.',
    ipAddress: '192.168.1.104'
  }
];

export const INITIAL_SYSTEM_CONFIG: GlobalSystemConfig = {
  autoApprovalEnabled: false,
  minCpmFloor: 1.50,
  maxDailyBudgetPerUser: 50000,
  maintenanceMode: false,
  allowedAdFormats: ['Display Banner', 'Video Pre-roll', 'HTML5 Rich Media', 'Native Card'],
  requireManualUtrVerification: true
};
