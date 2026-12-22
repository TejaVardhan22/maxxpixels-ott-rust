import { PaymentMethod, Invoice } from '../types';
import { mockPaymentMethods, mockInvoices } from '../data/mockData';
import { apiClient } from './apiClient';

export const paymentService = {
  async getPaymentMethods(): Promise<PaymentMethod[]> {
    await new Promise((res) => setTimeout(res, 200));
    return mockPaymentMethods;
  },

  async getInvoices(): Promise<Invoice[]> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 300));
      return mockInvoices;
    }

    // Try to query balance for default advertiser to verify backend works, and fallback to mock list for UI structure
    try {
      // Create/Get a default advertiser first to fetch wallet
      const advRes = await apiClient.post('/advertisers', {
        name: 'Nike Global Media',
        legal_name: 'Nike Global Media LLC',
        status: 'ACTIVE',
        industry: 'Retail',
        website: 'https://nike.com',
        billing_email: 'ads@nike.com',
        timezone: 'UTC',
        currency: 'USD'
      });
      const advertiserId = advRes.data.id;
      const balRes = await apiClient.get(`/billing/balance?advertiser_id=${advertiserId}`);
      
      // Update local storage balance
      localStorage.setItem('adops_wallet_balance', balRes.data.balance);
    } catch (e) {
      console.warn("Failed to fetch balance from backend:", e);
    }

    return mockInvoices;
  },

  async processPayment(
    amount: number,
    paymentMethodName: string,
    description: string,
    options?: {
      category?: Invoice['paymentMethodCategory'];
      advertiserName?: string;
      adQuantity?: number;
      planName?: string;
      paymentDetails?: Invoice['paymentDetails'];
    }
  ): Promise<Invoice> {
    const isMock = import.meta.env.VITE_ENABLE_MOCK_SERVICES === 'true';
    if (isMock) {
      await new Promise((res) => setTimeout(res, 600));
      const now = new Date();
      const dateStr = now.toISOString().split('T')[0];
      const invNum = 'INV-' + now.getFullYear() + '-' + Math.floor(1000 + Math.random() * 9000);

      const isAutoVerified = options?.category === 'CARD';

      const newInvoice: Invoice = {
        id: 'inv_' + Date.now(),
        invoiceNumber: invNum,
        date: dateStr,
        amount,
        status: isAutoVerified ? 'Paid' : 'Pending Admin Verification',
        paymentMethod: paymentMethodName,
        paymentMethodCategory: options?.category || 'CARD',
        advertiserName: options?.advertiserName || 'Nike Global Media',
        adQuantity: options?.adQuantity,
        planName: options?.planName,
        description,
        paymentDetails: options?.paymentDetails
      };

      mockInvoices.unshift(newInvoice);
      return newInvoice;
    }

    // 1. Get/Create advertiser
    const listRes = await apiClient.get('/advertisers');
    let advertiserId = "";
    if (listRes.data && listRes.data.length > 0) {
      advertiserId = listRes.data[0].id;
    } else {
      const advRes = await apiClient.post('/advertisers', {
        name: options?.advertiserName || 'Nike Global Media',
        legal_name: (options?.advertiserName || 'Nike Global Media') + ' LLC',
        status: 'ACTIVE',
        industry: 'Retail',
        website: 'https://nike.com',
        billing_email: 'ads@nike.com',
        timezone: 'UTC',
        currency: 'USD'
      });
      advertiserId = advRes.data.id;
    }

    // 2. Perform Deposit
    const depositPayload = {
      advertiser_id: advertiserId,
      amount: amount,
      currency: 'USD',
      idempotency_key: 'dep_' + Date.now()
    };
    await apiClient.post('/billing/deposit', depositPayload);

    // 3. Get updated balance
    const balRes = await apiClient.get(`/billing/balance?advertiser_id=${advertiserId}`);
    localStorage.setItem('adops_wallet_balance', balRes.data.balance);

    const now = new Date();
    const dateStr = now.toISOString().split('T')[0];
    const invNum = 'INV-' + now.getFullYear() + '-' + Math.floor(1000 + Math.random() * 9000);

    const newInvoice: Invoice = {
      id: 'inv_' + Date.now(),
      invoiceNumber: invNum,
      date: dateStr,
      amount,
      status: 'Paid',
      paymentMethod: paymentMethodName,
      paymentMethodCategory: options?.category || 'CARD',
      advertiserName: options?.advertiserName || 'Nike Global Media',
      adQuantity: options?.adQuantity,
      planName: options?.planName,
      description,
      paymentDetails: options?.paymentDetails
    };

    mockInvoices.unshift(newInvoice);
    return newInvoice;
  },

  async approvePayment(invoiceId: string, note?: string): Promise<Invoice> {
    await new Promise((res) => setTimeout(res, 400));
    const index = mockInvoices.findIndex((inv) => inv.id === invoiceId);
    if (index === -1) throw new Error('Invoice not found');
    mockInvoices[index].status = 'Paid';
    if (note && mockInvoices[index].paymentDetails) {
      mockInvoices[index].paymentDetails!.verificationNote = note;
    }
    delete mockInvoices[index].rejectionNote;
    return mockInvoices[index];
  },

  async rejectPayment(invoiceId: string, note: string): Promise<Invoice> {
    await new Promise((res) => setTimeout(res, 400));
    const index = mockInvoices.findIndex((inv) => inv.id === invoiceId);
    if (index === -1) throw new Error('Invoice not found');
    mockInvoices[index].status = 'Rejected';
    mockInvoices[index].rejectionNote = note;
    return mockInvoices[index];
  },

  async addPaymentMethod(cardDetails: { last4: string; holderName: string; brand: 'visa' | 'mastercard' | 'amex' }): Promise<PaymentMethod> {
    await new Promise((res) => setTimeout(res, 400));
    const newPm: PaymentMethod = {
      id: 'pm_' + Date.now(),
      brand: cardDetails.brand,
      last4: cardDetails.last4,
      expMonth: 12,
      expYear: 2029,
      holderName: cardDetails.holderName,
      isPrimary: false
    };
    mockPaymentMethods.push(newPm);
    return newPm;
  }
};
