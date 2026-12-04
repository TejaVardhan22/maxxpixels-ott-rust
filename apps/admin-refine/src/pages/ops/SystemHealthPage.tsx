import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import {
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
import { apiGet, apiPost, apiDelete, extractArray, API_BASE } from "../../providers/api";

const { Title, Text } = Typography;

export const SystemHealthPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [backups, setBackups] = useState<any[]>([]);
  const [migrations, setMigrations] = useState<any[]>([]);
  const [logs, setLogs] = useState<any[]>([]);
  const [errorLogs, setErrorLogs] = useState<any[]>([]);
  const [outbox, setOutbox] = useState<any[]>([]);
  const [logLevel, setLogLevel] = useState<string>("");
  const [errorApp, setErrorApp] = useState<string>("ALL");
  const [errorLevel, setErrorLevel] = useState<string>("ALL");
  const [errorSearch, setErrorSearch] = useState<string>("");
  const [inspectError, setInspectError] = useState<any>(null);
  const [outboxStatus, setOutboxStatus] = useState<string>("");
  const [exporting, setExporting] = useState(false);
  const [retrying, setRetrying] = useState(false);

  const loadAll = async () => {
    setLoading(true);
    try {
      const logQuery = logLevel ? `?level=${logLevel}&limit=100` : "?limit=100";
      const outboxQuery = outboxStatus ? `?status=${outboxStatus}&limit=100` : "?limit=100";
      const errParams = new URLSearchParams({ limit: "200" });
      if (errorApp && errorApp !== "ALL") errParams.set("app", errorApp);
      if (errorLevel && errorLevel !== "ALL") errParams.set("level", errorLevel);
      if (errorSearch.trim()) errParams.set("q", errorSearch.trim());
      const [bRes, mRes, lRes, eRes, oRes] = await Promise.all([
        apiGet("/admin/backup/list").catch(() => []),
        apiGet("/admin/backup/migrations").catch(() => []),
        apiGet(`/admin/logs${logQuery}`).catch(() => []),
        apiGet(`/admin/error-logs?${errParams.toString()}`).catch(() => []),
        apiGet(`/admin/outbox${outboxQuery}`).catch(() => []),
      ]);
      setBackups(extractArray(bRes));
      setMigrations(extractArray(mRes));
      setLogs(extractArray(lRes));
      setErrorLogs(extractArray(eRes));
      setOutbox(extractArray(oRes));
    } catch (e: any) {
      message.error(e.message || "Failed to load system health");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAll();
  }, [logLevel, outboxStatus, errorApp, errorLevel]);

  const triggerBackup = async () => {
    setExporting(true);
    try {
      const backup = await apiPost<{ status?: string }>("/admin/backup/export");
      if (backup.status === "local_only") message.warning("Encrypted backup saved locally. Bunny upload failed.");
      else message.success("Encrypted database backup exported");
      loadAll();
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
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to delete backup");
    }
  };

  const retryOutbox = async () => {
    setRetrying(true);
    try {
      await apiPost("/admin/outbox/retry");
      message.success("Failed outbox events queued for retry");
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Retry failed");
    } finally {
      setRetrying(false);
    }
  };

  const failedOutboxCount = outbox.filter((e) => e.status === "FAILED").length;
  const errorLogsCount = errorLogs.length || logs.filter((l) => (l.level || "").toUpperCase() === "ERROR").length;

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
          <Button icon={<ReloadOutlined />} onClick={loadAll}>
            Refresh
          </Button>
        </Space>
      </div>

      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}>
          <Card>
            <Statistic title="Backups Stored" value={backups.length} prefix={<DatabaseOutlined />} />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Goose Migrations"
              value={migrations.length}
              prefix={<CheckCircleOutlined style={{ color: "#52c41a" }} />}
            />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Captured Error Events"
              value={errorLogsCount}
              prefix={<BugOutlined />}
              valueStyle={{ color: errorLogsCount > 0 ? "#ff4d4f" : "#52c41a" }}
            />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="Failed Outbox Events"
              value={failedOutboxCount}
              valueStyle={{ color: failedOutboxCount > 0 ? "#ff4d4f" : "#52c41a" }}
            />
          </Card>
        </Col>
      </Row>

      <Tabs
        items={[
          {
            key: "error-logs",
            label: `All Apps Error Logs (${errorLogs.length})`,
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
                        onPressEnter={loadAll}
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
                    rowKey={(r) => String(r.id || Math.random())}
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
                          <Button size="small" icon={<EyeOutlined />} onClick={() => setInspectError(r)}>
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
            label: `Backups (${backups.length})`,
            children: (
              <Card>
                <Table
                  rowKey={(r) => r.filename || r.name || String(Math.random())}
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
            label: `DB Migrations (${migrations.length})`,
            children: (
              <Card>
                <Table
                  rowKey={(r) => String(r.version_id || r.version || r.id || Math.random())}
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
            label: `Service Logs (${logs.length})`,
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
                  rowKey={(r) => String(r.id || Math.random())}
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
            label: `Transactional Outbox (${outbox.length})`,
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
                  rowKey={(r) => String(r.id || Math.random())}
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
        onClose={() => setInspectError(null)}
        width={620}
      >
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
