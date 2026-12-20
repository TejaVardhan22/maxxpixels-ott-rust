import { test, expect } from '@playwright/test';

test('duplicate submit sends one verification and expired OTP allows immediate resend', async ({ page }) => {
  await page.addInitScript(() => {
    sessionStorage.setItem('otp_phone', '+919876543210');
    sessionStorage.setItem('otp_redirect', '/');
  });
  let requests = 0;
  let releaseResponse!: () => void;
  const responseGate = new Promise<void>((resolve) => { releaseResponse = resolve; });
  await page.route('**/api/v1/auth/verify-otp', async route => {
    requests++;
    await responseGate;
    await route.fulfill({ status: 400, json: { code: 'OTP_EXPIRED', message: 'OTP has expired or was already used. Please request a new OTP.' } });
  });
  await page.goto('/login/verify');
  await expect(page.getByText('+919876543210')).toBeVisible();
  await page.getByRole('textbox', { name: 'Digit 1' }).fill('123456');
  const form = page.locator('form').filter({ has: page.getByRole('button', { name: 'Verify & Sign In' }) });
  await form.evaluate(el => {
    const form = el as HTMLFormElement;
    form.requestSubmit();
    form.requestSubmit();
  });
  await expect.poll(() => requests).toBe(1);
  releaseResponse();
  await expect(page.getByText('OTP has expired or was already used. Please request a new OTP.')).toBeVisible();
  await expect(page.getByRole('textbox', { name: 'Digit 1' })).toHaveValue('');
  await expect(page.getByRole('button', { name: 'Resend code' })).toBeEnabled();
  expect(requests).toBe(1);
});
