'use client';

import RecaptchaBox from '@/components/auth/RecaptchaBox';

export default function OtpChallengePage() {
  return (
    <main className="flex min-h-screen items-center justify-center bg-[#0A0A0A] p-4 text-white">
      <RecaptchaBox onVerify={(token) => {
        if (!token) return;
        const bridge = (window as Window & { ReactNativeWebView?: { postMessage: (message: string) => void } }).ReactNativeWebView;
        bridge?.postMessage(token);
      }} />
    </main>
  );
}
