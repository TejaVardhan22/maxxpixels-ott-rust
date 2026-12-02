import { test, expect, Page, APIRequestContext } from '@playwright/test';

const WEB_URL = (process.env.WEB_URL || 'http://127.0.0.1:3001').replace(/\/+$/, '');
const API_URL = (process.env.API_URL || 'http://127.0.0.1:8081').replace(/\/+$/, '');
const ADMIN_URL = (process.env.ADMIN_URL || 'http://127.0.0.1:4200').replace(/\/+$/, '');

function trackPageErrors(page: Page): string[] {
  const errors: string[] = [];
  page.on('pageerror', (err) => {
    errors.push(err?.message || String(err));
  });
  return errors;
}

async function createAndRegisterUser(request: APIRequestContext, label = 'e2e') {
  const unique = `${Date.now()}-${Math.floor(Math.random() * 100000)}`;
  const email = `pw-e2e-${label}-${unique}@example.com`;
  const password = 'TestPass123!';
  const fullName = `Playwright ${label}`;
  const phone = `98${String(Math.floor(10000000 + Math.random() * 89999999))}`;

  const res = await request.post(`${API_URL}/api/v1/auth/register`, {
    data: { email, password, full_name: fullName, fullName, phone },
  });
  expect(res.status(), 'register HTTP status').toBe(201);
  const body = await res.json();
  expect(body.accessToken).toBeTruthy();
  expect(body.user?.email).toBe(email);

  return { email, password, fullName, phone, accessToken: String(body.accessToken), user: body.user, authPayload: body };
}

async function hydrateWebSession(
  page: Page,
  auth: { accessToken: string; user: Record<string, any> },
) {
  await page.addInitScript((payload) => {
    const raw = JSON.stringify({
      ...payload.user,
      accessToken: payload.accessToken,
      auth_token: payload.accessToken,
      user: payload.user,
    });
    window.localStorage.setItem('ott-auth-user', raw);
    window.sessionStorage.setItem('ott-auth-user', raw);
    window.localStorage.setItem('auth_token', payload.accessToken);
    window.sessionStorage.setItem('auth_token', payload.accessToken);
  }, auth);
}

test.describe('1. Auth Pages UI (Login, Register, Stream Auth)', () => {
  test('renders Web phone /login page and validates phone input without bypassing CAPTCHA', async ({ page }) => {
    const errors = trackPageErrors(page);
    await page.goto(`${WEB_URL}/login`, { waitUntil: 'domcontentloaded' });

    await expect(page.getByRole('heading', { name: /sign in/i })).toBeVisible();
    await expect(page.getByRole('button', { name: /\+91/ })).toBeVisible();
    const phoneInput = page.getByPlaceholder('Mobile number');
    await expect(phoneInput).toBeVisible();
    await expect(page.getByRole('button', { name: /send sign-in code/i })).toBeVisible();

    // Short phone triggers client validation error
    await phoneInput.fill('12345');
    await page.getByRole('button', { name: /send sign-in code/i }).click();
    await expect(page.getByText(/valid 10-digit mobile phone number/i)).toBeVisible();

    // Link to /register works
    await page.getByRole('link', { name: /sign up now/i }).click();
    await expect(page).toHaveURL(/\/register/);
    expect(errors).toEqual([]);
  });

  test('renders Web /register signup form and Sign In link', async ({ page }) => {
    const errors = trackPageErrors(page);
    await page.goto(`${WEB_URL}/register`, { waitUntil: 'domcontentloaded' });

    await expect(page.getByRole('heading', { name: /sign up/i })).toBeVisible();
    await expect(page.getByRole('link', { name: /sign in now/i })).toBeVisible();
    await expect(page.locator('form input').first()).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('renders /stream/auth/login, /stream/auth/register, /stream/auth/forgot and rejects bad credentials', async ({ page }) => {
    const errors = trackPageErrors(page);

    await page.goto(`${WEB_URL}/stream/auth/login`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('#em')).toBeVisible();
    await expect(page.locator('#pw')).toBeVisible();
    await expect(page.getByRole('button', { name: /continue/i })).toBeVisible();

    await page.locator('#em').fill('nonexistent-pw-user@example.com');
    await page.locator('#pw').fill('WrongPass123!');
    await page.getByRole('button', { name: /continue/i }).click();
    await expect(page.locator('form')).toContainText(/invalid|incorrect|unable|failed/i);

    await page.goto(`${WEB_URL}/stream/auth/register`, { waitUntil: 'domcontentloaded' });
    await expect(page.getByRole('heading', { name: /create account/i }).or(page.getByText(/create account/i)).first()).toBeVisible();

    await page.goto(`${WEB_URL}/stream/auth/forgot`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toBeVisible();
    expect(errors).toEqual([]);
  });
});

test.describe('2. Real Register -> Browser Login -> Session & Payment Security', () => {
  test('registers via API, signs in via /stream/auth/login UI, verifies /auth/me & /auth/profile and payment guards', async ({ page, request }) => {
    const errors = trackPageErrors(page);
    const created = await createAndRegisterUser(request, 'login');

    // Sign in through real browser form at /stream/auth/login
    await page.goto(`${WEB_URL}/stream/auth/login`, { waitUntil: 'domcontentloaded' });
    await page.locator('#em').fill(created.email);
    await page.locator('#pw').fill(created.password);
    await page.getByRole('button', { name: /continue/i }).click();

    await expect(page).toHaveURL(/\/stream(?:\?.*)?$/, { timeout: 15_000 });

    const stored = await page.evaluate(() => {
      return window.localStorage.getItem('ott-auth-user') || window.sessionStorage.getItem('ott-auth-user');
    });
    expect(stored).toBeTruthy();

    // Verify /auth/me and /auth/profile with JWT
    const meRes = await request.get(`${API_URL}/api/v1/auth/me`, {
      headers: { Authorization: `Bearer ${created.accessToken}` },
    });
    expect(meRes.status()).toBe(200);
    const meBody = await meRes.json();
    expect(JSON.stringify(meBody)).toContain(created.email);

    const profRes = await request.get(`${API_URL}/api/v1/auth/profile`, {
      headers: { Authorization: `Bearer ${created.accessToken}` },
    });
    expect(profRes.status()).toBe(200);
    const profBody = await profRes.json();
    expect(profBody.status).toBe(200);

    // Unauthenticated create-order must return 401
    const unauthOrder = await request.post(`${API_URL}/api/v1/payments/create-order`, {
      data: { user_id: created.user.id, planId: 4, amount: 1 },
    });
    expect(unauthOrder.status()).toBe(401);

    // Authenticated create-order without planId/contentId must return 400 (blocks arbitrary client amount)
    const badOrder = await request.post(`${API_URL}/api/v1/payments/create-order`, {
      headers: { Authorization: `Bearer ${created.accessToken}` },
      data: { amount: 1 },
    });
    expect(badOrder.status()).toBe(400);

    expect(errors).toEqual([]);
  });
});

test.describe('3. Public Discovery & Catalog Pages', () => {
  const publicRoutes = [
    '/',
    '/movies',
    '/shows',
    '/shorts',
    '/search',
    '/genres',
    '/languages',
    '/channels',
    '/cast',
    '/store',
    '/about',
    '/subscription',
    '/tvactivate',
    '/stream',
    '/stream/categories',
    '/stream/search',
    '/stream/plans',
    '/producer/content/collect',
  ];

  test('loads all public pages cleanly with HTTP < 400 and zero uncaught runtime errors', async ({ page }) => {
    const errors = trackPageErrors(page);
    for (const route of publicRoutes) {
      const res = await page.goto(`${WEB_URL}${route}`, { waitUntil: 'domcontentloaded' });
      expect(res?.status() ?? 0, `route ${route} status`).toBeLessThan(400);
      await expect(page.locator('body')).toBeVisible();
      const text = (await page.locator('body').innerText()).trim();
      expect(text.length, `route ${route} rendered text`).toBeGreaterThan(0);
    }
    expect(errors).toEqual([]);
  });

  test('/search accepts interactive query input cleanly', async ({ page }) => {
    const errors = trackPageErrors(page);
    await page.goto(`${WEB_URL}/search`, { waitUntil: 'domcontentloaded' });
    const searchInput = page.locator('main input, input[type="search"], input[placeholder*="search" i]').first();
    await expect(searchInput).toBeVisible();
    await searchInput.fill('Love');
    await page.waitForTimeout(500);
    await expect(page).toHaveURL(/search/);
    await expect(page.locator('body')).toBeVisible();
    expect(errors).toEqual([]);
  });
});

test.describe('4. Content Detail, Watching Player, Watchlist & Continue Watching', () => {
  test('opens real content detail & watch/player pages and verifies watchlist/history persistence', async ({ page, request }) => {
    const errors = trackPageErrors(page);

    // Discover a real published title from API
    const catRes = await request.get(`${API_URL}/api/v1/catalog/movies`);
    expect(catRes.status()).toBe(200);
    const catJson = await catRes.json();
    const list = Array.isArray(catJson.content) ? catJson.content : Array.isArray(catJson.data) ? catJson.data : [];
    expect(list.length).toBeGreaterThan(0);
    const item = list[0];
    const contentId = Number(item.id);
    const slug = String(item.slug || item.id);
    const title = String(item.title || '');

    // Detail page (/movies/:slug)
    const detailRes = await page.goto(`${WEB_URL}/movies/${encodeURIComponent(slug)}`, { waitUntil: 'domcontentloaded' });
    expect(detailRes?.status() ?? 0).toBeLessThan(400);
    if (title) {
      await expect(page.locator('body')).toContainText(new RegExp(title.slice(0, 12).replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'i'));
    }

    // Authenticated session for watch/player + watchlist + continue watching
    const user = await createAndRegisterUser(request, 'watch');
    await hydrateWebSession(page, user);

    // Watch route (/movies/:slug/watch)
    const watchRes = await page.goto(`${WEB_URL}/movies/${encodeURIComponent(slug)}/watch`, { waitUntil: 'domcontentloaded' });
    expect(watchRes?.status() ?? 0).toBeLessThan(400);
    await expect(page.locator('body')).toBeVisible();

    // Legacy /player?id=:id route
    const playerRes = await page.goto(`${WEB_URL}/player?id=${contentId}`, { waitUntil: 'domcontentloaded' });
    expect(playerRes?.status() ?? 0).toBeLessThan(400);
    await expect(page.locator('body')).toBeVisible();

    // Real Watchlist API: add -> list -> remove
    const addWl = await request.post(`${API_URL}/api/v1/watchlist`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
      data: { contentId },
    });
    expect(addWl.status()).toBe(200);

    const listWl = await request.get(`${API_URL}/api/v1/watchlist`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
    });
    expect(listWl.status()).toBe(200);
    const wlBody = await listWl.json();
    const wlItems = wlBody.data || wlBody.result || wlBody.watchlist || [];
    expect(JSON.stringify(wlItems)).toContain(String(contentId));

    // Real Watch History + Continue Watching
    const histRes = await request.post(`${API_URL}/api/v1/watch/history`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
      data: { contentId, positionSeconds: 45, durationSeconds: 600 },
    });
    expect(histRes.status()).toBe(200);

    const cwRes = await request.get(`${API_URL}/api/v1/watch/continue-watching`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
    });
    expect(cwRes.status()).toBe(200);

    // Visit /watchlist & /continuewatching in browser
    await page.goto(`${WEB_URL}/watchlist`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toBeVisible();
    await page.goto(`${WEB_URL}/continuewatching`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toBeVisible();

    // Cleanup watchlist item
    const delWl = await request.delete(`${API_URL}/api/v1/watchlist/${contentId}`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
    });
    expect(delWl.status()).toBe(200);

    expect(errors).toEqual([]);
  });
});

test.describe('5. Authenticated Account Pages & Smart TV Pairing', () => {
  const authRoutes = [
    '/myspace',
    '/profile',
    '/editprofile',
    '/notifications',
    '/referandearn',
    '/settings',
    '/tvactivate',
    '/stream/profiles',
    '/stream/watchlist',
    '/stream/continue',
  ];

  test('loads all authenticated account routes cleanly without runtime errors', async ({ page, request }) => {
    const errors = trackPageErrors(page);
    const user = await createAndRegisterUser(request, 'acct');
    await hydrateWebSession(page, user);

    for (const route of authRoutes) {
      const res = await page.goto(`${WEB_URL}${route}`, { waitUntil: 'domcontentloaded' });
      expect(res?.status() ?? 0, `auth route ${route} status`).toBeLessThan(400);
      await expect(page.locator('body')).toBeVisible();
    }
    expect(errors).toEqual([]);
  });

  test('completes Smart TV pairing flow: code -> activate -> poll check', async ({ request }) => {
    const user = await createAndRegisterUser(request, 'tv');

    const codeRes = await request.post(`${API_URL}/api/v1/auth/tv/code`, {
      data: { deviceName: 'Playwright Smart TV', platform: 'ANDROID_TV' },
    });
    expect(codeRes.status()).toBe(200);
    const codeBody = await codeRes.json();
    const code = String(codeBody.code || codeBody.data?.code || '');
    expect(code.length).toBe(6);

    const actRes = await request.post(`${API_URL}/api/v1/auth/tv/activate`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
      data: { code },
    });
    expect(actRes.status()).toBe(200);

    const chkRes = await request.post(`${API_URL}/api/v1/auth/tv-check`, {
      data: { code },
    });
    expect(chkRes.status()).toBe(200);
    const chkBody = await chkRes.json();
    expect(chkBody.state).toBe('ACTIVATED');
    expect(chkBody.accessToken).toBeTruthy();
  });
});

test.describe('6. Subscription & Plans Pages', () => {
  test('renders live subscription plans on /subscription and /stream/plans', async ({ page, request }) => {
    const errors = trackPageErrors(page);
    const user = await createAndRegisterUser(request, 'sub');
    await hydrateWebSession(page, user);

    await page.goto(`${WEB_URL}/subscription`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toContainText(/Starter|Monthly|Platinum|Trail Plan|subscription/i, { timeout: 15_000 });

    await page.goto(`${WEB_URL}/stream/plans`, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toContainText(/Starter|Monthly|Platinum|Choose your experience/i, { timeout: 15_000 });
    await expect(page.getByPlaceholder('Promo code')).toBeVisible();

    expect(errors).toEqual([]);
  });
});

test.describe('7. Producer Content Collect & Admin Console Pages', () => {
  test('renders /producer/content/collect and sends OTP via /api/v1/producer/collect/send-otp', async ({ page, request }) => {
    const errors = trackPageErrors(page);

    await page.goto(`${WEB_URL}/producer/content/collect`, { waitUntil: 'domcontentloaded' });
    await expect(page.getByText(/MaxxPixels Content Collection/i)).toBeVisible();

    const otpRes = await request.post(`${API_URL}/api/v1/producer/collect/send-otp`, {
      data: { phone: '9876543210' },
    });
    expect(otpRes.status()).toBe(200);
    const otpBody = await otpRes.json();
    expect(otpBody.success).toBe(true);

    expect(errors).toEqual([]);
  });

  test('renders Admin Console /login and Producer Portal /producer/login cleanly', async ({ page }) => {
    const errors = trackPageErrors(page);

    const adminLoginRes = await page.goto(`${ADMIN_URL}/login`, { waitUntil: 'domcontentloaded' });
    expect(adminLoginRes?.status() ?? 0).toBeLessThan(400);
    await expect(page.locator('body')).toBeVisible();

    const prodLoginRes = await page.goto(`${ADMIN_URL}/producer/login`, { waitUntil: 'domcontentloaded' });
    expect(prodLoginRes?.status() ?? 0).toBeLessThan(400);
    await expect(page.locator('body')).toBeVisible();

    expect(errors).toEqual([]);
  });
});
