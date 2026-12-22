import { CatalogItem, SubscriptionPlan, parseSubscriptionPlan } from '../types';
import { ApiClient } from './apiClient';
import { AuthService } from './authService';

export interface TVODRentalStatus {
  active: boolean;
  expiresAt: string | null;
}

export class PaymentService {
  public static async getRentalStatus(contentId: number, episodeId?: number): Promise<TVODRentalStatus> {
    const status = await ApiClient.getApi(`tvod/rental-status/${contentId}`, { queryParams: episodeId ? { episodeId } : undefined });
    if (typeof status?.active !== 'boolean') throw new Error('Unable to check rental access.');
    return status;
  }

  public static async validateCoupon(code: string, amountInPaise: number, planId?: string | number): Promise<number> {
    const amountInRupees = amountInPaise / 100;
    const result = await ApiClient.getApi('coupons/validate', {
      queryParams: {
        code: code.trim().toUpperCase(),
        amount: amountInRupees,
        ...(planId != null ? { planId } : {}),
      },
    });
    const discount = typeof result === 'number' ? result : Number((result as any)?.discountAmount ?? result);
    if (!Number.isFinite(discount) || discount < 0) {
      throw new Error('The coupon service returned an invalid discount.');
    }
    return discount;
  }

  public static async getPlans(): Promise<SubscriptionPlan[]> {
    const result = await ApiClient.getApi('plans', { userToken: AuthService.authToken || undefined });
    const rows = Array.isArray(result)
      ? result
      : Array.isArray((result as any)?.plans)
      ? (result as any).plans
      : Array.isArray((result as any)?.data)
      ? (result as any).data
      : Array.isArray((result as any)?.result)
      ? (result as any).result
      : null;
    if (!rows) throw new Error('Unable to load subscription plans.');
    return rows.map((p: any) => parseSubscriptionPlan(p));
  }

  public static async getUsedPlanIds(): Promise<Set<string>> {
    const used = new Set<string>();
    if (!AuthService.authToken) return used;
    try {
      const raw = await ApiClient.getApi('subscriptions', { userToken: AuthService.authToken || undefined });
      const rows = Array.isArray(raw)
        ? raw
        : Array.isArray((raw as any)?.subscriptions)
        ? (raw as any).subscriptions
        : Array.isArray((raw as any)?.data)
        ? (raw as any).data
        : Array.isArray((raw as any)?.result)
        ? (raw as any).result
        : [];
      for (const s of rows) {
        const pid = s?.planId ?? s?.plan_id ?? s?.package_id ?? s?.packageId;
        if (pid !== undefined && pid !== null && String(pid).trim() !== '' && Number(pid) > 0) {
          used.add(String(pid));
        }
      }
    } catch {
      // ignore if user has no subscription history
    }
    return used;
  }

  public static async getCurrentSubscription(): Promise<{
    is_buy: number;
    isBuy: number;
    isSubscribed: boolean;
    package_id: number;
    planId: number;
    package_name: string;
    packageName: string;
    expire_date: string;
    expiryDate: string;
    subscription?: any;
  }> {
    const raw = await ApiClient.getApi('payments/my-subscription', { userToken: AuthService.authToken || undefined });
    const result = Array.isArray(raw) ? raw[0] : (raw?.data || raw?.result || raw || {});
    const statusUpper = String(result?.status ?? result?.subscription?.status ?? '').toUpperCase();
    const statusActive = ['ACTIVE', 'TRIALING', 'AUTHENTICATED'].includes(statusUpper);
    const isBuy =
      Number(result?.is_buy ?? result?.isBuy ?? (result?.isSubscribed || result?.is_subscribed || statusActive ? 1 : 0)) === 1
        ? 1
        : 0;
    const pkgId = Number(result?.package_id ?? result?.planId ?? result?.plan_id ?? result?.subscription?.planId ?? 0);
    const pkgName = String(result?.package_name ?? result?.packageName ?? result?.planName ?? result?.plan_name ?? result?.plan?.name ?? (isBuy === 1 ? 'VIP Membership' : 'Free'));
    const expDate = String(result?.expire_date ?? result?.expiryDate ?? result?.end_date ?? result?.endDate ?? '');
    return {
      is_buy: isBuy,
      isBuy,
      isSubscribed: isBuy === 1,
      package_id: pkgId,
      planId: pkgId,
      package_name: pkgName,
      packageName: pkgName,
      expire_date: expDate,
      expiryDate: expDate,
      subscription: result?.subscription || result,
    };
  }

  public static async createSubscriptionOrder(params: {
    planId: string | number;
    amountInPaise: number;
    currency?: string;
    couponCode?: string;
    enableAutopay?: boolean;
  }): Promise<{ orderId: string; gatewayOrderId?: string; dbOrderId?: string; subscriptionId?: string; keyId: string; amount: number; currency: string; autopay?: boolean; isFree?: boolean; status?: string }> {
    try {
      const result = await ApiClient.postApi(
        'payments/create-order',
        {
          plan_id: Number(params.planId) || params.planId,
          planId: Number(params.planId) || params.planId,
          amount: params.amountInPaise > 0 ? Math.round(params.amountInPaise / 100) : undefined,
          user_id: AuthService.currentUser?.id,
          userId: AuthService.currentUser?.id,
          email: AuthService.currentUser?.email,
          mobile_number: AuthService.currentUser?.phoneNumber || (AuthService.currentUser as any)?.mobile_number,
          phone: AuthService.currentUser?.phoneNumber || (AuthService.currentUser as any)?.mobile_number,
          name: AuthService.currentUser?.fullName || (AuthService.currentUser as any)?.name,
          full_name: AuthService.currentUser?.fullName || (AuthService.currentUser as any)?.name,
          provider: 'RAZORPAY',
          gateway: 'RAZORPAY',
          coupon_code: params.couponCode,
          couponCode: params.couponCode,
          enableAutopay: Boolean(params.enableAutopay),
          enable_autopay: Boolean(params.enableAutopay),
          autopay_enabled: Boolean(params.enableAutopay),
          autopayEnabled: Boolean(params.enableAutopay),
          autopay: Boolean(params.enableAutopay),
          isAutopayEligible: Boolean(params.enableAutopay),
          is_autopay_eligible: Boolean(params.enableAutopay),
        },
        { userToken: AuthService.authToken || undefined }
      );

      const orderData = result?.data || result?.result || result;
      const order = Array.isArray(orderData) ? orderData[0] : orderData;

      if (order && (order.orderId || order.order_id || order.gateway_order_id || order.gatewayOrderId || order.id || order.providerOrderId || order.subscriptionId || order.subscription_id)) {
        const amount = Number(order.amount ?? 0);
        const isFree = amount <= 0 || order.status === 'SUCCESS' || order.provider === 'COUPON_100_PERCENT';
        const subId = order.subscriptionId || order.subscription_id || order.razorpay_subscription_id;

        const rzpOrderId =
          (order.gatewayOrderId && String(order.gatewayOrderId).startsWith('order_') ? String(order.gatewayOrderId) : null) ||
          (order.gateway_order_id && String(order.gateway_order_id).startsWith('order_') ? String(order.gateway_order_id) : null) ||
          (order.razorpayOrderId && String(order.razorpayOrderId).startsWith('order_') ? String(order.razorpayOrderId) : null) ||
          (order.razorpay_order_id && String(order.razorpay_order_id).startsWith('order_') ? String(order.razorpay_order_id) : null) ||
          (order.providerOrderId && String(order.providerOrderId).startsWith('order_') ? String(order.providerOrderId) : null) ||
          (order.order_id && String(order.order_id).startsWith('order_') ? String(order.order_id) : null) ||
          (order.orderId && String(order.orderId).startsWith('order_') ? String(order.orderId) : null) ||
          undefined;

        const dbId = order.dbOrderId || order.id || order.order_id || order.orderId || rzpOrderId;

        return {
          orderId: rzpOrderId || String(dbId),
          gatewayOrderId: rzpOrderId,
          dbOrderId: String(dbId),
          subscriptionId: subId || undefined,
          keyId: order.keyId || order.key || order.key_id || order.razorpay_key || 'free_key',
          amount: isFree ? 0 : amount,
          currency: order.currency || 'INR',
          autopay: Boolean(subId || order.autopay || order.autopay_enabled),
          isFree,
          status: order.status,
        };
      }
    } catch (e) {
      console.warn('createSubscriptionOrder notice:', e);
      throw e;
    }

    throw new Error('Unable to create a payment order.');
  }

  public static async verifyPayment(params: {
    orderId: string;
    subscriptionId?: string;
    paymentId: string;
    signature?: string;
    transactionType?: string;
  }): Promise<boolean> {
    try {
      if (!params.signature || !params.paymentId || (!params.orderId && !params.subscriptionId)) throw new Error('Payment confirmation is incomplete.');
      const result = await ApiClient.postApi(
        'payments/verify',
        {
          providerOrderId: params.orderId,
          providerPaymentId: params.paymentId,
          order_id: params.orderId,
          orderId: params.orderId,
          razorpay_order_id: params.orderId,
          subscription_id: params.subscriptionId,
          subscriptionId: params.subscriptionId,
          razorpay_subscription_id: params.subscriptionId,
          gateway_payment_id: params.paymentId,
          razorpay_payment_id: params.paymentId,
          paymentId: params.paymentId,
          gateway_signature: params.signature,
          razorpay_signature: params.signature,
          signature: params.signature,
        },
        {
          queryParams: { provider: 'RAZORPAY' },
          userToken: AuthService.authToken || undefined,
        }
      );
      const isConfirmed =
        result?.verified === true ||
        result?.data?.verified === true ||
        result?.status === 'SUCCESS' ||
        result?.data?.status === 'SUCCESS' ||
        result?.subscription_active === true ||
        result?.data?.subscription_active === true ||
        result?.rent_active === true ||
        result?.data?.rent_active === true ||
        result?.is_rented === 1 ||
        result?.data?.is_rented === 1 ||
        result?.data?.success === true ||
        result?.success === true ||
        result?.result?.[0]?.subscription_active === true ||
        result?.result?.[0]?.rent_active === true;
      if (!isConfirmed) throw new Error('Payment confirmation could not be verified.');
      return true;
    } catch (e) {
      throw new Error('Payment could not be verified. Please try again.');
    }
  }

  public static async createRentOrder(item: CatalogItem): Promise<{
    orderId: string;
    keyId: string;
    amountPaise: number;
    currency: string;
    isFree: boolean;
    validityHours?: number;
  }> {
    const result = await ApiClient.postApi(
      'payments/create-order',
      { transaction_type: 'rent', content_id: item.id, ...(item.episodeId ? { episode_id: item.episodeId } : {}) },
      { userToken: AuthService.authToken || undefined }
    );
    const payload = result?.data ?? result?.result ?? result;
    const order = Array.isArray(payload) ? payload[0] : payload;
    const currency = String(order?.currency || 'INR').toUpperCase();
    if (order?.isFree === true && order.verified === true) {
      return { orderId: '', keyId: '', amountPaise: 0, currency, isFree: true };
    }

    const amountPaise = order?.amount == null
      ? Math.round(Number(order?.amountInRupees) * 100)
      : Number(order.amount);
    const orderId = [
      order?.gatewayOrderId, order?.gateway_order_id, order?.providerOrderId,
      order?.razorpayOrderId, order?.razorpay_order_id, order?.orderId, order?.order_id,
    ].find((id) => typeof id === 'string' && id.startsWith('order_'));
    const keyId = order?.keyId || order?.key_id || order?.key || order?.razorpay_key;
    if (!orderId || !keyId || !Number.isSafeInteger(amountPaise) || amountPaise <= 0) {
      throw new Error('The rental payment order is incomplete. Please try again.');
    }
    return { orderId, keyId, amountPaise, currency, isFree: false, validityHours: order.validityHours };
  }

  public static async createBuyOrder(item: CatalogItem): Promise<{
    orderId: string;
    keyId: string;
    amountPaise: number;
    currency: string;
    isFree: boolean;
    validityHours?: number;
  }> {
    const result = await ApiClient.postApi(
      'payments/create-order',
      { transaction_type: 'buy', content_id: item.id, ...(item.episodeId ? { episode_id: item.episodeId } : {}) },
      { userToken: AuthService.authToken || undefined }
    );
    const payload = result?.data ?? result?.result ?? result;
    const order = Array.isArray(payload) ? payload[0] : payload;
    const currency = String(order?.currency || 'INR').toUpperCase();
    if (order?.isFree === true && order.verified === true) {
      return { orderId: '', keyId: '', amountPaise: 0, currency, isFree: true };
    }

    const amountPaise = order?.amount == null
      ? Math.round(Number(order?.amountInRupees) * 100)
      : Number(order.amount);
    const orderId = [
      order?.gatewayOrderId, order?.gateway_order_id, order?.providerOrderId,
      order?.razorpayOrderId, order?.razorpay_order_id, order?.orderId, order?.order_id,
    ].find((id) => typeof id === 'string' && id.startsWith('order_'));
    const keyId = order?.keyId || order?.key_id || order?.key || order?.razorpay_key;
    if (!orderId || !keyId || !Number.isSafeInteger(amountPaise) || amountPaise <= 0) {
      throw new Error('The purchase payment order is incomplete. Please try again.');
    }
    return { orderId, keyId, amountPaise, currency, isFree: false };
  }
}
