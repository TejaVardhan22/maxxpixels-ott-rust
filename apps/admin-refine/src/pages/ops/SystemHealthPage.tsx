import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import {
  Alert,
  Card,
  Tabs,
  Table,
  Button,
  Tag,
  Space,
  Select,
  Input,
  Drawer,
  Descriptions,
  Popconfirm,
  Typography,
  Row,
  Col,
  Statistic,
  message,
} from "antd";
import {
  ReloadOutlined,
  CloudDownloadOutlined,
  DatabaseOutlined,
  DeleteOutlined,
  RedoOutlined,
  CheckCircleOutlined,
  BugOutlined,
  EyeOutlined,
  SearchOutlined,
  LinkOutlined,
} from "@ant-design/icons";
import { apiRequest, apiPost, apiDelete, extractArray, API_BASE } from "../../providers/api";

const { Title, Text } = Typography;
type HealthTab = "error-logs" | "backups" | "migrations" | "logs" | "outbox";
const loadRows = (path: string, signal: AbortSignal) =>
  apiRequest(path, { signal }).then(extractArray);
const panelTimeoutMs = 15_000;

export const SystemHealthPage: React.FC = () => {
  const navigate = useNavigate();
  const [activeTab, setActiveTab] = useState<HealthTab>("error-logs");
  const [rows, setRows] = useState<Partial<Record<HealthTab, any[]>>>({});
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [refresh, setRefresh] = useState<Partial<Record<HealthTab, number>>>({});
  const [logLevel, setLogLevel] = useState("");
  const [errorApp, setErrorApp] = useState("ALL");
  const [errorLevel, setErrorLevel] = useState("ALL");
  const [errorSearch, setErrorSearch] = useState("");
  const [submittedSearch, setSubmittedSearch] = useState("");
  const [selectedError, setSelectedError] = useState<any>(null);
  const [errorDetail, setErrorDetail] = useState<any>(null);
  const [detailError, setDetailError] = useState("");
  const [outboxStatus, setOutboxStatus] = useState("");
  const [exporting, setExporting] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const backups = rows.backups ?? [];
  const migrations = rows.migrations ?? [];
  const logs = rows.logs ?? [];
  const errorLogs = rows["error-logs"] ?? [];
  const outbox = rows.outbox ?? [];
  const inspectError = selectedError ? (errorDetail ?? selectedError) : null;
  const inspectID = selectedError?.id;
  const activeRefresh = refresh[activeTab];

  const errParams = new URLSearchParams({ limit: "200", view: "summary" });
  if (errorApp !== "ALL") errParams.set("app", errorApp);
  if (errorLevel !== "ALL") errParams.set("level", errorLevel);
  if (submittedSearch) errParams.set("q", submittedSearch);
  const activePath = {
    "error-logs": `/admin/error-logs?${errParams}`,
    backups: "/admin/backup/list",
    migrations: "/admin/backup/migrations",
    logs: `/admin/logs?${new URLSearchParams({ limit: "100", level: logLevel })}`,
    outbox: `/admin/outbox?${new URLSearchParams({ limit: "100", status: outboxStatus })}`,
  }[activeTab];

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setLoadError("");
    const timer = window.setTimeout(() => {
      controller.abort();
      setLoadError("This tab took too long to load. Try refreshing it.");
      setLoading(false);
    }, panelTimeoutMs);
    void loadRows(activePath, controller.signal).then((result) => {
      if (!controller.signal.aborted) setRows(previous => ({ ...previous, [activeTab]: result }));
    }).catch((error) => {
      if (!controller.signal.aborted) setLoadError(error.message || "Unable to load this tab.");
    }).finally(() => {
      window.clearTimeout(timer);
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [activeTab, activePath, activeRefresh]);

  useEffect(() => {
    if (!inspectID) return;
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      controller.abort();
      setDetailError("Error details took too long to load. Close and reopen the entry to retry.");
    }, panelTimeoutMs);
    void loadRows(`/admin/error-logs?id=${encodeURIComponent(inspectID)}`, controller.signal).then(([detail]) => {
      if (controller.signal.aborted) return;
      if (detail) setErrorDetail(detail);
      else setDetailError("This error event is no longer available.");
    }).catch((error) => {
      if (!controller.signal.aborted) setDetailError(error.message || "Unable to load error details.");
    }).finally(() => window.clearTimeout(timer));
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [inspectID]);

  const refreshTab = (tab: HealthTab = activeTab) =>
    setRefresh(previous => ({ ...previous, [tab]: (previous[tab] ?? 0) + 1 }));
  const searchErrors = () => {
    const query = errorSearch.trim();
    if (query === submittedSearch) refreshTab();
    else setSubmittedSearch(query);
  };
  const showError = (row: any) => {
    setErrorDetail(null);
    setDetailError("");
    setSelectedError(row);
  };

  const triggerBackup = async () => {
    setExporting(true);
    try {
      const backup = await apiPost<{ status?: string }>("/admin/backup/export");
      if (backup.status === "local_only") message.warning("Encrypted backup saved locally. Bunny upload failed.");
      else message.success("Encrypted database backup exported");
      refreshTab("backups");
    } catch (e: any) {
      message.error(e.message || "Backup export failed");
    } finally {
      setExporting(false);
    }
  };

  const backupDownloadURL = (filename: string) => `${API_BASE}/admin/backup/download/${encodeURIComponent(filename)}`;

  const deleteBackup = async (filename: string) => {
    try {
      await apiDelete(`/admin/backup/${encodeURIComponent(filename)}`);
      message.success("Backup deleted");
      refreshTab("backups");
    } catch (e: any) {
      message.error(e.message || "Failed to delete backup");
    }
  };

  const retryOutbox = async () => {
    setRetrying(true);
    try {
      await apiPost("/admin/outbox/retry");
      message.success("Failed outbox events queued for retry");
      refreshTab("outbox");
    } catch (e: any) {
      message.error(e.message || "Retry failed");
    } finally {
      setRetrying(false);
    }
  };

  const failedOutboxCount = outbox.filter((e) => e.status === "FAILED").length;
  const errorLogsCount = errorLogs.length;

  const appTagColor = (app?: string) => {
    switch (String(app || "").toUpperCase()) {
      case "API":
        return "red";
      case "WEB":
        return "purple";
      case "MOBILE":
        return "green";
      case "PRODUCER":
        return "orange";
      case "ADMIN":
        return "blue";
      default:
        return "default";
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0 }}>System Health, Backups, Logs & Outbox</Title>
        <Space>
          <Button type="primary" icon={<DatabaseOutlined />} loading={exporting} onClick={triggerBackup}>
            Export DB Backup
          </Button>
          <Button icon={<ReloadOutlined />} onClick={() => refreshTab()}>
            Refresh
          </Button>
        </Space>
      </div>

      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}>
          <Card>
            <Statistic title="Backups Stored" value={rows.backups ? backups.length : "—"} prefix={<DatabaseOutlined />} />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Goose Migrations"
              value={rows.migrations ? migrations.length : "—"}
              prefix={<CheckCircleOutlined style={{ color: "#52c41a" }} />}
            />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Captured Error Events"
              value={rows["error-logs"] ? errorLogsCount : "—"}
              prefix={<BugOutlined />}
              valueStyle={{ color: errorLogsCount > 0 ? "#ff4d4f" : "#52c41a" }}
            />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Failed Outbox Events"
              value={rows.outbox ? failedOutboxCount : "—"}
              valueStyle={{ color: failedOutboxCount > 0 ? "#ff4d4f" : "#52c41a" }}
            />
          </Card>
        </Col>
      </Row>

      {loadError && <Alert type="error" showIcon title={loadError} style={{ marginBottom: 12 }} />}
      <Tabs
        activeKey={activeTab}
        onChange={(key) => setActiveTab(key as HealthTab)}
        items={[
          {
            key: "error-logs",
            label: rows["error-logs"] ? `All Apps Error Logs (${errorLogs.length})` : "All Apps Error Logs",
            children: (
              <Space direction="vertical" size={16} style={{ width: "100%" }}>
                <Card
                  size="small"
                  title="Where to Check Logs (Admin, Producer, Web, Mobile & API)"
                  extra={
                    <Space>
                      <Button
                        size="small"
                        type="primary"
                        icon={<LinkOutlined />}
                        href="https://sentry.maxxpixels.com/"
                        target="_blank"
                      >
                        Open GlitchTip / Sentry
                      </Button>
                      <Button size="small" onClick={() => navigate("/admin-audit-logs")}>
                        Admin Action Audit Logs
                      </Button>
                    </Space>
                  }
                >
                  <Row gutter={[12, 12]}>
                    <Col xs={24} md={12}>
                      <div><strong>1. Sentry / GlitchTip (All 4 Live Projects):</strong> <a href="https://sentry.maxxpixels.com/" target="_blank" rel="noreferrer">https://sentry.maxxpixels.com/</a></div>
                      <div style={{ fontSize: 12, opacity: 0.78 }}>
                        Projects: <Tag>maxx-api</Tag> <Tag>maxx-web</Tag> <Tag>maxx-admin</Tag> (Admin + Producer) <Tag>maxx-mobile</Tag>
                      </div>
                    </Col>
                    <Col xs={24} md={12}>
                      <div><strong>2. Local Metrics &amp; Traces:</strong> Grafana <code>:3002</code> · Prometheus <code>:9090</code> · Jaeger <code>:16686</code></div>
                      <div style={{ fontSize: 12, opacity: 0.78 }}>
                        VPS live container logs: <Typography.Text code copyable>docker logs -f --tail=200 maxxpixels-api</Typography.Text> (or <code>maxxpixels-web</code> / <code>maxxpixels-admin</code> / <code>maxxpixels-nginx</code>)
                      </div>
                    </Col>
                  </Row>
                </Card>

                <Card
                  extra={
                    <Space wrap>
                      <Input
                        prefix={<SearchOutlined />}
                        placeholder="Search Ref ID, path, email, error..."
                        value={errorSearch}
                        onChange={(e) => setErrorSearch(e.target.value)}
                        onPressEnter={searchErrors}
                        style={{ width: 240 }}
                      />
                      <Select
                        style={{ width: 140 }}
                        value={errorApp}
                        onChange={setErrorApp}
                        options={[
                          { value: "ALL", label: "All Apps" },
                          { value: "API", label: "Go API" },
                          { value: "WEB", label: "Web" },
                          { value: "MOBILE", label: "Mobile" },
                          { value: "PRODUCER", label: "Producer" },
                          { value: "ADMIN", label: "Admin" },
                        ]}
                      />
                      <Select
                        style={{ width: 130 }}
                        value={errorLevel}
                        onChange={setErrorLevel}
                        options={[
                          { value: "ALL", label: "All Levels" },
                          { value: "ERROR", label: "ERROR" },
                          { value: "WARN", label: "WARN" },
                        ]}
                      />
                    </Space>
                  }
                >
                  <Table
                    rowKey={(r) => String(r.id)}
                    loading={loading}
                    dataSource={errorLogs}
                    size="small"
                    pagination={{ pageSize: 15 }}
                    columns={[
                      {
                        title: "App",
                        dataIndex: "app",
                        width: 110,
                        render: (v) => <Tag color={appTagColor(v)}>{String(v || "API").toUpperCase()}</Tag>,
                      },
                      {
                        title: "Ref ID",
                        dataIndex: "referenceId",
                        width: 120,
                        render: (v) => (v ? <Tag color="volcano">{v}</Tag> : "—"),
                      },
                      {
                        title: "Summary / Path",
                        dataIndex: "message",
                        render: (v, r) => (
                          <div>
                            <div><strong>{v || r.rawError || "—"}</strong></div>
                            {(r.method || r.path) && (
                              <div style={{ fontSize: 12, opacity: 0.7 }}>
                                {[r.method, r.path].filter(Boolean).join(" ")}
                              </div>
                            )}
                          </div>
                        ),
                      },
                      {
                        title: "Status",
                        dataIndex: "statusCode",
                        width: 85,
                        render: (v) => (v ? <Tag color={Number(v) >= 500 ? "red" : "orange"}>{v}</Tag> : "—"),
                      },
                      {
                        title: "User",
                        dataIndex: "userEmail",
                        width: 180,
                        render: (v, r) => v || (r.userId ? `#${r.userId}` : "Guest"),
                      },
                      {
                        title: "Time",
                        dataIndex: "createdAt",
                        width: 170,
                        render: (v) => <Text type="secondary">{v ? new Date(v).toLocaleString() : "-"}</Text>,
                      },
                      {
                        title: "Inspect",
                        width: 90,
                        render: (_, r) => (
                          <Button size="small" icon={<EyeOutlined />} onClick={() => showError(r)}>
                            View
                          </Button>
                        ),
                      },
                    ]}
                  />
                </Card>
              </Space>
            ),
          },
          {
            key: "backups",
            label: rows["backups"] ? `Backups (${backups.length})` : "Backups",
            children: (
              <Card>
                <Table
                  rowKey={(r) => r.filename || r.name || ""}
                  loading={loading}
                  dataSource={backups}
                  columns={[
                    { title: "Filename", dataIndex: "filename", render: (v, r) => v || r.name },
                    {
                      title: "Size",
                      dataIndex: "size",
                      width: 120,
                      render: (v, row) => {
                        const size = v || row.sizeBytes || row.size_bytes;
                        return size ? `${(size / 1024).toFixed(1)} KB` : "-";
                      },
                    },
                    {
                      title: "Created",
                      dataIndex: "createdAt",
                      width: 200,
                      render: (v, r) => {
                        const d = v || r.modTime || r.modifiedAt;
                        return d ? new Date(d).toLocaleString() : "-";
                      },
                    },
                    {
                      title: "Actions",
                      width: 160,
                      render: (_: any, r: any) => {
                        const fn = r.filename || r.name;
                        const encrypted = fn?.endsWith(".dump.age");
                        if (!fn) return null;
                        return (
                          <Space>
                            <Button
                              size="small"
                              icon={<CloudDownloadOutlined />}
                              href={backupDownloadURL(fn)}
                            >
                              Download
                            </Button>
                            {encrypted ? (
                              <Button size="small" href={backupDownloadURL(`${fn}.json`)}>Manifest</Button>
                            ) : (
                              <Popconfirm title="Delete backup?" onConfirm={() => deleteBackup(fn)}>
                                <Button size="small" danger icon={<DeleteOutlined />} />
                              </Popconfirm>
                            )}
                          </Space>
                        );
                      },
                    },
                  ]}
                />
              </Card>
            ),
          },
          {
            key: "migrations",
            label: rows["migrations"] ? `DB Migrations (${migrations.length})` : "DB Migrations",
            children: (
              <Card>
                <Table
                  rowKey={(r) => String(r.version_id || r.version || r.id)}
                  loading={loading}
                  dataSource={migrations}
                  columns={[
                    { title: "Version", dataIndex: "version_id", render: (v, r) => v ?? r.version ?? r.id },
                    { title: "Description / Script", dataIndex: "description", render: (v, r) => v || r.script || "Goose migration" },
                    {
                      title: "Status",
                      dataIndex: "is_applied",
                      width: 120,
                      render: (v) => <Tag color={v === false ? "orange" : "green"}>{v === false ? "Pending" : "Applied"}</Tag>,
                    },
                    {
                      title: "Applied At",
                      dataIndex: "tstamp",
                      width: 200,
                      render: (v, r) => {
                        const d = v || r.installed_on || r.appliedAt;
                        return d ? new Date(d).toLocaleString() : "-";
                      },
                    },
                  ]}
                />
              </Card>
            ),
          },
          {
            key: "logs",
            label: rows["logs"] ? `Service Logs (${logs.length})` : "Service Logs",
            children: (
              <Card
                extra={
                  <Select
                    style={{ width: 150 }}
                    value={logLevel}
                    onChange={setLogLevel}
                    options={[
                      { value: "", label: "All Levels" },
                      { value: "INFO", label: "INFO" },
                      { value: "WARN", label: "WARN" },
                      { value: "ERROR", label: "ERROR" },
                    ]}
                  />
                }
              >
                <Table
                  rowKey={(r) => String(r.id)}
                  loading={loading}
                  dataSource={logs}
                  size="small"
                  columns={[
                    { title: "Service", dataIndex: "service", width: 150, render: (v) => <Tag color="geekblue">{v}</Tag> },
                    {
                      title: "Level",
                      dataIndex: "level",
                      width: 90,
                      render: (v) => {
                        const lv = (v || "INFO").toUpperCase();
                        return <Tag color={lv === "ERROR" ? "red" : lv === "WARN" ? "orange" : "blue"}>{lv}</Tag>;
                      },
                    },
                    { title: "Message", dataIndex: "message", ellipsis: true },
                    { title: "Trace ID", dataIndex: "traceId", width: 160, ellipsis: true },
                    {
                      title: "Time",
                      dataIndex: "createdAt",
                      width: 180,
                      render: (v) => <Text type="secondary">{v ? new Date(v).toLocaleString() : "-"}</Text>,
                    },
                  ]}
                />
              </Card>
            ),
          },
          {
            key: "outbox",
            label: rows["outbox"] ? `Transactional Outbox (${outbox.length})` : "Transactional Outbox",
            children: (
              <Card
                extra={
                  <Space>
                    <Select
                      style={{ width: 150 }}
                      value={outboxStatus}
                      onChange={setOutboxStatus}
                      options={[
                        { value: "", label: "All Statuses" },
                        { value: "PENDING", label: "PENDING" },
                        { value: "PUBLISHED", label: "PUBLISHED" },
                        { value: "FAILED", label: "FAILED" },
                      ]}
                    />
                    <Button icon={<RedoOutlined />} loading={retrying} onClick={retryOutbox}>
                      Retry Failed
                    </Button>
                  </Space>
                }
              >
                <Table
                  rowKey={(r) => String(r.id)}
                  loading={loading}
                  dataSource={outbox}
                  size="small"
                  columns={[
                    { title: "Topic", dataIndex: "topic", width: 180, render: (v) => <Tag color="purple">{v}</Tag> },
                    { title: "Event Type", dataIndex: "eventType", width: 180 },
                    {
                      title: "Status",
                      dataIndex: "status",
                      width: 110,
                      render: (v) => (
                        <Tag color={v === "PUBLISHED" ? "green" : v === "FAILED" ? "red" : "orange"}>{v}</Tag>
                      ),
                    },
                    { title: "Attempts", dataIndex: "attempts", width: 90 },
                    { title: "Last Error", dataIndex: "lastError", ellipsis: true },
                    {
                      title: "Created",
                      dataIndex: "createdAt",
                      width: 180,
                      render: (v) => <Text type="secondary">{v ? new Date(v).toLocaleString() : "-"}</Text>,
                    },
                  ]}
                />
              </Card>
            ),
          },
        ]}
      />
      <Drawer
        title={inspectError ? `Error Telemetry ${inspectError.referenceId || ""}` : "Error Telemetry"}
        open={Boolean(inspectError)}
        onClose={() => setSelectedError(null)}
        width={620}
      >
        {detailError && <Alert type="error" title={detailError} style={{ marginBottom: 12 }} />}
        {selectedError && !errorDetail && !detailError && <Text type="secondary">Loading error details…</Text>}
        {inspectError && (
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label="App">
              <Tag color={appTagColor(inspectError.app)}>{String(inspectError.app || "API").toUpperCase()}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Level">{inspectError.level || "ERROR"}</Descriptions.Item>
            <Descriptions.Item label="Reference ID">{inspectError.referenceId || "—"}</Descriptions.Item>
            <Descriptions.Item label="Endpoint / Screen">
              {[inspectError.method, inspectError.path].filter(Boolean).join(" ") || "—"}
            </Descriptions.Item>
            <Descriptions.Item label="HTTP Status">{inspectError.statusCode || "—"}</Descriptions.Item>
            <Descriptions.Item label="User">
              {[inspectError.userEmail, inspectError.userId ? `#${inspectError.userId}` : ""].filter(Boolean).join(" · ") || "Guest"}
            </Descriptions.Item>
            <Descriptions.Item label="IP Address">{inspectError.ipAddress || "—"}</Descriptions.Item>
            <Descriptions.Item label="Friendly / Logged Summary">{inspectError.message || "—"}</Descriptions.Item>
            <Descriptions.Item label="Raw Technical Error">
              <pre style={{ margin: 0, whiteSpace: "pre-wrap", wordBreak: "break-word", fontSize: 12 }}>
                {inspectError.rawError || "—"}
              </pre>
            </Descriptions.Item>
            <Descriptions.Item label="Stack Trace">
              <pre style={{ margin: 0, whiteSpace: "pre-wrap", wordBreak: "break-word", fontSize: 11, maxHeight: 260, overflow: "auto" }}>
                {inspectError.stackTrace || "—"}
              </pre>
            </Descriptions.Item>
            <Descriptions.Item label="Extra Context">
              <pre style={{ margin: 0, whiteSpace: "pre-wrap", wordBreak: "break-word", fontSize: 11 }}>
                {inspectError.extraJson || "—"}
              </pre>
            </Descriptions.Item>
            <Descriptions.Item label="Captured At">
              {inspectError.createdAt ? new Date(inspectError.createdAt).toLocaleString() : "—"}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
    </div>
  );
};

export default SystemHealthPage;
