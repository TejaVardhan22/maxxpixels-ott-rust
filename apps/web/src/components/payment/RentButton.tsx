'use client';

import Script from 'next/script';
import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { KeyRound, Loader2 } from 'lucide-react';
import {
  useCreateRazorpayOrder,
  useVerifyRazorpayPayment,
  OttApiError,
} from '@ott/shared';
import { useStoredUser } from '@/lib/auth';
import { formatRentalDuration, type getRentalOffer } from '@/lib/rentalOffer';
import { rentalStatusKey } from '@/lib/rentalAccess';

declare global {
  interface Window {
    Razorpay: new (options: Record<string, unknown>) => { open(): void };
  }
}

type Props = {
  videoId: number;
  episodeId?: number;
  rentalLabel?: string;
  offer: ReturnType<typeof getRentalOffer>;
  title: string;
};

export default function RentButton({
  videoId,
  episodeId,
  rentalLabel,
  offer,
  title,
}: Props) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { user } = useStoredUser();
  const createOrder = useCreateRazorpayOrder();
  const verifyPayment = useVerifyRazorpayPayment();
  const [error, setError] = useState('');
  const [processing, setProcessing] = useState(false);
  const checkoutInProgress = useRef(false);

  const completeRental = () => {
    void queryClient.invalidateQueries({ queryKey: ['userRentContent'] });
    void queryClient.invalidateQueries({ queryKey: rentalStatusKey(user?.id, videoId) });
    router.refresh();
  };

  const rent = async () => {
    if (checkoutInProgress.current) return;
    if (!user?.id) {
      router.push(`/login?redirect=${encodeURIComponent(window.location.pathname)}`);
      return;
    }
    if (!offer) return;
    if (!window.Razorpay) {
      setError('Payment checkout is still loading. Please try again.');
      return;
    }

    setError('');
    checkoutInProgress.current = true;
    setProcessing(true);
    try {
      const orderRes = await createOrder.mutateAsync({
        transaction_type: 'rent',
        content_id: videoId,
        ...(episodeId ? { episode_id: episodeId } : {}),
      });
      const rawOrder = Array.isArray(orderRes.result)
        ? orderRes.result[0]
        : (orderRes.result ?? orderRes);
      const order = rawOrder as {
        gatewayOrderId?: string;
        providerOrderId?: string;
        orderId?: string;
        order_id?: string;
        amount?: number;
        amountInRupees?: number;
        currency?: string;
        key_id?: string;
        keyId?: string;
        isFree?: boolean;
        verified?: boolean;
        validityHours?: number;
      };
      if (order?.isFree === true && order.verified === true) {
        completeRental();
        return;
      }
      const gatewayOrderId = order?.gatewayOrderId || order?.providerOrderId || order?.orderId || order?.order_id;
      const key = order?.key_id || order?.keyId;
      const amountPaise = order?.amount == null
        ? Math.round(Number(order?.amountInRupees) * 100)
        : Number(order.amount);
      if (!gatewayOrderId?.startsWith('order_') || !key || !Number.isSafeInteger(amountPaise) || amountPaise <= 0) {
        throw new Error('The rental payment order is incomplete. Please try again.');
      }

      const durationHours = order.validityHours ?? offer.hours;
      const currency = (order.currency ?? 'INR').toUpperCase();
      if (amountPaise !== Math.round(offer.price * 100) || currency !== offer.currency || durationHours !== offer.hours) {
        router.refresh();
        throw new Error('The rental terms changed. Reload this title to check the updated price and duration.');
      }
      await new Promise<void>((resolve, reject) => {
        const checkout = new window.Razorpay({
          key,
          order_id: gatewayOrderId,
          amount: amountPaise,
          currency,
          name: 'MaxxPixels Rental',
          description: `${title} · ${formatRentalDuration(durationHours)}`,
          prefill: {
            name: user.full_name || '',
            email: user.email || '',
            contact: user.mobile_number || '',
          },
          notes: {
            user_id: String(user.id),
            user_name: user.full_name || '',
            user_email: user.email || '',
            video_id: String(videoId),
            title: title,
            rental_hours: String(durationHours),
          },
          theme: {
            color: '#FF6D2E',
          },
          handler: async (response: {
            razorpay_payment_id: string;
            razorpay_order_id: string;
            razorpay_signature: string;
          }) => {
            try {
              const verification = await verifyPayment.mutateAsync({
                razorpay_order_id: response.razorpay_order_id,
                razorpay_payment_id: response.razorpay_payment_id,
                razorpay_signature: response.razorpay_signature,
              });
              if (!verification || !('verified' in verification) || verification.verified !== true) {
                throw new Error('Rental payment could not be confirmed.');
              }
              resolve();
            } catch (paymentError) {
              reject(paymentError);
            }
          },
          modal: { ondismiss: () => reject(new Error('Payment cancelled')) },
        });
        checkout.open();
      });
      completeRental();
    } catch (rentError) {
      if (rentError instanceof OttApiError && (rentError.body as { code?: string } | undefined)?.code === 'TVOD_ALREADY_RENTED') {
        completeRental();
      } else if (rentError instanceof Error && rentError.message !== 'Payment cancelled') {
        setError(rentError.message || 'Rental payment failed.');
      }
    } finally {
      checkoutInProgress.current = false;
      setProcessing(false);
    }
  };

  return (
    <>
      <Script src="https://checkout.razorpay.com/v1/checkout.js" strategy="lazyOnload" />
      <div>
        <button
          type="button"
          onClick={rent}
          disabled={processing || !offer}
          className="inline-flex h-11 items-center gap-2 rounded-md bg-gradient-to-r from-[#FF6D2E] to-[#FF5500] px-7 text-sm font-bold text-white shadow-[0_8px_24px_rgba(255,109,46,0.4)] transition hover:brightness-110 disabled:opacity-60 sm:h-12"
        >
          {processing ? <Loader2 size={18} className="animate-spin" /> : <KeyRound size={18} />}
          {offer ? `${rentalLabel || 'Rent'} for ${offer.priceLabel} · ${formatRentalDuration(offer.hours)}` : 'Rental unavailable'}
        </button>
        {error && <p className="mt-2 text-xs font-semibold text-[#FFB088]">{error}</p>}
      </div>
    </>
  );
}
