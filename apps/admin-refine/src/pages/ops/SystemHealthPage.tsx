import React, { useEffect, useState } from "react";
import {
  Alert,
  Card,
  Tabs,
  Table,
  Button,
  Tag,
  Space,
  Select,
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
  LinkOutlined,
} from "@ant-design/icons";
import { apiRequest, apiPost, apiDelete, extractArray, API_BASE } from "../../providers/api";

const { Title, Text } = Typography;
type HealthTab = "backups" | "migrations" | "outbox";
const loadRows = (path: string, signal: AbortSignal) =>
  apiRequest(path, { signal }).then(extractArray);
const panelTimeoutMs = 15_000;

export const SystemHealthPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState<HealthTab>("backups");
  const [rows, setRows] = useState<Partial<Record<HealthTab, any[]>>>({});
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [refresh, setRefresh] = useState<Partial<Record<HealthTab, number>>>({});
  const [outboxStatus, setOutboxStatus] = useState("");
  const [exporting, setExporting] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const backups = rows.backups ?? [];
  const migrations = rows.migrations ?? [];
  const outbox = rows.outbox ?? [];
  const activeRefresh = refresh[activeTab];

  const activePath = {
    backups: "/admin/backup/list",
    migrations: "/admin/backup/migrations",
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

  const refreshTab = (tab: HealthTab = activeTab) =>
    setRefresh(previous => ({ ...previous, [tab]: (previous[tab] ?? 0) + 1 }));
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
  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0 }}>System Health, Backups & Outbox</Title>
        <Space>
          <Button icon={<LinkOutlined />} href="https://one.newrelic.com/" target="_blank" rel="noopener noreferrer">Open New Relic</Button>
          <Button type="primary" icon={<DatabaseOutlined />} loading={exporting} onClick={triggerBackup}>
            Export DB Backup
          </Button>
          <Button icon={<ReloadOutlined />} onClick={() => refreshTab()}>
            Refresh
          </Button>
        </Space>
      </div>

      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={8}>
          <Card>
            <Statistic title="Backups Stored" value={rows.backups ? backups.length : "—"} prefix={<DatabaseOutlined />} />
          </Card>
        </Col>
        <Col xs={12} md={8}>
          <Card>
            <Statistic
              title="Goose Migrations"
              value={rows.migrations ? migrations.length : "—"}
              prefix={<CheckCircleOutlined style={{ color: "#52c41a" }} />}
            />
          </Card>
        </Col>
        <Col xs={12} md={8}>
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
    </div>
  );
};

export default SystemHealthPage;
