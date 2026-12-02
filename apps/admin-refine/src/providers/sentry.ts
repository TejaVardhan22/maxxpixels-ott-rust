import * as Sentry from "@sentry/react";
import React from "react";
import { USER_KEY } from "./api";

let initialized = false;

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
  if (!initialized && !initAdminSentry()) return;
  syncAdminSentryUser();
  Sentry.withScope((scope) => {
    if (extra) {
      for (const [k, v] of Object.entries(extra)) {
        scope.setExtra(k, v);
      }
    }
    Sentry.captureException(error);
  });
}

export function AdminErrorFallback({
  error,
  resetError,
}: {
  error: unknown;
  resetError: () => void;
}): React.ReactElement {
  const message = error instanceof Error ? error.message : String(error || "Unexpected error");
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
    React.createElement("p", { style: { color: "#94a3b8", marginBottom: "16px", maxWidth: "480px" } }, message),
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
