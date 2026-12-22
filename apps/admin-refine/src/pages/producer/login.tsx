'use client';
import { usePortalAuthenticator } from "../../components/PortalAuthenticator";

import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { Button, Card, Input, Typography, message } from "antd"
import { getPublicSettings, apiPost, clearPortalSession, USER_KEY } from "../../providers/api";
import { getPortalDeviceId, registerPortalDevice } from "../../utils/deviceInfo";

const { Title, Text } = Typography;

export const ProducerLoginPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [brandLogo, setBrandLogo] = useState<string>("");
  const [brandName, setBrandName] = useState<string>("Producer Studio");
  const [logoFailed, setLogoFailed] = useState(false);
  const authenticator = usePortalAuthenticator();

  useEffect(() => {
    getPublicSettings<any>()
      .then((res) => {
        const s = res?.settings && typeof res.settings === "object" ? res.settings : res || {};
        const logo = String(s.darkLogoUrl || s.logoUrl || res?.darkLogoUrl || res?.logoUrl || "").trim();
        const name = String(s.appShortName || s.appName || res?.appName || "").trim();
        if (logo) setBrandLogo(logo);
        if (name) setBrandName(`${name} Portal`);
      })
      .catch(() => {});
  }, []);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!email || !password) {
      message.warning("Please enter email and password");
      return;
    }
    setLoading(true);
    try {
      const data = await apiPost<any>("/auth/portal-login", { email, password, deviceId: getPortalDeviceId(), platform: "WEB", portal: "producer", ...authenticator.challenge });
      if (authenticator.advance(data)) return;
      if (data?.portalSession !== true) {
        throw new Error("Invalid login response from server");
      }
      const rawRoles = Array.isArray(data?.user?.roles)
        ? data.user.roles
        : Array.isArray(data?.roles)
        ? data.roles
        : [];
      const roles = rawRoles.map((r: any) => String(r).toUpperCase());
      const allowedRoles = ["PRODUCER", "ROLE_PRODUCER", "ADMIN", "ROLE_ADMIN", "SUPER_ADMIN", "ROLE_SUPER_ADMIN"];
      if (roles.length > 0 && !roles.some((r: string) => allowedRoles.includes(r))) {
        await clearPortalSession();
        throw new Error("This account does not have Producer Portal access");
      }
      if (data?.user) {
        localStorage.setItem(USER_KEY, JSON.stringify(data.user));
      } else {
        localStorage.setItem(USER_KEY, JSON.stringify({ email, name: email.split("@")[0] }));
      }
      registerPortalDevice("PRODUCER_DASHBOARD").catch(() => {});
      message.success("Welcome to Producer Studio!");
      const isProducerHost = typeof window !== "undefined" && window.location.hostname.toLowerCase().startsWith("producer.");
      navigate(isProducerHost ? "/dashboard" : "/producer/dashboard", { replace: true });
    } catch (err: any) {
      message.error(err?.message || "Invalid email or password");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div
      className="admin-login"
      style={{
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
        minHeight: "100vh",
        backgroundColor: "#0a0b0e",
      }}
    >
      <Card
        className="admin-login-card"
        style={{
          width: 400,
          backgroundColor: "#12151c",
          border: "1px solid #1e2230",
          borderRadius: 12,
        }}
        styles={{ body: { padding: 36 } }}
      >
        <div style={{ textAlign: "center", marginBottom: 28 }}>
          {brandLogo && !logoFailed ? (
            <img
              src={brandLogo}
              alt={brandName}
              onError={() => setLogoFailed(true)}
              style={{ maxHeight: 52, maxWidth: 220, objectFit: "contain", margin: "0 auto 14px", display: "block" }}
            />
          ) : (
            <div
              style={{
                width: 48,
                height: 48,
                background: "linear-gradient(135deg, #1a4cd8 0%, #c725a3 100%)",
                borderRadius: 12,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                margin: "0 auto 16px",
              }}
            >
              <svg
                width="24"
                height="24"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                style={{ color: "#ffffff" }}
              >
                <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
                <path d="M15 3h6v5h-6v12"></path>
                <path d="M9 3v5h5v6h-5"></path>
              </svg>
            </div>
          )}
          <Title level={3} style={{ color: "#ffffff", marginBottom: 6 }}>
            {brandName}
          </Title>
          <Text type="secondary" style={{ fontSize: 13 }}>
            Sign in to your Producer Studio
          </Text>
        </div>

        <form onSubmit={handleLogin}>
          <div style={{ marginBottom: 16 }}>
            <Input
              placeholder="producer@yourstudio.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              size="large"
              autoComplete="email"
              disabled={authenticator.active}
            />
          </div>

          <div style={{ marginBottom: 16 }}>
            <Input.Password
              placeholder="Passcode"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              size="large"
              disabled={authenticator.active}
            />
          </div>

          {authenticator.field}
          <Button
            type="primary"
            htmlType="submit"
            block
            size="large"
            loading={loading}
            disabled={!authenticator.ready}
            style={{
              height: 44,
              fontWeight: 700,
              background: "linear-gradient(135deg, #1a4cd8 0%, #c725a3 100%)",
              border: "none",
            }}
          >
            {authenticator.active ? "Verify and sign in" : "Sign in"}
          </Button>
        </form>
      </Card>
    </div>
  );
};

export default ProducerLoginPage;
