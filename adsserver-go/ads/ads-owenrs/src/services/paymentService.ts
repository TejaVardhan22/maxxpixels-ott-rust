import { PaymentMethod, Invoice } from '../types';
import { mockPaymentMethods, mockInvoices } from '../data/mockData';

export const paymentService = {
  async getPaymentMethods(): Promise<PaymentMethod[]> {
    await new Promise((res) => setTimeout(res, 200));
    return mockPaymentMethods;
  },

  async getInvoices(): Promise<Invoice[]> {
    await new Promise((res) => setTimeout(res, 300));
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
