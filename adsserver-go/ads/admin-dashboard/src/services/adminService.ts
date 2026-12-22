import {
  AdCreative,
  InvoicePayment,
  TenantAccount,
  SystemNodeMetric,
  AuditLogEntry,
  GlobalSystemConfig,
  ApprovalStatus,
  PaymentStatus,
  AdminRole
} from '../types';

import {
  INITIAL_CREATIVES,
  INITIAL_INVOICES,
  INITIAL_TENANTS,
  INITIAL_SYSTEM_NODES,
  INITIAL_AUDIT_LOGS,
  INITIAL_SYSTEM_CONFIG
} from '../data/mockAdminData';

class AdminService {
  private creatives: AdCreative[] = [...INITIAL_CREATIVES];
  private invoices: InvoicePayment[] = [...INITIAL_INVOICES];
  private tenants: TenantAccount[] = [...INITIAL_TENANTS];
  private nodes: SystemNodeMetric[] = [...INITIAL_SYSTEM_NODES];
  private auditLogs: AuditLogEntry[] = [...INITIAL_AUDIT_LOGS];
  private config: GlobalSystemConfig = { ...INITIAL_SYSTEM_CONFIG };

  // Ad Creative Queue Actions
  async getCreatives(): Promise<AdCreative[]> {
    return new Promise((resolve) => setTimeout(() => resolve([...this.creatives]), 150));
  }

  async updateCreativeStatus(
    id: string,
    status: ApprovalStatus,
    reason?: string,
    actorName: string = 'Alex Vance',
    actorRole: AdminRole = 'SUPER_ADMIN'
  ): Promise<AdCreative> {
    const creative = this.creatives.find((c) => c.id === id);
    if (!creative) throw new Error('Creative not found');

    creative.status = status;
    if (reason) creative.rejectionReason = reason;

    // Log action
    this.addAuditLog({
      actorName,
      actorRole,
      action: status === 'APPROVED' ? 'APPROVED_AD_CREATIVE' : 'REJECTED_AD_CREATIVE',
      targetId: id,
      targetType: 'AD_CREATIVE',
      details: `${status} ad creative "${creative.name}". ${reason ? `Reason: ${reason}` : ''}`
    });

    return { ...creative };
  }

  // Payment Verification Queue Actions
  async getInvoices(): Promise<InvoicePayment[]> {
    return new Promise((resolve) => setTimeout(() => resolve([...this.invoices]), 150));
  }

  async verifyPayment(
    id: string,
    status: PaymentStatus,
    note?: string,
    actorName: string = 'Alex Vance',
    actorRole: AdminRole = 'FINANCE_AUDITOR'
  ): Promise<InvoicePayment> {
    const invoice = this.invoices.find((i) => i.id === id);
    if (!invoice) throw new Error('Invoice not found');

    invoice.status = status;
    invoice.verifiedBy = actorName;
    invoice.verifiedAt = new Date().toISOString().replace('T', ' ').substring(0, 19);

    if (note) {
      if (status === 'Rejected') {
        invoice.rejectionNote = note;
      } else {
        invoice.paymentDetails.verificationNote = note;
      }
    }

    this.addAuditLog({
      actorName,
      actorRole,
      action: status === 'Paid' ? 'VERIFIED_OFFLINE_PAYMENT' : 'REJECTED_PAYMENT',
      targetId: id,
      targetType: 'INVOICE',
      details: `Payment ${status} for invoice #${invoice.invoiceNumber} ($${invoice.amount}). Note: ${note || 'Verified UTR/Transaction'}`
    });

    return { ...invoice };
  }

  // Tenant / Advertiser Management
  async getTenants(): Promise<TenantAccount[]> {
    return new Promise((resolve) => setTimeout(() => resolve([...this.tenants]), 150));
  }

  async updateTenantStatus(
    id: string,
    status: TenantAccount['status'],
    actorName: string = 'Alex Vance',
    actorRole: AdminRole = 'SUPER_ADMIN'
  ): Promise<TenantAccount> {
    const tenant = this.tenants.find((t) => t.id === id);
    if (!tenant) throw new Error('Tenant not found');

    tenant.status = status;

    this.addAuditLog({
      actorName,
      actorRole,
      action: status === 'Suspended' ? 'SUSPENDED_TENANT' : 'ACTIVATED_TENANT',
      targetId: id,
      targetType: 'TENANT',
      details: `Tenant "${tenant.name}" account status updated to ${status}.`
    });

    return { ...tenant };
  }

  // Telemetry & Node Management
  async getNodeMetrics(): Promise<SystemNodeMetric[]> {
    return new Promise((resolve) => setTimeout(() => resolve([...this.nodes]), 100));
  }

  async toggleNodeStatus(id: string): Promise<SystemNodeMetric> {
    const node = this.nodes.find((n) => n.id === id);
    if (!node) throw new Error('Node not found');

    node.status = node.status === 'HEALTHY' ? 'MAINTENANCE' : 'HEALTHY';
    return { ...node };
  }

  // Global Config
  async getConfig(): Promise<GlobalSystemConfig> {
    return { ...this.config };
  }

  async updateConfig(newConfig: Partial<GlobalSystemConfig>): Promise<GlobalSystemConfig> {
    this.config = { ...this.config, ...newConfig };
    this.addAuditLog({
      actorName: 'Alex Vance',
      actorRole: 'SUPER_ADMIN',
      action: 'UPDATE_SYSTEM_CONFIG',
      targetId: 'SYS_CFG',
      targetType: 'SYSTEM_CONFIG',
      details: `Updated global system configurations.`
    });
    return { ...this.config };
  }

  // Audit Logs
  async getAuditLogs(): Promise<AuditLogEntry[]> {
    return new Promise((resolve) => setTimeout(() => resolve([...this.auditLogs]), 100));
  }

  private addAuditLog(entry: Omit<AuditLogEntry, 'id' | 'timestamp' | 'ipAddress'>) {
    const newLog: AuditLogEntry = {
      id: `LOG-${Math.floor(1000 + Math.random() * 9000)}`,
      timestamp: new Date().toISOString().replace('T', ' ').substring(0, 19),
      ipAddress: '192.168.1.104',
      ...entry
    };
    this.auditLogs.unshift(newLog);
  }
}

export const adminService = new AdminService();
