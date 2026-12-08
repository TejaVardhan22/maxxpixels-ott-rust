import * as Sentry from "@sentry/react";
import React from "react";
import { USER_KEY } from "./api";

let initialized = false;

export function isProducerPortalContext(): boolean {
  if (typeof window === "undefined") return false;
  return (
    window.location.hostname.toLowerCase().startsWith("producer.") ||
    window.location.pathname.startsWith("/producer")
  );
}

export function syncAdminSentryUser(): void {
  if (!initialized) return;
  try {
    const raw = localStorage.getItem(USER_KEY);
    if (!raw) {
      Sentry.setUser(null);
      return;
    }
    const u = JSON.parse(raw);
    if (u?.id || u?.email) {
      Sentry.setUser({
        id: u?.id !== undefined ? String(u.id) : undefined,
        email: u?.email || undefined,
        username: u?.fullName || u?.name || u?.email || undefined,
      });
    } else {
      Sentry.setUser(null);
    }
  } catch {
    Sentry.setUser(null);
  }
}

export function initAdminSentry(): boolean {
  if (initialized) return true;
  const dsn = (import.meta.env.VITE_SENTRY_DSN || "").trim();
  if (!dsn) return false;
  try {
    const loopback = ["localhost", "127.0.0.1", "[::1]"];
    const dsnHost = new URL(dsn).hostname;
    if (loopback.includes(dsnHost) && !loopback.includes(window.location.hostname)) return false;
  } catch {
    return false;
  }

  Sentry.init({
    dsn,
    environment: (import.meta.env.VITE_SENTRY_ENVIRONMENT || import.meta.env.MODE || "development").trim(),
    release: "maxx-admin@0.1.0",
    integrations: [Sentry.browserTracingIntegration()],
    tracesSampleRate: 0.1,
    ignoreErrors: [
      "ResizeObserver loop limit exceeded",
      "ResizeObserver loop completed with undelivered notifications",
      "Unauthorized",
    ],
  });

  initialized = true;
  syncAdminSentryUser();
  return true;
}

export function captureAdminException(error: unknown, extra?: Record<string, unknown>): void {
  const isProducer = isProducerPortalContext();
  const appTag = isProducer ? "PRODUCER" : "ADMIN";

  if (typeof window !== "undefined") {
    const rawPath = String(extra?.path || window.location.pathname || "");
    if (!rawPath.includes("logs/client-error")) {
      let userEmail: string | undefined;
      try {
        const rawUser = localStorage.getItem(USER_KEY);
        if (rawUser) {
          userEmail = JSON.parse(rawUser)?.email;
        }
      } catch {}
      const errMsg = error instanceof Error ? error.message : String(error || "Portal error");
      const errStack = error instanceof Error ? error.stack || "" : "";
      const statusCode = Number(extra?.status || 0);
      void fetch("/api/v1/logs/client-error", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          app: appTag,
          level: "ERROR",
          method: typeof extra?.method === "string" ? extra.method : undefined,
          path: rawPath,
          statusCode: Number.isFinite(statusCode) ? statusCode : 0,
          userEmail,
          message: errMsg,
          rawError: errMsg,
          stackTrace: errStack,
          extra,
        }),
      }).catch(() => {});
    }
  }

  if (!initialized && !initAdminSentry()) return;
  syncAdminSentryUser();
  Sentry.withScope((scope) => {
    scope.setTag("portal", isProducer ? "producer" : "admin");
    if (extra) {
      for (const [k, v] of Object.entries(extra)) {
        scope.setExtra(k, v);
      }
    }
    Sentry.captureException(error);
  });
}

export function AdminErrorFallback({
  resetError,
}: {
  error: unknown;
  resetError: () => void;
}): React.ReactElement {
  return React.createElement(
    "div",
    {
      style: {
        minHeight: "100vh",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        backgroundColor: "#0f172a",
        color: "#f8fafc",
        padding: "24px",
        textAlign: "center",
        fontFamily: "system-ui, -apple-system, sans-serif",
      },
    },
    React.createElement("h2", { style: { marginBottom: "8px", fontSize: "20px" } }, "Something went wrong"),
    React.createElement(
      "p",
      { style: { color: "#94a3b8", marginBottom: "16px", maxWidth: "480px" } },
      "We ran into a temporary issue loading this view. Our team has been notified."
    ),
    React.createElement(
      "button",
      {
        type: "button",
        onClick: resetError,
        style: {
          backgroundColor: "#f59e0b",
          color: "#0f172a",
          border: "none",
          borderRadius: "6px",
          padding: "10px 20px",
          fontWeight: 600,
          cursor: "pointer",
        },
      },
      "Reload View"
    )
  );
}
