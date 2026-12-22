import React, { lazy, Suspense, useEffect, useState } from "react";
import { Refine } from "@refinedev/core";
import { RefineKbar, RefineKbarProvider } from "@refinedev/kbar";
import "@refinedev/antd/dist/reset.css";

import { App as AntdApp, Button, Layout, Dropdown, Avatar, Drawer, Result, Spin, Typography } from "antd";
import { BrowserRouter, Route, Routes, Outlet, Navigate, useNavigate, useLocation } from "react-router";
import routerProvider, { UnsavedChangesNotifier, DocumentTitleHandler } from "@refinedev/react-router";
import { LogoutOutlined, SettingOutlined, MenuOutlined } from "@ant-design/icons";

import { ColorModeContextProvider } from "./contexts/color-mode";
import { dataProvider } from "./providers/data";
import { authProvider, hasAdminSession } from "./providers/auth";
import { getPublicSettings, hasPortalSession, clearPortalSession, USER_KEY } from "./providers/api";
import Sidebar from "./components/sidebar";
import "./styles/admin-responsive.css";

import LoginPage from "./pages/login";
const DashboardPage = lazy(() => import("./pages/dashboard"));
const AnalyticsPage = lazy(() => import("./pages/analytics"));
const MoviesPage = lazy(() => import("./pages/movies").then(module => ({ default: module.MoviesPage })));
const MovieFormPage = lazy(() => import("./pages/movies/MovieFormPage"));
const SeriesPage = lazy(() => import("./pages/series").then(module => ({ default: module.SeriesPage })));
const LiveTVPage = lazy(() => import("./pages/live").then(module => ({ default: module.LiveTVPage })));
const CategoriesPage = lazy(() => import("./pages/catalog/CategoriesPage").then(module => ({ default: module.CategoriesPage })));
const BannersCmsPage = lazy(() => import("./pages/cms/BannersCmsPage").then(module => ({ default: module.BannersCmsPage })));
const HomeCmsPage = lazy(() => import("./pages/cms/HomeCmsPage"));
const IntroVideoPage = lazy(() => import("./pages/cms/IntroVideoPage"));
const LegalPagesPage = lazy(() => import("./pages/cms/LegalPagesPage"));
const UsersPage = lazy(() => import("./pages/users").then(module => ({ default: module.UsersPage })));

const ProducerLoginPage = lazy(() => import("./pages/producer/login").then(module => ({ default: module.ProducerLoginPage })));
const ProducerDashboardPage = lazy(() => import("./pages/producer/dashboard"));

const PlansPage = lazy(() => import("./pages/commerce/PlansPage").then(module => ({ default: module.PlansPage })));
const PaymentsPage = lazy(() => import("./pages/commerce/PaymentsPage").then(module => ({ default: module.PaymentsPage })));
const TVODPurchasesPage = lazy(() => import("./pages/commerce/TVODPurchasesPage").then(module => ({ default: module.TVODPurchasesPage })));
const CouponsPage = lazy(() => import("./pages/commerce/CouponsPage").then(module => ({ default: module.CouponsPage })));
const AdsProducersPage = lazy(() => import("./pages/monetization/AdsProducersPage").then(module => ({ default: module.AdsProducersPage })));
const ProducerDetailPage = lazy(() => import("./pages/monetization/ProducerDetailPage"));
const MarketingAgentsPage = lazy(() => import("./pages/monetization/MarketingAgentsPage"));
const ProducerOnboardingPage = lazy(() => import("./pages/monetization/ProducerOnboardingPage"));
const ProducerReviewsPage = lazy(() => import("./pages/monetization/ProducerReviewsPage"));
const NotificationsPage = lazy(() => import("./pages/ops/NotificationsPage"));
const SystemHealthPage = lazy(() => import("./pages/ops/SystemHealthPage"));
const SettingsSecurityPage = lazy(() => import("./pages/ops/SettingsSecurityPage"));
const SystemSettingsPage = lazy(() => import("./pages/ops/SystemSettingsPage"));
const RolesSecurityPage = lazy(() => import("./pages/ops/RolesSecurityPage"));
const PlatformAdminPage = lazy(() => import("./pages/ops/PlatformAdminPage"));
const AdminAuditLogPage = lazy(() => import("./pages/ops/AdminAuditLogPage"));

const { Sider, Header, Content } = Layout;
const { Title } = Typography;

const getUser = () => {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY) || "{}");
  } catch {
    return {};
  }
};

const isUploadedAssetUrl = (raw: unknown): boolean => {
  const v = String(raw || "").trim();
  if (!v) return false;
  const lower = v.toLowerCase();
  // Ignore broken legacy seed placeholders so real uploaded URLs win
  if (
    lower === "assets/logo.png" ||
    lower === "/assets/logo.png" ||
    lower === "/branding/favicon.ico" ||
    lower === "branding/favicon.ico"
  ) {
    return false;
  }
  return (
    lower.startsWith("http://") ||
    lower.startsWith("https://") ||
    lower.startsWith("data:") ||
    lower.startsWith("/api/")
  );
};

const pickAssetUrl = (candidates: unknown[]): string => {
  for (const c of candidates) {
    if (isUploadedAssetUrl(c)) return String(c).trim();
  }
  return "";
};

const extractBranding = (res: any) => {
  const s = res?.settings && typeof res.settings === "object" ? res.settings : res || {};
  const logo = pickAssetUrl([
    s.logoUrl,
    s.darkLogoUrl,
    res?.logoUrl,
    res?.darkLogoUrl,
    s.logo_url,
    s.dark_logo_url,
    s.APP_LOGO_URL,
    s.app_logo,
  ]);
  const name = String(
    s.appShortName ||
      s.app_short_name ||
      s.appName ||
      s.app_name ||
      res?.appShortName ||
      res?.appName ||
      "MaxxPixels"
  ).trim();
  // Prefer an actually uploaded favicon; otherwise fall back to the uploaded logo
  const favicon = pickAssetUrl([
    s.faviconUrl,
    s.favicon_url,
    res?.faviconUrl,
    res?.favicon_url,
    logo,
  ]);
  return { logo, name, favicon };
};

const applyFavicon = (rawUrl: string) => {
  const url = String(rawUrl || "").trim();
  if (!url || typeof document === "undefined") return;
  const href =
    url.startsWith("http://") || url.startsWith("https://") || url.startsWith("data:") || url.startsWith("/")
      ? url
      : `/${url}`;

  // Remove all existing static/dynamic icon links so browsers don't keep static /icon.png
  document
    .querySelectorAll("link[rel='icon'], link[rel='shortcut icon'], link[rel='apple-touch-icon']")
    .forEach((el) => el.parentNode?.removeChild(el));

  for (const rel of ["icon", "shortcut icon", "apple-touch-icon"]) {
    const link = document.createElement("link");
    link.rel = rel;
    link.href = href;
    document.head.appendChild(link);
  }
};

function AdminLayoutGate() {
  const [allowed, setAllowed] = useState<boolean | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let active = true;
    void hasAdminSession()
      .then(result => { if (active) setAllowed(result); })
      .catch(() => { if (active) setUnavailable(true); });
    return () => { active = false; };
  }, [attempt]);

  if (unavailable) return (
    <Result
      status="warning"
      title="Unable to check your Admin session"
      subTitle="Check your connection and try again."
      extra={<Button type="primary" onClick={() => {
        setUnavailable(false);
        setAttempt(current => current + 1);
      }}>Try again</Button>}
    />
  );
  if (allowed === null) return <Spin fullscreen />;
  if (!allowed) return <Navigate to="/login" replace />;
  return <MainLayout />;
}

const MOBILE_NAV_QUERY = "(max-width: 1023px)";

const MainLayout: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [compact, setCompact] = useState(() => window.matchMedia(MOBILE_NAV_QUERY).matches);
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    const media = window.matchMedia(MOBILE_NAV_QUERY);
    const update = () => {
      setCompact(media.matches);
      if (!media.matches) setMenuOpen(false);
    };
    update();
    media.addEventListener("change", update);
    document.body.classList.add("admin-console");
    return () => {
      media.removeEventListener("change", update);
      document.body.classList.remove("admin-console");
    };
  }, []);

  useEffect(() => {
    setMenuOpen(false);
  }, [location.pathname, location.search]);
  const token = hasPortalSession();
  const user = getUser();
  const [brandLogo, setBrandLogo] = useState<string>("");
  const [brandName, setBrandName] = useState<string>("MaxxPixels");
  const [logoFailed, setLogoFailed] = useState(false);

  useEffect(() => {
    const loadBrand = async (event?: Event) => {
      try {
        const res = await getPublicSettings<any>(Boolean(event));
        const { logo, name, favicon } = extractBranding(res);
        if (logo) {
          setBrandLogo(logo);
          setLogoFailed(false);
        }
        if (name) setBrandName(name);
        if (favicon) applyFavicon(favicon);
      } catch {
        // ignore branding fetch errors
      }
    };
    loadBrand();
    window.addEventListener("branding-updated", loadBrand);
    return () => window.removeEventListener("branding-updated", loadBrand);
  }, []);

  if (!token) {
    return <Navigate to="/login" replace />;
  }

  const handleLogout = () => {
    void clearPortalSession();
    navigate("/login", { replace: true });
  };

  const menuClickHandler = ({ key }: { key: React.Key }) => {
    if (key === "logout") handleLogout();
    if (key === "settings") navigate("/admin/settings");
  };

  const navigation = (
    <div className="admin-navigation">
          <div
            style={{
              padding: "16px 20px",
              display: "flex",
              alignItems: "center",
              gap: 10,
              borderBottom: "1px solid #1e2230",
              cursor: "pointer",
            }}
            onClick={() => { setMenuOpen(false); navigate("/admin/dashboard"); }}
          >
            {brandLogo && !logoFailed ? (
              <div style={{ display: "flex", flexDirection: "column", gap: 4 }}>
                <img
                  src={brandLogo}
                  alt={brandName}
                  onError={() => setLogoFailed(true)}
                  style={{ maxHeight: 34, maxWidth: 180, objectFit: "contain", display: "block" }}
                />
                <span style={{ fontSize: 10, fontWeight: 700, color: "#e50914", letterSpacing: 0.6 }}>
                  CONSOLE ADMIN
                </span>
              </div>
            ) : (
              <>
                <img
                  src="/icon.png"
                  alt={brandName}
                  style={{
                    width: 34,
                    height: 34,
                    borderRadius: 8,
                    objectFit: "cover",
                    display: "block",
                  }}
                />
                <div>
                  <Title level={5} style={{ margin: 0, color: "#ffffff", fontWeight: 800, fontSize: 15, lineHeight: 1.15 }}>
                    {brandName}
                  </Title>
                  <span style={{ fontSize: 10, fontWeight: 700, color: "#e50914", letterSpacing: 0.6 }}>
                    CONSOLE ADMIN
                  </span>
                </div>
              </>
            )}
          </div>
      <div className="admin-navigation-menu">
        <Sidebar onNavigate={() => setMenuOpen(false)} />
      </div>
    </div>
  );

  return (
    <Layout className="admin-shell">
      {compact ? (
        <Drawer
          title="Admin navigation"
          placement="left"
          open={menuOpen}
          onClose={() => setMenuOpen(false)}
          width={300}
          rootClassName="admin-mobile-nav"
          styles={{ body: { padding: 0, minHeight: 0 }, header: { background: "#0e1017" } }}
        >
          {navigation}
        </Drawer>
      ) : (
        <Sider width={260} className="admin-desktop-sider">
          {navigation}
        </Sider>
      )}
      <Layout className="admin-main-layout">
        <Header className="admin-header">
          {compact && (
            <div className="admin-mobile-header">
              <Button
                type="text"
                icon={<MenuOutlined />}
                aria-label="Open navigation"
                aria-expanded={menuOpen}
                onClick={() => setMenuOpen(true)}
                className="admin-menu-trigger"
              />
              <div className="admin-mobile-brand">
                {brandLogo && !logoFailed ? (
                  <img src={brandLogo} alt={brandName} onError={() => setLogoFailed(true)} />
                ) : (
                  <span>{brandName}</span>
                )}
                <span className="admin-mobile-label">Admin</span>
              </div>
            </div>
          )}
          <Dropdown
            trigger={["click"]}
            menu={{
              items: [
                { label: "System Settings", key: "settings", icon: <SettingOutlined /> },
                { type: "divider" },
                { label: "Sign out", key: "logout", icon: <LogoutOutlined /> },
              ],
              onClick: menuClickHandler,
            }}
          >
            <Button type="text" className="admin-account-trigger" aria-label="Account menu">
              <Avatar style={{ width: 32, height: 32, backgroundColor: "#e50914" }}>
                {(user?.fullName || user?.name || user?.email || "A").charAt(0).toUpperCase()}
              </Avatar>
            </Button>
          </Dropdown>
        </Header>
        <Content className="admin-content">
          <Suspense fallback={<div style={{ display: "grid", placeItems: "center", minHeight: 180 }}><Spin /></div>}><Outlet /></Suspense>
        </Content>
      </Layout>
    </Layout>
  );
};

function App() {
  useEffect(() => {
    const syncGlobalFavicon = async (event?: Event) => {
      try {
        const res = await getPublicSettings<any>(Boolean(event));
        const { favicon } = extractBranding(res);
        if (favicon) applyFavicon(favicon);
      } catch {
        // ignore branding fetch errors
      }
    };
    syncGlobalFavicon();
    window.addEventListener("branding-updated", syncGlobalFavicon);
    return () => window.removeEventListener("branding-updated", syncGlobalFavicon);
  }, []);

  return (
    <BrowserRouter>
      <RefineKbarProvider>
        <ColorModeContextProvider>
          <AntdApp>
            <Refine
              dataProvider={dataProvider}
              authProvider={authProvider}
              routerProvider={routerProvider}
              options={{
                syncWithLocation: true,
                warnWhenUnsavedChanges: true,
              }}
            >
              <Suspense fallback={<Spin fullscreen />}><Routes>
                {typeof window !== "undefined" && window.location.hostname.toLowerCase().startsWith("producer.") ? (
                  <>
                    <Route index element={<Navigate to="/login" replace />} />
                    <Route path="/login" element={<ProducerLoginPage />} />
                    <Route path="/dashboard" element={<ProducerDashboardPage />} />
                    <Route path="/producer/login" element={<ProducerLoginPage />} />
                    <Route path="/producer/dashboard" element={<ProducerDashboardPage />} />
                    <Route path="*" element={<Navigate to="/login" replace />} />
                  </>
                ) : (
                  <>
                <Route path="/login" element={<LoginPage />} />
                <Route path="/producer/login" element={<ProducerLoginPage />} />
                <Route path="/producer/dashboard" element={<ProducerDashboardPage />} />
                <Route element={<AdminLayoutGate />}>
                  <Route index element={<Navigate to="/admin/dashboard" replace />} />
                  <Route path="dashboard" element={<DashboardPage />} />
                  <Route path="analytics" element={<AnalyticsPage />} />
                  <Route path="admin" element={<Navigate to="/admin/dashboard" replace />} />
                  <Route path="admin/dashboard" element={<DashboardPage />} />
                  <Route path="admin/platform-admin" element={<PlatformAdminPage />} />
                  <Route path="admin/analytics" element={<AnalyticsPage />} />

                  {/* Catalog & Master Data */}
                  <Route path="admin/movies" element={<MoviesPage />} />
                  <Route path="admin/movies/new" element={<MovieFormPage />} />
                  <Route path="admin/movies/:id/edit" element={<MovieFormPage />} />
                  <Route path="admin/movies/edit/:id" element={<MovieFormPage />} />
                  <Route path="admin/series" element={<SeriesPage />} />
                  <Route path="admin/series/new" element={<SeriesPage />} />
                  <Route path="admin/series/:id/edit" element={<SeriesPage />} />
                  <Route path="admin/live" element={<LiveTVPage />} />
                  <Route path="admin/basic-details" element={<CategoriesPage />} />
                  <Route path="admin/master-data" element={<CategoriesPage />} />
                  <Route path="admin/categories" element={<CategoriesPage />} />

                  {/* Home CMS, Banners, Intro Video & Legal */}
                  <Route path="admin/cms" element={<HomeCmsPage />} />
                  <Route path="admin/banners" element={<BannersCmsPage defaultTab="home" />} />
                  <Route path="admin/portal-banners" element={<BannersCmsPage defaultTab="portal" />} />
                  <Route path="admin/intro-video" element={<IntroVideoPage />} />
                  <Route path="admin/legal-pages" element={<LegalPagesPage />} />

                  {/* Producers */}
                  <Route path="admin/producers" element={<AdsProducersPage defaultTab="producers" />} />
                  <Route path="admin/producers/:id" element={<ProducerDetailPage />} />
                  <Route path="admin/producers/onboard" element={<ProducerOnboardingPage />} />
                  <Route path="admin/producers/onboarding" element={<ProducerOnboardingPage />} />
                  <Route path="admin/producer-reviews" element={<ProducerReviewsPage />} />

                  {/* Producer Portal moved outside MainLayout */}


                  {/* Users & Commerce */}
                  <Route path="admin/users" element={<UsersPage />} />
                  <Route path="admin/devices" element={<UsersPage />} />
                  <Route path="admin/plans" element={<PlansPage />} />
                  <Route path="admin/subscriptions" element={<PlansPage />} />
                  <Route path="admin/payments" element={<PaymentsPage />} />
                  <Route path="admin/payments/tvod" element={<TVODPurchasesPage />} />
                  <Route path="admin/coupons" element={<CouponsPage />} />
                  <Route path="admin/marketing-agents" element={<MarketingAgentsPage />} />
                  <Route path="admin/ads" element={<AdsProducersPage defaultTab="ads" />} />
                  <Route path="admin/ads/ssai" element={<AdsProducersPage defaultTab="ads" />} />

                  {/* Operations & Security */}
                  <Route path="admin/drm" element={<SettingsSecurityPage defaultTab="drm" />} />
                  <Route path="admin/notifications" element={<NotificationsPage />} />
                  <Route path="admin/system-health" element={<SystemHealthPage />} />
                  <Route path="admin/security" element={<RolesSecurityPage />} />
                  <Route path="admin/audit" element={<AdminAuditLogPage />} />
                  <Route path="admin/settings" element={<SystemSettingsPage />} />
                </Route>
                <Route path="*" element={<Navigate to="/admin/dashboard" replace />} />
                  </>
                )}
              </Routes></Suspense>
              <RefineKbar />
              <UnsavedChangesNotifier />
              <DocumentTitleHandler
                handler={({ resource, action }) => {
                  const label = resource?.meta?.label || resource?.name;
                  if (label && action && action !== "list") {
                    return `${label} (${action}) | MaxxPixels Admin`;
                  }
                  if (label) {
                    return `${label} | MaxxPixels Admin`;
                  }
                  return "MaxxPixels Admin Console";
                }}
              />
            </Refine>
          </AntdApp>
        </ColorModeContextProvider>
      </RefineKbarProvider>
    </BrowserRouter>
  );
}

export default App;
