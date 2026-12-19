import React from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import { AdminErrorFallback, captureAdminException } from "./providers/monitoring";

class AdminErrorBoundary extends React.Component<React.PropsWithChildren, { error: unknown; failed: boolean }> {
  state = { error: null, failed: false };
  static getDerivedStateFromError(error: unknown) { return { error, failed: true }; }
  componentDidCatch(error: Error) { captureAdminException(error, { source: "react-boundary" }); }
  render() {
    if (this.state.failed) return <AdminErrorFallback error={this.state.error} resetError={() => this.setState({ error: null, failed: false })} />;
    return this.props.children;
  }
}
window.addEventListener("error", event => captureAdminException(event.error || new Error("Window error"), { source: "window-error" }));
window.addEventListener("unhandledrejection", event => captureAdminException(event.reason, { source: "unhandled-rejection" }));
const container = document.getElementById("root") as HTMLElement;
createRoot(container).render(<React.StrictMode><AdminErrorBoundary><App /></AdminErrorBoundary></React.StrictMode>);
