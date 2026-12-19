import React from "react";
import { USER_KEY } from "./api";

export function isProducerPortalContext(): boolean {
  if (typeof window === "undefined") return false;
  return (
    window.location.hostname.toLowerCase().startsWith("producer.") ||
    window.location.pathname.startsWith("/producer")
  );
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
      "We ran into a temporary issue loading this view. Please try again."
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
