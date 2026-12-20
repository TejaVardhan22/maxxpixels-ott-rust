import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { Card, Tabs, Table, Button, Space, Tag, message, Typography, Form, Input, Switch, Row, Col, Statistic, Divider, Alert, Drawer, Descriptions, Modal } from "antd";
import { ReloadOutlined, CheckOutlined, CloseOutlined, SaveOutlined, EyeOutlined, KeyOutlined, CopyOutlined, EditOutlined } from "@ant-design/icons";
import { apiGet, apiPost, apiPut, extractArray } from "../../providers/api";
import { ProducerMFASetting } from "../../components/ProducerMFASetting";

const ADMOB_UNIT_ID = /^ca-app-pub-[0-9]{16}\/[0-9]{10}$/;
const ADMOB_APP_ID = /^ca-app-pub-[0-9]{16}~[0-9]{10}$/;

const PRODUCER_PORTAL_URL = "https://producer.maxxpixels.com/login";

const copyProducerLoginDetails = (email?: string, password?: string) => {
  const lines = [
    "MaxxPixels Producer Portal Login Details",
    `Portal URL: ${PRODUCER_PORTAL_URL}`,
    `Email: ${email || "—"}`,
  ];
  if (password) lines.push(`Password: ${password}`);
  const text = lines.join("\n");
  if (navigator.clipboard?.writeText) {
    navigator.clipboard.writeText(text).then(
      () => message.success("Login details copied to clipboard"),
      () => message.error("Failed to copy login details")
    );
  } else {
    message.info(text);
  }
};

type AVODAdTags = { maxxPixels?: string; inMobi?: string };
type AVODAdBreakSettings = { midRollSeconds: number[] | null; midRoll: AVODAdTags; postRoll: AVODAdTags };
type AVODAdBreakForm = { midRollTimes?: string; midRoll?: AVODAdTags; postRoll?: AVODAdTags };

export const AdsProducersPage: React.FC<{ defaultTab?: "ads" | "producers" | "agents" }> = ({ defaultTab = "ads" }) => {
  const producersOnly = defaultTab === "producers";
  const [ads, setAds] = useState<any[]>([]);
  const [producers, setProducers] = useState<any[]>([]);
  const [agents, setAgents] = useState<any[]>([]);
  const [perf, setPerf] = useState<any>({});
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [avodVastTag, setAvodVastTag] = useState("");
  const [avodVastReady, setAvodVastReady] = useState(false);
  const [savedAvodVastTag, setSavedAvodVastTag] = useState("");
  const [savingAvodVast, setSavingAvodVast] = useState(false);
  const [inmobiVastTag, setInMobiVastTag] = useState("");
  const [inmobiVastReady, setInMobiVastReady] = useState(false);
  const [savedInMobiVastTag, setSavedInMobiVastTag] = useState("");
  const [savingInMobiVast, setSavingInMobiVast] = useState(false);
  const [breakSettingsReady, setBreakSettingsReady] = useState(false);
  const [savingBreakSettings, setSavingBreakSettings] = useState(false);
  const [breakForm] = Form.useForm<AVODAdBreakForm>();

  const [producerMfaRequired, setProducerMfaRequired] = useState<boolean | null>(null);
  const [savingProducerMfa, setSavingProducerMfa] = useState(false);
  const [viewProducer, setViewProducer] = useState<any>(null);
  const [form] = Form.useForm();
  const navigate = useNavigate();

  const load = async () => {
    setLoading(true);
    try {
      const [a, p, m, settingsRes, perfRes] = await Promise.all([
        apiGet("/admin/ads/campaigns").catch(() => []),
        apiGet("/admin/producers").catch(() => []),
        apiGet("/admin/marketing/agents").catch(() => []),
        apiGet("/admin/settings").catch(() => ({})),
        apiGet("/admin/ads/performance").catch(() => ({})),
      ]);
      setAds(extractArray(a));
      setProducers(extractArray(p));
      setAgents(extractArray(m));
      setPerf(perfRes || {});
      const s = (settingsRes as any)?.settings || settingsRes || {};
      form.setFieldsValue({
        admob_enabled: String(s.admob_enabled ?? s.admobEnabled ?? "false") === "true",
        admob_inspector_enabled: ["true", "1", "yes", "on"].includes(String(s.admob_inspector_enabled ?? "false").trim().toLowerCase()),
        admob_banner_enabled: !["false", "0", "no", "off"].includes(String(s.admob_banner_enabled ?? "true").trim().toLowerCase()),
        admob_interstitial_enabled: !["false", "0", "no", "off"].includes(String(s.admob_interstitial_enabled ?? "true").trim().toLowerCase()),
        admob_test_mode: String(s.admob_test_mode ?? s.admobTestMode ?? "false") === "true",
        admob_app_id: s.admob_app_id || s.admobAppId || "",
        admob_banner_id: s.admob_banner_id || s.admobBannerId || "",
        admob_interstitial_id: s.admob_interstitial_id || s.admobInterstitialId || "",
        admob_rewarded_id: s.admob_rewarded_id || s.admobRewardedId || "",
        admob_native_id: s.admob_native_id || s.admobNativeId || "",
        meta_enabled: String(s.meta_enabled ?? "false") === "true",
        meta_app_id: s.meta_app_id || "",
        meta_placement_banner: s.meta_placement_banner || "",
        meta_placement_interstitial: s.meta_placement_interstitial || "",
        meta_placement_rewarded: s.meta_placement_rewarded || "",
        inmobi_enabled: String(s.inmobi_enabled ?? "false") === "true",
        inmobi_account_id: s.inmobi_account_id || "",
        inmobi_banner_placement: s.inmobi_banner_placement || "",
        inmobi_interstitial_placement: s.inmobi_interstitial_placement || "",
        inmobi_rewarded_placement: s.inmobi_rewarded_placement || "",
        ad_mediation_mode: s.ad_mediation_mode || "BIDDING",
        ad_network_priority: s.ad_network_priority || "admob,meta,inmobi",
      });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  useEffect(() => {
    if (!producersOnly) return;
    let active = true;
    void apiGet<{ required: boolean }>("/admin/producers/mfa-policy")
      .then(({ required }) => {
        if (active && typeof required === "boolean") setProducerMfaRequired(required);
      })
      .catch(() => {
        if (active) message.error("Could not load Producer MFA policy");
      });
    return () => { active = false; };
  }, [producersOnly]);

  const saveProducerMfa = async (required: boolean) => {
    setSavingProducerMfa(true);
    try {
      const saved = await apiPut<{ required: boolean }>("/admin/producers/mfa-policy", { required });
      setProducerMfaRequired(saved.required);
      message.success(saved.required ? "Producer MFA required" : "Producer MFA optional");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "Could not save Producer MFA policy");
    } finally {
      setSavingProducerMfa(false);
    }
  };

  useEffect(() => {
    if (defaultTab !== "ads") return;
    let current = true;
    void apiGet<{ tagUrl: string }>("/admin/ads/avod-vast").then(({ tagUrl }) => {
      if (current) {
        setAvodVastTag(tagUrl || "");
        setSavedAvodVastTag(tagUrl || "");
        setAvodVastReady(true);
      }
    }).catch(() => { if (current) message.error("Could not load the AVOD VAST setting."); });
    void apiGet<{ tagUrl: string }>("/admin/ads/avod-inmobi-vast").then(({ tagUrl }) => {
      if (current) {
        setInMobiVastTag(tagUrl || "");
        setSavedInMobiVastTag(tagUrl || "");
        setInMobiVastReady(true);
      }
    }).catch(() => { if (current) message.error("Could not load the InMobi video VAST setting."); });
    void apiGet<AVODAdBreakSettings>("/admin/ads/avod-ad-breaks").then(settings => {
      if (current) {
        breakForm.setFieldsValue({
          midRollTimes: settings.midRollSeconds?.join(", ") || "",
          midRoll: settings.midRoll,
          postRoll: settings.postRoll,
        });
        setBreakSettingsReady(true);
      }
    }).catch(() => { if (current) message.error("Could not load AVOD mid-roll and post-roll settings."); });
    return () => { current = false; };
  }, [defaultTab, breakForm]);

  const saveAvodVast = async () => {
    setSavingAvodVast(true);
    try {
      const { tagUrl } = await apiPut<{ tagUrl: string }>("/admin/ads/avod-vast", { tagUrl: avodVastTag.trim() });
      setAvodVastTag(tagUrl);
      setSavedAvodVastTag(tagUrl);
      message.success(tagUrl ? "AVOD VAST tag saved." : "AVOD VAST tag cleared.");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "Could not save the AVOD VAST tag.");
    } finally {
      setSavingAvodVast(false);
    }
  };

  const saveInMobiVast = async () => {
    setSavingInMobiVast(true);
    try {
      const { tagUrl } = await apiPut<{ tagUrl: string }>("/admin/ads/avod-inmobi-vast", { tagUrl: inmobiVastTag.trim() });
      setInMobiVastTag(tagUrl);
      setSavedInMobiVastTag(tagUrl);
      message.success(tagUrl ? "InMobi video VAST tag saved." : "InMobi video VAST tag cleared.");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "Could not save the InMobi video VAST tag.");
    } finally {
      setSavingInMobiVast(false);
    }
  };

  const saveBreakSettings = async (values: AVODAdBreakForm) => {
    setSavingBreakSettings(true);
    try {
      const times = values.midRollTimes?.trim();
      const saved = await apiPut<AVODAdBreakSettings>("/admin/ads/avod-ad-breaks", {
        midRollSeconds: times ? times.split(",").map(value => Number(value.trim())) : [],
        midRoll: values.midRoll || {},
        postRoll: values.postRoll || {},
      });
      breakForm.setFieldsValue({
        midRollTimes: saved.midRollSeconds?.join(", ") || "",
        midRoll: saved.midRoll,
        postRoll: saved.postRoll,
      });
      message.success("AVOD mid-roll and post-roll settings saved.");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "Could not save AVOD ad breaks.");
    } finally {
      setSavingBreakSettings(false);
    }
  };

  const saveAdSettings = async () => {
    try {
      const vals = await form.validateFields();
      const bannerId = (vals.admob_banner_id || "").trim();
      const interstitialId = (vals.admob_interstitial_id || "").trim();
      if (bannerId && bannerId === interstitialId) {
        form.setFields([{ name: "admob_interstitial_id", errors: ["Use a separate Interstitial ad unit ID."] }]);
        return;
      }
      setSaving(true);
      await apiPut("/admin/settings", {
        admob_enabled: vals.admob_enabled ? "true" : "false",
        admob_test_mode: vals.admob_test_mode ? "true" : "false",
        admob_inspector_enabled: vals.admob_inspector_enabled ? "true" : "false",
        admob_banner_enabled: vals.admob_banner_enabled ? "true" : "false",
        admob_interstitial_enabled: vals.admob_interstitial_enabled ? "true" : "false",
        admob_app_id: (vals.admob_app_id || "").trim(),
        admob_banner_id: bannerId,
        admob_interstitial_id: interstitialId,
        admob_rewarded_id: vals.admob_rewarded_id || "",
        admob_native_id: vals.admob_native_id || "",
        meta_enabled: vals.meta_enabled ? "true" : "false",
        meta_app_id: vals.meta_app_id || "",
        meta_placement_banner: vals.meta_placement_banner || "",
        meta_placement_interstitial: vals.meta_placement_interstitial || "",
        meta_placement_rewarded: vals.meta_placement_rewarded || "",
        inmobi_enabled: vals.inmobi_enabled ? "true" : "false",
        inmobi_account_id: vals.inmobi_account_id || "",
        inmobi_banner_placement: vals.inmobi_banner_placement || "",
        inmobi_interstitial_placement: vals.inmobi_interstitial_placement || "",
        inmobi_rewarded_placement: vals.inmobi_rewarded_placement || "",
        ad_mediation_mode: vals.ad_mediation_mode || "BIDDING",
        ad_network_priority: vals.ad_network_priority || "admob,meta,inmobi",
      });
      message.success("Ad network settings saved");
    } catch (e: any) {
      if (e?.errorFields) return;
      message.error(e?.message || "Failed to save ad settings");
    } finally {
      setSaving(false);
    }
  };

  const resetProducerPassword = async (r: any) => {
    try {
      const res = await apiPost<any>(`/admin/producers/${r.id}/reset-password`, {});
      const email = res?.email || r.email || "";
      const newPassword = res?.newPassword || "";
      if (newPassword) {
        copyProducerLoginDetails(email, newPassword);
        Modal.info({
          title: "Producer Password Reset (Copied!)",
          width: 480,
          content: (
            <Space direction="vertical" size={8} style={{ width: "100%", marginTop: 8 }}>
              <div><b>Portal URL:</b> <a href={PRODUCER_PORTAL_URL} target="_blank" rel="noreferrer">{PRODUCER_PORTAL_URL}</a></div>
              <div><b>Email:</b> {email || "—"}</div>
              <div><b>New Password:</b> <code>{newPassword}</code></div>
              <Button
                type="primary"
                size="small"
                icon={<CopyOutlined />}
                onClick={() => copyProducerLoginDetails(email, newPassword)}
              >
                Copy All Login Details
              </Button>
            </Space>
          ),
        });
      } else {
        message.success(`Password reset for ${email || "producer"}`);
      }
    } catch (e: any) {
      message.error(e?.message || "Failed to reset password");
    }
  };

  const producerTable = (
    <Table
      rowKey="id"
      loading={loading}
      dataSource={producers}
      columns={[
        { title: "ID", dataIndex: "id", width: 70 },
        { title: "Producer / Studio", dataIndex: "companyName", render: (v, r) => <div><a onClick={() => navigate(`/admin/producers/${r.id}`)} style={{ fontWeight: 600 }}>{v || r.name || r.fullName || "—"}</a><div style={{ fontSize: 12, opacity: 0.7 }}>{r.email || "—"}</div></div> },
        { title: "Phone", dataIndex: "phoneNumber", render: (v, r) => v || r.phone || "—" },
        { title: "KYC", dataIndex: "kycStatus", render: (v) => <Tag color={v === "VERIFIED" || v === "APPROVED" ? "green" : "orange"}>{v || "PENDING"}</Tag> },
        { title: "Status", dataIndex: "status", render: (v) => <Tag color={v === "APPROVED" || v === "ACTIVE" ? "green" : v === "REJECTED" || v === "SUSPENDED" ? "red" : "orange"}>{v || "PENDING"}</Tag> },
        { title: "Joined", dataIndex: "createdAt", render: (v, r) => { const d = v || r.created_at; return d ? new Date(d).toLocaleDateString() : "—"; } },
        {
          title: "Actions",
          render: (_, r) => (
            <Space>
              <Button size="small" icon={<EyeOutlined />} onClick={() => setViewProducer(r)}>View</Button>
              <Button size="small" icon={<EditOutlined />} onClick={() => navigate(`/admin/producers/${r.id}?edit=1`)}>Edit</Button>
              <Button size="small" icon={<KeyOutlined />} onClick={() => resetProducerPassword(r)}>Reset PW</Button>
              <Button size="small" type="primary" icon={<CheckOutlined />} onClick={async () => { await apiPost(`/admin/producers/${r.id}/approve`, {}); message.success("Producer approved"); load(); }}>Approve</Button>
              <Button size="small" danger icon={<CloseOutlined />} onClick={async () => { await apiPost(`/admin/producers/${r.id}/reject`, { reason: "Incomplete KYC" }); message.info("Producer rejected"); load(); }}>Reject</Button>
            </Space>
          ),
        },
      ]}
    />
  );


  const producerDrawer = (
    <Drawer
      title="Producer Details"
      open={Boolean(viewProducer)}
      onClose={() => setViewProducer(null)}
      width={560}
      extra={
        viewProducer && (
          <Space>
            <Button size="small" icon={<EditOutlined />} onClick={() => { const pid = viewProducer.id; setViewProducer(null); navigate(`/admin/producers/${pid}?edit=1`); }}>
              Edit
            </Button>
            <Button size="small" icon={<CopyOutlined />} onClick={() => copyProducerLoginDetails(viewProducer.email)} title="Existing passwords are encrypted; use Reset PW & Copy to include a password">
              Copy URL & Email
            </Button>
            <Button size="small" type="primary" icon={<KeyOutlined />} onClick={() => resetProducerPassword(viewProducer)}>
              Reset PW & Copy
            </Button>
          </Space>
        )
      }
    >
      {viewProducer && (
        <Descriptions size="small" column={1} bordered>
          <Descriptions.Item label="ID">{viewProducer.id}</Descriptions.Item>
          <Descriptions.Item label="Name / Studio">{viewProducer.companyName || viewProducer.name || viewProducer.fullName || "—"}</Descriptions.Item>
          <Descriptions.Item label="Login Email">{viewProducer.email || "—"}</Descriptions.Item>
          <Descriptions.Item label="Portal Login URL">
            <a href={PRODUCER_PORTAL_URL} target="_blank" rel="noreferrer">{PRODUCER_PORTAL_URL}</a>
          </Descriptions.Item>
          <Descriptions.Item label="Phone">{viewProducer.phoneNumber || viewProducer.phone || "—"}</Descriptions.Item>
          <Descriptions.Item label="Status">{viewProducer.status || "—"}</Descriptions.Item>
          <Descriptions.Item label="KYC Status">{viewProducer.kycStatus || "—"}</Descriptions.Item>
          <Descriptions.Item label="User ID">{viewProducer.userId || "—"}</Descriptions.Item>
          {viewProducer.userId && (
            <Descriptions.Item label="Producer MFA">
              <ProducerMFASetting key={viewProducer.userId} userId={viewProducer.userId} />
            </Descriptions.Item>
          )}
          <Descriptions.Item label="Revenue Share">{viewProducer.revenueSharePercent ?? viewProducer.revenueShare ?? "—"}</Descriptions.Item>
          <Descriptions.Item label="GST Number">{viewProducer.gstNumber || "—"}</Descriptions.Item>
          <Descriptions.Item label="PAN">{viewProducer.hasPan ? "On file" : "—"}</Descriptions.Item>
          <Descriptions.Item label="Bank">{viewProducer.bankName || "—"} {viewProducer.ifscCode || viewProducer.bankIfsc || ""}</Descriptions.Item>
          <Descriptions.Item label="Created At">{(viewProducer.createdAt || viewProducer.created_at) ? new Date(viewProducer.createdAt || viewProducer.created_at).toLocaleString() : "—"}</Descriptions.Item>
        </Descriptions>
      )}
    </Drawer>
  );
  if (producersOnly) {
    return (
      <Card
        title={<Typography.Title level={4} style={{ margin: 0 }}>Producers ({producers.length})</Typography.Title>}
        extra={<Button icon={<ReloadOutlined />} onClick={load}>Refresh</Button>}
      >
        <Card size="small" title="Producer Portal sign-in" style={{ marginBottom: 16 }}>
          <Space direction="vertical">
            <Space>
              <Typography.Text>Require Google Authenticator</Typography.Text>
              <Switch
                aria-label="Require Google Authenticator for Producers"
                checked={producerMfaRequired !== false}
                disabled={producerMfaRequired === null}
                loading={savingProducerMfa}
                onChange={saveProducerMfa}
              />
            </Space>
            <Typography.Text type="secondary">
              Applies to Producer-only accounts that use the default setting. Open a producer’s details to set an individual requirement.
            </Typography.Text>
          </Space>
        </Card>
        {producerTable}
        {producerDrawer}
      </Card>
    );
  }

  return (
    <Card
      title={<Typography.Title level={4} style={{ margin: 0 }}>Advertising, Producers & Marketing</Typography.Title>}
      extra={<Button icon={<ReloadOutlined />} onClick={load}>Refresh</Button>}
    >
      <Tabs
        defaultActiveKey={defaultTab}
        key={defaultTab}
        items={[
          {
            key: "ads",
            label: `Ads & AdMob (${ads.length})`,
            children: (
              <Space direction="vertical" style={{ width: "100%" }} size={16}>
                <Alert type="info" showIcon message="Android ad delivery" description="Use Standard Banner and Interstitial units for MaxxPixels Android. These switches control app requests. For Meta or InMobi bidding, map the same Standard unit IDs to mediation groups in Google AdMob. Google manages the auction." />
                <Row gutter={16}>
                  <Col xs={24} md={6}><Card size="small"><Statistic title="Impressions" value={perf.impressions || 0} /></Card></Col>
                  <Col xs={24} md={6}><Card size="small"><Statistic title="Clicks" value={perf.clicks || 0} /></Card></Col>
                  <Col xs={24} md={6}><Card size="small"><Statistic title="Ad Events" value={perf.totalEvents || 0} /></Card></Col>
                  <Col xs={24} md={6}><Card size="small"><Statistic title="Revenue (₹)" value={((perf.revenuePaise || 0) / 100).toFixed(2)} /></Card></Col>
                </Row>
                <Card title="AVOD video ads" size="small">
                  <Alert type="info" showIcon style={{ marginBottom: 16 }}
                    message="In-stream VAST video advertising"
                    description="Android and web pre-roll try MaxxPixels first, then InMobi if no playable ad is returned. If neither fills, the movie continues. SVOD, TVOD and trailers are excluded." />
                  <Space wrap style={{ marginBottom: 12 }}>
                    <Tag color={!avodVastReady ? "default" : savedAvodVastTag ? "green" : "orange"}>
                      MaxxPixels: {!avodVastReady ? "Not loaded" : savedAvodVastTag ? "Tag saved" : "Not configured"}
                    </Tag>
                    <Tag color={!inmobiVastReady ? "default" : savedInMobiVastTag ? "green" : "orange"}>
                      InMobi: {!inmobiVastReady ? "Not loaded" : savedInMobiVastTag ? "Tag saved" : "Not configured"}
                    </Tag>
                  </Space>
                  {avodVastReady && inmobiVastReady && (
                    <Alert showIcon type={savedAvodVastTag || savedInMobiVastTag ? "success" : "warning"}
                      style={{ marginBottom: 16 }}
                      message={savedAvodVastTag && savedInMobiVastTag ? "Saved pre-roll order: MaxxPixels → InMobi"
                        : savedAvodVastTag ? "Saved pre-roll provider: MaxxPixels"
                        : savedInMobiVastTag ? "Saved pre-roll provider: InMobi"
                        : "No standalone video VAST tag saved"}
                      description="Saved configuration does not confirm live ad availability. Check actual impressions and playback in production." />
                  )}
                  <Divider>Pre-roll</Divider>
                  <Form layout="vertical" onFinish={saveAvodVast}>
                    <Form.Item label="MaxxPixels video VAST tag" extra="Paste the full tag URL from ads.maxxpixels.com.">
                      <Input value={avodVastTag} disabled={!avodVastReady} onChange={e => setAvodVastTag(e.target.value)}
                        placeholder="https://ads.maxxpixels.com/…" />
                    </Form.Item>
                    <Button type="primary" htmlType="submit" loading={savingAvodVast} disabled={!avodVastReady}>Save MaxxPixels tag</Button>
                  </Form>
                  <Form layout="vertical" onFinish={saveInMobiVast}>
                    <Form.Item label="InMobi video VAST tag" extra="Paste the full HTTPS in-stream VAST tag issued by InMobi. An InMobi placement ID or AdMob unit ID is not a VAST tag.">
                      <Input value={inmobiVastTag} disabled={!inmobiVastReady} onChange={e => setInMobiVastTag(e.target.value)} />
                    </Form.Item>
                    <Button type="primary" htmlType="submit" loading={savingInMobiVast} disabled={!inmobiVastReady}>Save InMobi tag</Button>
                  </Form>
                  <Form form={breakForm} layout="vertical" onFinish={saveBreakSettings} disabled={!breakSettingsReady || savingBreakSettings}>
                    <Divider>Mid-roll</Divider>
                    <Alert type="info" showIcon style={{ marginBottom: 16 }}
                      message="Mid-roll and post-roll require MediaTailor"
                      description="These breaks are used for server-side ad insertion in AVOD. The server must be configured for MediaTailor; saving tags alone does not activate stitching." />
                    <Form.Item name="midRollTimes" label="Ad break times in seconds"
                      extra="Use comma-separated offsets from the start of the video. Breaks beyond the title duration are skipped."
                      rules={[{ pattern: /^\s*(\d+(\s*,\s*\d+)*)?\s*$/, message: "Enter whole seconds separated by commas." }]}>
                      <Input placeholder="300, 900" />
                    </Form.Item>
                    <Form.Item name={["midRoll", "maxxPixels"]} label="MaxxPixels mid-roll VAST tag"><Input /></Form.Item>
                    <Form.Item name={["midRoll", "inMobi"]} label="InMobi mid-roll VAST tag"><Input /></Form.Item>
                    <Divider>Post-roll</Divider>
                    <Form.Item name={["postRoll", "maxxPixels"]} label="MaxxPixels post-roll VAST tag"><Input /></Form.Item>
                    <Form.Item name={["postRoll", "inMobi"]} label="InMobi post-roll VAST tag"><Input /></Form.Item>
                    <Button type="primary" htmlType="submit" loading={savingBreakSettings}>Save mid-roll and post-roll</Button>
                  </Form>
                </Card>
                <Card title="Ad Network Configuration" size="small">
                  <Form form={form} layout="vertical">
                    <Divider>Google AdMob</Divider>
                    <Row gutter={12}>
                      <Col xs={24} md={8}><Form.Item name="admob_enabled" label="AdMob Enabled" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="admob_test_mode" label="Test Mode" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="admob_banner_enabled" label="Android banner ads" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="admob_interstitial_enabled" label="Android interstitial ads" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="admob_inspector_enabled" label="Show Ad Inspector in Android Settings" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={24}><Form.Item name="admob_app_id" label="AdMob App ID" extra="The Android SDK App ID is set in the app build." rules={[{ pattern: ADMOB_APP_ID, transform: value => value?.trim(), message: "Enter an AdMob App ID with a ~ separator." }]}><Input placeholder="ca-app-pub-xxxxxxxxxxxxxxxx~yyyyyyyyyy" /></Form.Item></Col>
                      <Col xs={24} md={12}><Form.Item name="admob_banner_id" label="Standard Banner Ad Unit ID" rules={[{ pattern: ADMOB_UNIT_ID, transform: value => value?.trim(), message: "Enter an Ad Unit ID with a / separator." }]}><Input placeholder="ca-app-pub-.../..." /></Form.Item></Col>
                      <Col xs={24} md={12}><Form.Item name="admob_interstitial_id" label="Standard Interstitial Ad Unit ID" rules={[{ pattern: ADMOB_UNIT_ID, transform: value => value?.trim(), message: "Enter an Ad Unit ID with a / separator." }]}><Input placeholder="ca-app-pub-.../..." /></Form.Item></Col>
                      <Col xs={24} md={12}><Form.Item name="admob_rewarded_id" label="Rewarded Ad Unit ID"><Input placeholder="ca-app-pub-.../..." /></Form.Item></Col>
                      <Col xs={24} md={12}><Form.Item name="admob_native_id" label="Native Ad Unit ID (optional)"><Input placeholder="ca-app-pub-.../..." /></Form.Item></Col>
                    </Row>
                    <Divider>Meta Audience Network</Divider>
                    <Row gutter={12}>
                      <Col xs={24} md={8}><Form.Item name="meta_enabled" label="Meta Ads Enabled" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={16}><Form.Item name="meta_app_id" label="Meta App / Property ID"><Input placeholder="Meta App ID" /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="meta_placement_banner" label="Banner Placement ID"><Input /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="meta_placement_interstitial" label="Interstitial Placement ID"><Input /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="meta_placement_rewarded" label="Rewarded Placement ID"><Input /></Form.Item></Col>
                    </Row>
                    <Divider>InMobi</Divider>
                    <Row gutter={12}>
                      <Col xs={24} md={8}><Form.Item name="inmobi_enabled" label="InMobi Enabled" valuePropName="checked"><Switch /></Form.Item></Col>
                      <Col xs={24} md={16}><Form.Item name="inmobi_account_id" label="InMobi Account ID"><Input placeholder="Account ID" /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="inmobi_banner_placement" label="Banner Placement ID"><Input /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="inmobi_interstitial_placement" label="Interstitial Placement ID"><Input /></Form.Item></Col>
                      <Col xs={24} md={8}><Form.Item name="inmobi_rewarded_placement" label="Rewarded Placement ID"><Input /></Form.Item></Col>
                    </Row>
                    <Divider>Mediation / Revenue Optimization</Divider>
                    <Row gutter={12}>
                      <Col xs={24} md={12}><Form.Item name="ad_mediation_mode" label="Mediation Mode"><Input placeholder="BIDDING / WATERFALL / PRIORITY" /></Form.Item></Col>
                      <Col xs={24} md={12}><Form.Item name="ad_network_priority" label="Network Priority (comma-separated)"><Input placeholder="admob,meta,inmobi" /></Form.Item></Col>
                    </Row>
                    <Alert style={{marginBottom:12}} type="warning" showIcon message="Meta and InMobi account and placement mapping is managed in Google AdMob. Use Google Ad Inspector on a registered test device to verify the bidding sources." />
                    <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={saveAdSettings}>Save Ad Settings</Button>
                  </Form>
                </Card>
                <Divider style={{ margin: "8px 0" }} />
                <Card title="Ad Campaigns" size="small">
                  <Table
                    rowKey="id"
                    loading={loading}
                    dataSource={ads}
                    columns={[
                      { title: "Campaign", dataIndex: "campaignName", render: (v, r) => v || r.name },
                      { title: "Provider", dataIndex: "provider", render: (v) => v || "—" },
                      { title: "Impressions", dataIndex: "impressionsCount", render: (v, r) => v ?? r.impressionsDelivered ?? 0 },
                      { title: "Clicks", dataIndex: "clicksCount", render: (v) => v ?? 0 },
                      { title: "Status", dataIndex: "status", render: (v) => <Tag color={v === "ACTIVE" ? "green" : "default"}>{v || "ACTIVE"}</Tag> },
                    ]}
                  />
                </Card>
              </Space>
            ),
          },
          {
            key: "producers",
            label: `Producers (${producers.length})`,
            children: producerTable,
          },
          {
            key: "agents",
            label: `Marketing Agents (${agents.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={agents}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Code", dataIndex: "agentCode", render: (v) => <Tag color="purple">{v}</Tag> },
                  { title: "Status", dataIndex: "status", render: (v) => <Tag color="green">{v || "ACTIVE"}</Tag> },
                ]}
              />
            ),
          },
        ]}
      />
    </Card>
  );
};
