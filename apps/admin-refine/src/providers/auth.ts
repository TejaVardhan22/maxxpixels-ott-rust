import { getPortalDeviceId } from "../utils/deviceInfo";
import type { AuthProvider } from "@refinedev/core";
import { API_BASE, apiGet, clearPortalSession, hasPortalSession, PortalHttpError, USER_KEY } from "./api";
import { captureAdminException, isProducerPortalContext } from "./monitoring";

let adminSessionCheck: Promise<boolean> | undefined;
export async function hasAdminSession(): Promise<boolean> {
  if (isProducerPortalContext() || !hasPortalSession()) return false;
  // Share only concurrent checks, never cache authorization across requests.
  return adminSessionCheck ??= checkAdminSession().finally(() => { adminSessionCheck = undefined; });
}

async function checkAdminSession(): Promise<boolean> {
  if (isProducerPortalContext() || !hasPortalSession()) return false;
  try {
    const session = await apiGet<{ allowed: boolean }>("/admin/session");
    return session.allowed === true;
  } catch (error) {
    if (error instanceof PortalHttpError && (error.status === 401 || error.status === 403)) return false;
    throw error;
  }
}

export const authProvider: AuthProvider = {
  login: async ({ email, password }) => {
    try {
      const res = await fetch(`${API_BASE}/auth/portal-login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password, deviceId: getPortalDeviceId(), platform: "WEB", portal: "admin" }),
      });

      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        if (res.status >= 500) {
          captureAdminException(new Error(body?.message || `Admin login HTTP ${res.status}`), {
            source: "admin-auth-login",
            status: res.status,
          });
        }
        return {
          success: false,
          error: { message: body?.message || "Invalid email or password", name: "LoginError" },
        };
      }

      const payload = body?.data ?? body?.result ?? body;
      const signedIn = payload?.portalSession === true;
      const user = payload?.user || { email, fullName: email };

      if (signedIn) {
        localStorage.setItem(USER_KEY, JSON.stringify(user));
        return { success: true, redirectTo: "/dashboard" };
      }

      return {
        success: false,
        error: { message: "No token received from server", name: "LoginError" },
      };
    } catch (error: any) {
      captureAdminException(error, { source: "admin-auth-login-network" });
      return {
        success: false,
        error: { message: error?.message ?? "Login failed", name: "LoginError" },
      };
    }
  },

  logout: async () => {
    await clearPortalSession();
    return { success: true, redirectTo: "/login" };
  },

  check: async () => {
    if (isProducerPortalContext()) {
      return hasPortalSession()
        ? { authenticated: true }
        : { authenticated: false, redirectTo: window.location.hostname.toLowerCase().startsWith("producer.") ? "/login" : "/producer/login" };
    }
    if (await hasAdminSession()) return { authenticated: true };
    return {
      authenticated: false,
      error: { message: "Not authenticated", name: "NotAuthenticated" },
      redirectTo: "/login",
    };
  },

  getPermissions: async () => {
    try {
      const user = JSON.parse(localStorage.getItem(USER_KEY) || "{}");
      return user?.roles ?? [];
    } catch {
      return [];
    }
  },

  getIdentity: async () => {
    try {
      const raw = localStorage.getItem(USER_KEY);
      if (!raw) return null;
      const u = JSON.parse(raw);
      return { ...u, name: u.fullName || u.name || u.email || "Admin" };
    } catch {
      return null;
    }
  },

  onError: async (error: any) => {
    if (error?.status === 401 || error?.status === 403) {
      await clearPortalSession();
      return { error, logout: true, redirectTo: "/login" };
    }
    if (error?.status !== 404) {
      captureAdminException(error, { source: "refine.authProvider.onError", status: error?.status });
    }
    return { error };
  },
};
