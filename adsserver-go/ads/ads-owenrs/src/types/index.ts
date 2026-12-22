export interface User {
  id: string;
  name: string;
  email: string;
  organization: string;
  role: 'admin' | 'manager' | 'viewer';
  avatarUrl?: string;
}

export interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

export type ScheduleType = 'DAILY_RUN' | 'SPECIFIC_PERIOD';
export type ApprovalStatus = 'APPROVED' | 'PENDING' | 'REJECTED' | 'CHANGES_REQUESTED';

export interface AdPlan {
  id: string;
  name: string;
  adQuantity: number;
  price: number;
  discountPercent: number;
  description: string;
  badge?: string;
}

export interface Campaign {
  id: string;
  name: string;
  advertiserName?: string;
  advertiserEmail?: string;
  status: 'Active' | 'Learning' | 'Paused' | 'Completed' | 'Pending Approval' | 'Rejected';
  approvalStatus: ApprovalStatus;
  scheduleType: ScheduleType;
  dailyRunHours?: string; // e.g. "08:00 - 22:00" or "24/7 Continuous"
  spend: number;
  impressions: number;
  clicks: number;
  conversions: number;
  ctr: number; // Click-Through Rate (%)
  cpm: number; // Cost Per Mille ($)
  cpc: number; // Cost Per Click ($)
  cpa: number; // Cost Per Action ($)
  roas: number; // Return On Ad Spend (x)
  objective: string;
  dailyBudget: number;
  totalBudget?: number;
  adQuantity?: number;
  planName?: string;
  startDate: string;
  endDate?: string;
  submissionDate?: string;
  rejectionReason?: string;
}

export interface AdCreative {
  id: string;
  name: string;
  advertiserName?: string;
  advertiserEmail?: string;
  format: 'Display Banner' | 'Video Pre-roll' | 'HTML5 Rich Media' | 'Native Card';
  dimensions: string;
  status: ApprovalStatus;
  scheduleType?: ScheduleType;
  dailyRunHours?: string;
  startDate?: string;
  endDate?: string;
  dailyBudget?: number;
  totalBudget?: number;
  adQuantity?: number;
  planName?: string;
  submissionDate?: string;
  rejectionReason?: string;
  ctr: number;
  cpm: number;
  imageUrl: string;
  destinationUrl?: string;
}

export interface RTBAuctionLog {
  id: string;
  timestamp: string;
  bidId: string;
  campaign: string;
  format: string;
  bidCpm: number;
  clearedCpm: number;
  estimatedCpc: number;
  nodeRegion: string;
  latencyMs: number;
  status: 'WINNER' | 'OUTBID' | 'FLOOR_UNMET';
}

export interface AudienceSegment {
  id: string;
  name: string;
  reach: number;
  interests: string[];
  ageMin: number;
  ageMax: number;
  genders: string;
  geography: string[];
}

export interface OrganizationMember {
  id: string;
  name: string;
  email: string;
  role: string;
  status: 'Active' | 'Pending';
  lastActive: string;
}

export interface ApiKey {
  id: string;
  name: string;
  keyPrefix: string;
  createdAt: string;
  lastUsed: string;
}

export interface ToastMessage {
  id: string;
  type: 'success' | 'error' | 'info' | 'warning';
  title: string;
  message?: string;
}

export type PaymentMethodCategory = 'CARD' | 'NEFT' | 'UPI_SCANNER' | 'CHEQUE';
export type PaymentStatus = 'Paid' | 'Processing' | 'Failed' | 'Pending Admin Verification' | 'Rejected';

export interface PaymentDetails {
  utrNumber?: string;
  upiTxnId?: string;
  chequeNumber?: string;
  bankName?: string;
  remitterName?: string;
  chequeDate?: string;
  submissionDate?: string;
  verificationNote?: string;
}

export interface PaymentMethod {
  id: string;
  brand: 'visa' | 'mastercard' | 'amex';
  last4: string;
  expMonth: number;
  expYear: number;
  holderName: string;
  isPrimary: boolean;
}

export interface Invoice {
  id: string;
  invoiceNumber: string;
  date: string;
  amount: number;
  status: PaymentStatus;
  paymentMethod: string;
  paymentMethodCategory?: PaymentMethodCategory;
  advertiserName?: string;
  adQuantity?: number;
  planName?: string;
  description: string;
  paymentDetails?: PaymentDetails;
  rejectionNote?: string;
}
