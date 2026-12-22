import { captureAdminException } from "./monitoring";

export const API_BASE = (import.meta.env.VITE_API_URL || "/api/v1").replace(/^https?:\/\/[^/]+/i, "") || "/api/v1";
export const USER_KEY = "admin_user";

if (typeof window !== "undefined" && localStorage.getItem("admin_token")) {
  localStorage.removeItem("admin_token");
  localStorage.removeItem(USER_KEY);
}

export function hasPortalSession(): boolean {
  return Boolean(localStorage.getItem(USER_KEY));
}

export function authHeaders(extra: Record<string, string> = {}): Record<string, string> {
  return extra;
}

export async function clearPortalSession(): Promise<void> {
  localStorage.removeItem(USER_KEY);
  await fetch(`${API_BASE}/auth/portal/logout`, { method: "POST" }).catch(() => {});
}

let portalRefresh: Promise<boolean> | undefined;

function refreshPortalSession(): Promise<boolean> {
  const request = async () => {
    const res = await fetch(`${API_BASE}/auth/portal/refresh`, { method: "POST", signal: AbortSignal.timeout(10_000) });
    if (res.ok) return true;
    if (res.status === 401 || res.status === 403) return false;
    throw new Error(`Session refresh failed with HTTP ${res.status}`);
  };
  return portalRefresh ??= Promise.resolve(navigator.locks
    ? navigator.locks.request("maxxpixels-portal-refresh", request)
    : request()).finally(() => { portalRefresh = undefined; });
}

export class PortalHttpError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

function resolveUrl(path: string): string {
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  if (path.startsWith("/api/")) return path;
  return `${API_BASE}${path.startsWith("/") ? path : `/${path}`}`;
}

const PORTAL_TECH_PATTERNS = [
  "sqlstate",
  "sql:",
  "sql ",
  "pq:",
  "gorm",
  "postgres",
  "pgx",
  "redis",
  "dial tcp",
  "connection refused",
  "econnrefused",
  "unexpected eof",
  "panic",
  "runtime error",
  "nil pointer",
  "goroutine",
  "stack trace",
  "bunny",
  "razorpay",
  "firebase",
  "fcm",
  "smtp",
  "jwt_secret",
  "secret_key",
  "client_secret",
  "signing method",
  "password_hash",
  "password=",
  "dsn=",
  "127.0.0.1",
  "localhost:",
  "maxxpixels-",
  "/opt/",
  "/var/",
  "unmarshal",
  "strconv",
  "invalid syntax",
  "no rows",
  "record not found",
  "duplicate key",
  "foreign key",
  "violates",
  "relation \"",
  "column \"",
  "syntax error",
  "context deadline",
  "i/o timeout",
  "bad gateway",
  "internal server error",
  "nginx",
  "cloudflare",
  "<!doctype",
  "<html",
  "golang",
];

const PORTAL_NETWORK_PATTERNS = [
  "failed to fetch",
  "networkerror",
  "network error",
  "load failed",
  "network request failed",
  "timed out",
  "timeout",
];

function sanitizePortalError(raw: string, status?: number, referenceId?: string): string {
  const trimmed = (raw || "").trim();
  const lower = trimmed.toLowerCase();
  const refSuffix = referenceId ? ` (Ref: ${referenceId})` : "";

  if (PORTAL_NETWORK_PATTERNS.some((p) => lower.includes(p)) || status === 408) {
    return "Unable to reach the service right now. Please check your connection and try again.";
  }
  if (typeof status === "number" && status >= 500) {
    return `Something went wrong on our end. Please try again shortly.${refSuffix}`;
  }
  if (!trimmed || PORTAL_TECH_PATTERNS.some((p) => lower.includes(p))) {
    if (status === 403) return "You don't have permission to perform this action.";
    if (status === 404) return "The requested item could not be found.";
    if (status === 409) return "This action conflicts with existing data. Please refresh and try again.";
    if (status === 429) return "Too many requests right now. Please wait a moment and try again.";
    return `Unable to complete your request right now. Please try again.${refSuffix}`;
  }
  return trimmed;
}

async function requestPortalResponse(
  path: string,
  options: RequestInit = {},
  allowRefresh = true,
  transport: typeof fetch = fetch,
): Promise<Response> {
  const isForm = options.body instanceof FormData;
  const headers: Record<string, string> = {
    ...authHeaders(isForm ? {} : { "Content-Type": "application/json" }),
    ...((options.headers as Record<string, string>) || {}),
  };

  let res: Response;
  try {
    res = await transport(resolveUrl(path), { credentials: "same-origin", ...options, headers });
  } catch (err) {
    if (options.signal?.aborted) throw err;
    if (navigator.onLine !== false) {
      captureAdminException(err, { path, method: options.method || "GET" });
    }
    const rawNetMsg = err instanceof Error ? err.message : "Network error";
    if (err instanceof Error && err.name === "TimeoutError") {
      throw new Error("The document upload timed out. Please try again.");
    }
    throw new Error(sanitizePortalError(rawNetMsg));
  }
  if (res.status === 401 && options.credentials !== "omit" && path !== "/auth/portal-login") {
    const sameOrigin = new URL(resolveUrl(path), window.location.origin).origin === window.location.origin;
    if (allowRefresh && sameOrigin && hasPortalSession()) {
      const refreshed = await refreshPortalSession().catch(() => {
        throw new Error("Unable to verify your session right now. Check your connection and try again.");
      });
      if (refreshed) return requestPortalResponse(path, options, false, transport);
    }
    void clearPortalSession();
    const isProducerRoute =
      window.location.pathname.startsWith("/producer") &&
      !window.location.hostname.toLowerCase().startsWith("producer.");
    const loginPath = isProducerRoute ? "/producer/login" : "/login";
    if (
      window.location.pathname !== loginPath &&
      window.location.pathname !== "/login" &&
      window.location.pathname !== "/producer/login"
    ) {
      window.location.href = loginPath;
    }
    throw new PortalHttpError("Please sign in to continue.", 401);
  }
  if (!res.ok) {
    const json = await readPortalJson(res);
    const errorText = String(json?.message || json?.error || "");
    const rawMsg = /^\s*<(?:!doctype\b|html\b)/i.test(errorText) || !errorText
      ? `HTTP ${res.status}`
      : errorText;
    const refId = typeof json?.referenceId === "string" ? json.referenceId : undefined;
    const cloudflareRay = res.headers.get("cf-ray") || undefined;
    if (res.status >= 500) {
      captureAdminException(new Error(rawMsg), {
        path,
        method: options.method || "GET",
        status: res.status,
        referenceId: refId,
        cloudflareRay,
      });
    }
    const isUpload = (isForm && path.includes("/storage/upload")) || path.startsWith("/admin/producers/documents?");
    if (isUpload && (res.status === 504 || res.status === 524)) {
      const reference = refId || cloudflareRay;
      const suffix = reference ? ` (Ref: ${reference})` : "";
      throw new PortalHttpError(`The storage upload timed out. Please try again.${suffix}`, res.status);
    }
    throw new PortalHttpError(sanitizePortalError(rawMsg, res.status, refId), res.status);
  }
  return res;
}

async function readPortalJson(res: Response) {
  if (!res.ok && res.headers.get("content-type")?.toLowerCase().includes("text/html")) {
    void res.body?.cancel().catch(() => {});
    return {};
  }
  const text = await res.text();
  let json: any = {};
  try {
    json = text ? JSON.parse(text) : {};
  } catch {
    json = { message: text.trim() };
  }
  return json;
}

export async function apiRequest<T = any>(path: string, options: RequestInit = {}): Promise<T> {
  const json = await readPortalJson(await requestPortalResponse(path, options));
  return (json?.data !== undefined ? json.data : json?.result !== undefined ? json.result : json) as T;
}

export const apiGetBlob = async (path: string) => (await requestPortalResponse(path, { method: "GET" })).blob();
// Ordinary JSON reads must not leave a page spinner waiting for the proxy's
// five-minute timeout. Uploads, downloads and streaming use separate methods.
export async function apiGet<T = any>(path: string): Promise<T> {
  const timeout = AbortSignal.timeout(25_000);
  try {
    return await apiRequest<T>(path, { method: "GET", signal: timeout });
  } catch (error) {
    if (timeout.aborted) throw new Error("This page took too long to load. Please try again.");
    throw error;
  }
}

export async function getAdminContentDetails(id: string | number, signal: AbortSignal): Promise<any> {
  const timeout = AbortSignal.timeout(16_000);
  try {
    return await apiRequest(`/admin/movies/${encodeURIComponent(id)}`, { signal: AbortSignal.any([signal, timeout]) });
  } catch (error) {
    if (timeout.aborted || (error instanceof PortalHttpError && [504, 524].includes(error.status))) {
      throw new Error("Content details took too long to load. Please try again.");
    }
    throw error;
  }
}

let brandingSnapshot: { value: any; expires: number } | undefined;
let brandingRequest: Promise<any> | undefined;
export function getPublicSettings<T = any>(force = false): Promise<T> {
  if (brandingRequest) return brandingRequest;
  if (!force && brandingSnapshot && brandingSnapshot.expires > Date.now()) return Promise.resolve(brandingSnapshot.value);
  brandingRequest = apiRequest<T>("/settings/public", { credentials: "omit", signal: AbortSignal.timeout(15_000) })
    .then(value => {
      brandingSnapshot = { value, expires: Date.now() + 30_000 };
      return value;
    }).finally(() => { brandingRequest = undefined; });
  return brandingRequest;
}
export const apiPost = <T = any>(path: string, body?: any) =>
  apiRequest<T>(path, { method: "POST", body: body !== undefined ? JSON.stringify(body) : undefined });
export const apiPut = <T = any>(path: string, body?: any) =>
  apiRequest<T>(path, { method: "PUT", body: body !== undefined ? JSON.stringify(body) : undefined });
export const apiDelete = <T = any>(path: string) => apiRequest<T>(path, { method: "DELETE" });

export async function apiUpload(path: string, file: File, fieldName = "file", signal?: AbortSignal): Promise<any> {
  // Resolve an expired cookie before nginx buffers the multipart body. The
  // ordinary portal request path performs a single authorized refresh/retry.
  if (path.startsWith("/storage/upload")) {
    await apiRequest("/admin/session", { method: "GET", signal: signal ? AbortSignal.any([signal, AbortSignal.timeout(15_000)]) : AbortSignal.timeout(15_000) });
  }
  const fd = new FormData();
  fd.append(fieldName, file);
  return apiRequest(path, { method: "POST", body: fd, signal });
}

export async function apiUploadProducerDocument(file: File, folder: string, onProgress: (percent: number) => void): Promise<string> {
  if (file.size > 32 * 1024 * 1024) throw new Error("Document exceeds 32 MB.");
  const path = `/admin/producers/documents?folder=${encodeURIComponent(folder)}`;
  const res = await requestPortalResponse(path, {
    method: "POST",
    headers: { "Content-Type": "application/octet-stream" },
    body: file,
  }, true, (input, options) => new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", String(input));
    xhr.timeout = 110_000;
    new Headers(options?.headers).forEach((value, key) => xhr.setRequestHeader(key, value));
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(Math.floor(event.loaded * 100 / event.total));
    };
    xhr.onload = () => {
      const headers = new Headers();
      for (const line of xhr.getAllResponseHeaders().trim().split(/[\r\n]+/)) {
        const colon = line.indexOf(":");
        if (colon > 0) headers.append(line.slice(0, colon), line.slice(colon + 1).trim());
      }
      resolve(new Response(xhr.responseText || null, { status: xhr.status, headers }));
    };
    xhr.onerror = () => reject(new Error("Network error"));
    xhr.onabort = () => reject(new DOMException("Document upload cancelled", "AbortError"));
    xhr.ontimeout = () => reject(new DOMException("Document upload timed out", "TimeoutError"));
    onProgress(0);
    xhr.send(file);
  }));
  const data = await readPortalJson(res);
  if (typeof data?.url !== "string" || !data.url) throw new Error("The server did not return a document link.");
  return data.url;
}

export function extractArray<T = any>(data: any): T[] {
  if (Array.isArray(data)) return data;
  if (Array.isArray(data?.content)) return data.content;
  if (Array.isArray(data?.items)) return data.items;
  if (Array.isArray(data?.rows)) return data.rows;
  if (Array.isArray(data?.logs)) return data.logs;
  if (Array.isArray(data?.events)) return data.events;
  if (Array.isArray(data?.data)) return data.data;
  if (Array.isArray(data?.result)) return data.result;
  return [];
}
