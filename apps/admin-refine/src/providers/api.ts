import { captureAdminException } from "./sentry";

export const API_BASE = import.meta.env.VITE_API_URL || "/api/v1";
export const TOKEN_KEY = "admin_token";
export const USER_KEY = "admin_user";

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || "";
}

export function authHeaders(extra: Record<string, string> = {}): Record<string, string> {
  const token = getToken();
  return {
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...extra,
  };
}

function resolveUrl(path: string): string {
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  if (path.startsWith("/api/")) return path;
  return `${API_BASE}${path.startsWith("/") ? path : `/${path}`}`;
}

export async function apiRequest<T = any>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const isForm = options.body instanceof FormData;
  const headers: Record<string, string> = {
    ...authHeaders(isForm ? {} : { "Content-Type": "application/json" }),
    ...((options.headers as Record<string, string>) || {}),
  };

  let res: Response;
  try {
    res = await fetch(resolveUrl(path), { ...options, headers });
  } catch (err) {
    captureAdminException(err, { path, method: options.method || "GET" });
    throw err;
  }
  if (res.status === 401) {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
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
    throw new Error("Unauthorized");
  }
  const text = await res.text();
  let json: any = {};
  try {
    json = text ? JSON.parse(text) : {};
  } catch {
    const trimmed = text.trim();
    const isHtml = /^<!doctype html|^<html/i.test(trimmed);
    json = { message: isHtml ? `Backend gateway error (HTTP ${res.status})` : trimmed };
  }
  if (!res.ok) {
    const err = new Error(json?.message || json?.error || `HTTP ${res.status}`);
    if (res.status >= 500) {
      captureAdminException(err, {
        path,
        method: options.method || "GET",
        status: res.status,
      });
    }
    throw err;
  }
  return (json?.data !== undefined ? json.data : json?.result !== undefined ? json.result : json) as T;
}

export const apiGet = <T = any>(path: string) => apiRequest<T>(path, { method: "GET" });
export const apiPost = <T = any>(path: string, body?: any) =>
  apiRequest<T>(path, { method: "POST", body: body !== undefined ? JSON.stringify(body) : undefined });
export const apiPut = <T = any>(path: string, body?: any) =>
  apiRequest<T>(path, { method: "PUT", body: body !== undefined ? JSON.stringify(body) : undefined });
export const apiDelete = <T = any>(path: string) => apiRequest<T>(path, { method: "DELETE" });

export async function apiUpload(path: string, file: File, fieldName = "file"): Promise<any> {
  const fd = new FormData();
  fd.append(fieldName, file);
  return apiRequest(path, { method: "POST", body: fd });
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
