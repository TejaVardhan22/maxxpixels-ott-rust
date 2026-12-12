import React from 'react';
import { Alert, Text, TextInput, TouchableOpacity } from 'react-native';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { AuthService } from '../../services/authService';
import { LoginScreen } from './LoginScreen';

const mockGoBack = jest.fn();

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => ({ canGoBack: () => true, goBack: mockGoBack }),
  useRoute: () => ({ params: { mode: 'signin' } }),
}));
jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }),
}));
jest.mock('../../services/authService', () => ({
  AuthService: {
    sendMobileOtp: jest.fn().mockResolvedValue(undefined),
    loginWithMobileOtp: jest.fn(),
    replaceLoginDevice: jest.fn().mockResolvedValue({ id: 42 }),
    syncSubscriptionStatus: jest.fn().mockResolvedValue({ ok: true, active: true }),
  },
}));
jest.mock('../../components/Toast', () => ({
  Toast: { success: jest.fn(), warning: jest.fn(), error: jest.fn() },
}));
jest.mock('./OtpCaptchaModal', () => ({ OtpCaptchaModal: () => null }));

it('signs in after confirming a listed device without submitting the OTP again', async () => {
  jest.useFakeTimers();
  const confirmation = jest.spyOn(Alert, 'alert').mockImplementation(() => {});
  jest.mocked(AuthService.syncSubscriptionStatus).mockImplementationOnce(() => new Promise(() => {}));
  jest.mocked(AuthService.loginWithMobileOtp).mockRejectedValueOnce({
    payload: {
      code: 'DEVICE_LIMIT_REACHED',
      deviceReplacementToken: 'verified-device-token',
      devices: [{ deviceId: 'old-phone', deviceName: 'Living room phone' }],
    },
  });

  let screen!: ReactTestRenderer;
  try {
    await act(async () => { screen = create(<LoginScreen />); });
    const input = (label: string) =>
      screen.root.findAllByType(TextInput).find(node => node.props.accessibilityLabel === label);
    const sendCode = () => screen.root.findAllByType(TouchableOpacity).find(button =>
      button.findAllByType(Text).some(text => text.props.children === 'Send Verification Code'));

    await act(async () => { input('Mobile phone number')!.props.onChangeText('9876543210'); });
    await act(async () => { await sendCode()!.props.onPress(); });
    await act(async () => { input('Verification code')!.props.onChangeText('123456'); });

    expect(input('Verification code')).toBeUndefined();
    const signOut = screen.root.findAllByType(TouchableOpacity).find(
      button => button.props.accessibilityLabel === 'Sign out Living room phone',
    );
    await act(async () => { signOut!.props.onPress(); });
    expect(AuthService.replaceLoginDevice).not.toHaveBeenCalled();
    await act(async () => { confirmation.mock.calls[0][2]?.[1]?.onPress?.(); });

    expect(AuthService.loginWithMobileOtp).toHaveBeenCalledTimes(1);
    expect(AuthService.replaceLoginDevice).toHaveBeenCalledWith('verified-device-token', 'old-phone');
    expect(mockGoBack).toHaveBeenCalledTimes(1);
  } finally {
    await act(async () => { screen?.unmount(); });
    jest.clearAllTimers();
    jest.useRealTimers();
    confirmation.mockRestore();
  }
});
