export type AdminRole = 'SUPER_ADMIN' | 'MODERATOR' | 'FINANCE_AUDITOR' | 'OPS_MANAGER';

export interface AdminUser {
  id: string;
  name: string;
  email: string;
  role: AdminRole;
  avatarUrl?: string;
  department: string;
  permissions: string[];
}

export interface AdminAuthState {
  user: AdminUser | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

export type ScheduleType = 'DAILY_RUN' | 'SPECIFIC_PERIOD';
export type ApprovalStatus = 'APPROVED' | 'PENDING' | 'REJECTED' | 'CHANGES_REQUESTED';
export type PaymentStatus = 'Paid' | 'Processing' | 'Failed' | 'Pending Admin Verification' | 'Rejected';
export type PaymentCategory = 'CARD' | 'NEFT' | 'UPI_SCANNER' | 'CHEQUE';

export interface AdCreative {
  id: string;
  name: string;
  advertiserName: string;
  advertiserEmail: string;
  format: 'Display Banner' | 'Video Pre-roll' | 'HTML5 Rich Media' | 'Native Card';
  dimensions: string;
  status: ApprovalStatus;
  scheduleType: ScheduleType;
  dailyRunHours?: string;
  startDate?: string;
  endDate?: string;
  dailyBudget: number;
  totalBudget: number;
  adQuantity: number;
  planName?: string;
  submissionDate: string;
  rejectionReason?: string;
  ctr: number;
  cpm: number;
  imageUrl: string;
  destinationUrl?: string;
  targetAudience?: string;
  complianceFlags?: string[];
}

export interface InvoicePayment {
  id: string;
  invoiceNumber: string;
  advertiserName: string;
  advertiserEmail: string;
  date: string;
  amount: number;
  status: PaymentStatus;
  paymentMethodCategory: PaymentCategory;
  description: string;
  paymentDetails: {
    utrNumber?: string;
    upiTxnId?: string;
    chequeNumber?: string;
    bankName?: string;
    remitterName?: string;
    chequeDate?: string;
    submissionDate?: string;
    verificationNote?: string;
  };
  rejectionNote?: string;
  verifiedBy?: string;
  verifiedAt?: string;
}

export interface TenantAccount {
  id: string;
  name: string;
  companyName: string;
  email: string;
  status: 'Active' | 'Pending Verification' | 'Suspended' | 'Overdue';
  totalSpend: number;
  activeCampaigns: number;
  accountManager: string;
  createdAt: string;
  creditLimit: number;
  complianceLevel: 'Tier 1 (Verified)' | 'Tier 2 (Standard)' | 'High Risk';
}

export interface SystemNodeMetric {
  id: string;
  region: string;
  nodeName: string;
  status: 'HEALTHY' | 'DEGRADED' | 'MAINTENANCE';
  latencyMs: number;
  qps: number;
  auctionWinRate: number;
  activeWorkers: number;
  cpuUsagePercent: number;
  memUsagePercent: number;
}

export interface AuditLogEntry {
  id: string;
  timestamp: string;
  actorName: string;
  actorRole: AdminRole;
  action: string;
  targetId: string;
  targetType: 'AD_CREATIVE' | 'INVOICE' | 'TENANT' | 'SYSTEM_CONFIG';
  details: string;
  ipAddress: string;
}

export interface GlobalSystemConfig {
  autoApprovalEnabled: boolean;
  minCpmFloor: number;
  maxDailyBudgetPerUser: number;
  maintenanceMode: boolean;
  allowedAdFormats: string[];
  requireManualUtrVerification: boolean;
}
