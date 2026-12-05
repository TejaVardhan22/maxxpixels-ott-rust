import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import RazorpayCheckout from 'react-native-razorpay';
import { ApiClient } from '../../services/apiClient';
import { Toast } from '../../components/Toast';
import { GamesWalletScreen } from './GamesWalletScreen';

const mockDispatch = jest.fn();
jest.mock('@react-navigation/native', () => ({
  CommonActions: { setParams: (params: object) => ({ type: 'SET_PARAMS', payload: { params } }) },
  useNavigation: () => ({ goBack: jest.fn(), navigate: jest.fn(), dispatch: mockDispatch }),
  useRoute: () => ({ params: { arenaRouteKey: 'arena-test' } }),
  useIsFocused: () => true,
}));
jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }),
}));
jest.mock('../../services/authService', () => ({
  AuthService: { init: jest.fn().mockResolvedValue(undefined), isLoggedIn: true },
}));
jest.mock('../../components/Toast', () => ({ Toast: { info: jest.fn(), success: jest.fn(), error: jest.fn() } }));

test('retries the same payment through capture and refreshes the arena after PlayForFun credits it', async () => {
  const payment = {
    razorpayOrderId: 'order_mock_wallet',
    razorpayPaymentId: 'pay_mock_wallet',
    razorpaySignature: 'fixture-signature',
  };
  let status: string | undefined;
  const read = jest.spyOn(ApiClient, 'getApi').mockImplementation(async (path) => {
    if (path === 'games/coins/packs') return { packs: [{ id: 'starter', coins: 100, amountInr: 1 }] };
    if (path === 'games/playforfun/me') return {
      player: { gamerUid: 'MPXGTEST', coins: status ? 100 : 0 },
      recentRecharges: status ? [{ reference: payment.razorpayPaymentId, source: 'RAZORPAY', coins: 100, status }] : [],
    };
    throw new Error('Unexpected API GET');
  });
  const post = jest.spyOn(ApiClient, 'postApi')
    .mockResolvedValueOnce({ razorpayOrderId: payment.razorpayOrderId, keyId: 'rzp_test_only', amount: 100, coins: 100 })
    .mockRejectedValueOnce(new Error('Verification response lost'))
    .mockResolvedValueOnce({ received: true, paymentId: payment.razorpayPaymentId, paymentStatus: 'PENDING_CAPTURE' })
    .mockImplementationOnce(async () => {
      status = 'PENDING_PFF_SYNC';
      return { paymentId: payment.razorpayPaymentId, credited: true, coins: 100, grantStatus: status };
    });
  jest.mocked(RazorpayCheckout.open).mockResolvedValue({
    razorpay_order_id: payment.razorpayOrderId,
    razorpay_payment_id: payment.razorpayPaymentId,
    razorpay_signature: payment.razorpaySignature,
  });
  let screen: ReactTestRenderer | undefined;
  const press = async (label: string) => act(async () => {
    const button = screen!.root.findAllByProps({ accessibilityLabel: label }).find((item) => item.props.onPress);
    expect(button).toBeDefined();
    await button?.props.onPress();
  });

  try {
    await act(async () => { screen = create(<GamesWalletScreen />); });
    await press('Buy 100 game coins');
    expect(JSON.stringify(screen!.toJSON())).toContain('Waiting for payment verification');
    await press('Check this payment again');
    expect(JSON.stringify(screen!.toJSON())).toContain('Waiting for Razorpay to capture your payment');
    expect(mockDispatch).not.toHaveBeenCalled();
    await press('Check this payment again');
    expect(post.mock.calls).toEqual([
      ['games/coins/order', { packId: 'starter' }],
      ['games/coins/verify', payment],
      ['games/coins/verify', payment],
      ['games/coins/verify', payment],
    ]);
    expect(RazorpayCheckout.open).toHaveBeenCalledTimes(1);
    expect(Toast.success).not.toHaveBeenCalled();
    expect(JSON.stringify(screen!.toJSON())).toContain('Waiting for PlayForFun to credit');
    status = 'SYNCED';
    await press('Refresh coin balance');
    expect(JSON.stringify(screen!.toJSON())).toContain('100 coins credited on PlayForFun');
    expect(mockDispatch).toHaveBeenCalledWith({
      type: 'SET_PARAMS',
      source: 'arena-test',
      payload: { params: { rechargeReference: payment.razorpayPaymentId } },
    });
    expect(read).toHaveBeenCalledWith('games/playforfun/me');
  } finally {
    await act(async () => { screen?.unmount(); });
    jest.restoreAllMocks();
  }
});
