import React, { useEffect, useState } from "react";
import {
  Card,
  Tabs,
  Form,
  Input,
  Button,
  Table,
  Tag,
  Space,
  Modal,
  Select,
  Switch,
  InputNumber,
  Popconfirm,
  Typography,
  message,
} from "antd";
import {
  SendOutlined,
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiDelete, extractArray } from "../../providers/api";

const { Title, Text } = Typography;

export const NotificationsPage: React.FC = () => {
  const [templates, setTemplates] = useState<any[]>([]);
  const [campaigns, setCampaigns] = useState<any[]>([]);
  const [history, setHistory] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [titleSearch, setTitleSearch] = useState("");
  const [titleOptions, setTitleOptions] = useState<{ value: number; label: string }[]>([]);
  const [titleLoading, setTitleLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const [runningExpiry, setRunningExpiry] = useState(false);

  const [tplOpen, setTplOpen] = useState(false);
  const [editingTpl, setEditingTpl] = useState<any>(null);
  const [tplForm] = Form.useForm();
  const [pushForm] = Form.useForm();
  const [smsForm] = Form.useForm();
  const [emailForm] = Form.useForm();

  const loadAll = async () => {
    setLoading(true);
    try {
      const [tRes, hRes, cRes] = await Promise.all([
        apiGet("/admin/notifications/templates").catch(() => []),
        apiGet("/admin/notifications/history").catch(() => []),
        apiGet("/admin/notifications/campaigns"),
      ]);
      setTemplates(extractArray(tRes));
      setHistory(extractArray(hRes));
      setCampaigns(extractArray(cRes));
    } catch (e: any) {
      message.error(e.message || "Failed to load notifications data");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAll();
  }, []);

  useEffect(() => {
    let current = true;
    if (!titleSearch.trim()) {
      setTitleLoading(false);
      return;
    }
    setTitleLoading(true);
    const timer = window.setTimeout(() => {
      void apiGet(`/admin/movies?size=15&q=${encodeURIComponent(titleSearch.trim())}`).then(result => {
        if (current) setTitleOptions(extractArray(result).flatMap(row => {
          const id = Number(row.id);
          return Number.isSafeInteger(id) && id > 0
            ? [{ value: id, label: `${row.title || row.name} · #${id}` }]
            : [];
        }));
      }).catch(() => {
        if (current) setTitleOptions([]);
      }).finally(() => { if (current) setTitleLoading(false); });
    }, 250);
    return () => { current = false; window.clearTimeout(timer); };
  }, [titleSearch]);

  const sendPush = async (values: any) => {
    setSending(true);
    try {
      await apiPost("/admin/notifications/campaigns", {
        ...values,
        userId: Number(values.userId || 0),
        contentId: Number(values.contentId || 0),
        scheduledAt: values.scheduledAt ? new Date(values.scheduledAt).toISOString() : undefined,
      });
      message.success("Campaign queued. Check Push Campaigns for results.");
      pushForm.resetFields();
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to send push");
    } finally {
      setSending(false);
    }
  };

  const sendEmail = async (values: any) => {
    setSending(true);
    try {
      await apiPost("/admin/notifications/email/send", {
        to: values.to,
        subject: values.subject,
        body: values.body,
      });
      message.success("Email sent");
      emailForm.resetFields();
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to send email");
    } finally {
      setSending(false);
    }
  };

  const sendSMS = async (values: any) => {
    setSending(true);
    try {
      await apiPost("/admin/notifications/sms/send", values);
      message.success("SMS sent via MSG91");
      smsForm.resetFields();
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to send SMS");
    } finally {
      setSending(false);
    }
  };

  const runExpiryCheck = async () => {
    setRunningExpiry(true);
    try {
      const res = await apiPost("/admin/notifications/run-expiry-check");
      message.success(
        `Expiry check complete${res?.sent !== undefined ? ` (${res.sent} sent)` : ""}`
      );
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to run expiry check");
    } finally {
      setRunningExpiry(false);
    }
  };

  const openTplModal = (rec?: any) => {
    setEditingTpl(rec || null);
    tplForm.resetFields();
    if (rec) {
      tplForm.setFieldsValue(rec);
    } else {
      tplForm.setFieldsValue({
        channel: "PUSH",
        daysBeforeExpiry: 3,
        isActive: true,
      });
    }
    setTplOpen(true);
  };

  const saveTpl = async () => {
    try {
      const values = await tplForm.validateFields();
      if (editingTpl?.id) {
        await apiPut(`/admin/notifications/templates/${editingTpl.id}`, values);
        message.success("Template updated");
      } else {
        await apiPost("/admin/notifications/templates", values);
        message.success("Template created");
      }
      setTplOpen(false);
      loadAll();
    } catch (e: any) {
      if (e?.errorFields) return;
      message.error(e.message || "Failed to save template");
    }
  };

  const deleteTpl = async (id: string) => {
    try {
      await apiDelete(`/admin/notifications/templates/${id}`);
      message.success("Template deleted");
      loadAll();
    } catch (e: any) {
      message.error(e.message || "Failed to delete template");
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0 }}>Notifications & Expiry Templates</Title>
        <Space>
          <Button
            type="primary"
            icon={<ThunderboltOutlined />}
            loading={runningExpiry}
            onClick={runExpiryCheck}
          >
            Run Plan Expiry Check
          </Button>
          <Button icon={<ReloadOutlined />} onClick={loadAll}>
            Refresh
          </Button>
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: "push-campaigns",
            label: "Push Campaigns",
            children: <Table rowKey="id" dataSource={campaigns} loading={loading} columns={[
              { title: "Title", dataIndex: "title" },
              { title: "Audience", dataIndex: "audience" },
              { title: "Scheduled", dataIndex: "scheduled_at", render: (value) => new Date(value).toLocaleString() },
              { title: "Status", dataIndex: "state" },
              { title: "Inbox recipients", dataIndex: "recipients" },
              { title: "Device sends accepted", dataIndex: "accepted" },
              { title: "Device sends failed", dataIndex: "failed" },
              { title: "Viewer receipts reported", dataIndex: "received" },
              { title: "Viewers opened", dataIndex: "opened" },
            ]} />,
          },

          {
            key: "templates",
            label: `Expiry & System Templates (${templates.length})`,
            children: (
              <Card
                extra={
                  <Button type="primary" icon={<PlusOutlined />} onClick={() => openTplModal()}>
                    New Template
                  </Button>
                }
              >
                <Table
                  rowKey={(r) => r.id || r.code}
                  loading={loading}
                  dataSource={templates}
                  columns={[
                    { title: "Code", dataIndex: "code", render: (v) => <Tag color="blue">{v}</Tag> },
                    { title: "Title", dataIndex: "title" },
                    { title: "Body", dataIndex: "body", ellipsis: true },
                    {
                      title: "Trigger (Days)",
                      dataIndex: "daysBeforeExpiry",
                      width: 120,
                      render: (v) => (v !== undefined && v !== null ? `${v}d` : "-"),
                    },
                    { title: "Channel", dataIndex: "channel", width: 100, render: (v) => <Tag>{v || "PUSH"}</Tag> },
                    {
                      title: "Active",
                      dataIndex: "isActive",
                      width: 90,
                      render: (v) => <Tag color={v !== false ? "green" : "default"}>{v !== false ? "Active" : "Off"}</Tag>,
                    },
                    {
                      title: "Actions",
                      width: 110,
                      render: (_: any, r: any) => (
                        <Space>
                          <Button size="small" icon={<EditOutlined />} onClick={() => openTplModal(r)} />
                          <Popconfirm title="Delete template?" onConfirm={() => deleteTpl(r.id)}>
                            <Button size="small" danger icon={<DeleteOutlined />} />
                          </Popconfirm>
                        </Space>
                      ),
                    },
                  ]}
                />
              </Card>
            ),
          },
          {
            key: "push",
            label: "Send FCM Push",
            children: (
              <Card style={{ maxWidth: 640 }}>
                <Form form={pushForm} layout="vertical" onFinish={sendPush} initialValues={{ audience: "all", category: "release" }}>
                  <Form.Item name="audience" label="Audience" rules={[{ required: true }]}>
                    <Select options={[
                      { value: "all", label: "All active accounts" },
                      { value: "user", label: "Specific user" },
                      { value: "watchlist", label: "Viewers who saved this title" },
                      { value: "language", label: "Viewers with saved titles in this language" },
                    ]} />
                  </Form.Item>
                  <Form.Item name="category" label="Category" rules={[{ required: true }]}>
                    <Select options={[
                      { value: "release", label: "Release update" },
                      { value: "promotion", label: "Promotion" },
                      { value: "account", label: "Account alert" },
                    ]} />
                  </Form.Item>
                  <Form.Item noStyle shouldUpdate={(a, b) => a.audience !== b.audience}>
                    {({ getFieldValue }) => {
                      const audience = getFieldValue("audience");
                      return <>
                        {audience === "user" && <Form.Item name="userId" label="User ID" preserve={false} rules={[{ required: true, pattern: /^[1-9]\d*$/ }]}>
                          <Input inputMode="numeric" />
                        </Form.Item>}
                        {audience === "language" && <Form.Item name="language" label="Language code" preserve={false} rules={[{ required: true }]}>
                          <Input placeholder="kn, hi, ta or te" />
                        </Form.Item>}
                        <Form.Item name="contentId" label="Linked title" rules={[{ required: audience === "language" || audience === "watchlist" }]}>
                          <Select allowClear showSearch filterOption={false} onSearch={setTitleSearch} options={titleOptions} loading={titleLoading} placeholder="Search titles" />
                        </Form.Item>
                      </>;
                    }}
                  </Form.Item>
                  <Form.Item name="scheduledAt" label="Schedule (local time)">
                    <Input type="datetime-local" />
                  </Form.Item>
                  <Form.Item name="title" label="Title" rules={[{ required: true }]}>
                    <Input placeholder="New Release!" />
                  </Form.Item>
                  <Form.Item name="body" label="Message Body" rules={[{ required: true }]}>
                    <Input.TextArea rows={3} placeholder="Stream our latest blockbuster now." />
                  </Form.Item>
                  <Form.Item name="imageUrl" label="Image URL (optional)">
                    <Input placeholder="https://..." />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" icon={<SendOutlined />} loading={sending}>
                    Send Push Notification
                  </Button>
                </Form>
              </Card>
            ),
          },
          {
            key: "email",
            label: "Send Email",
            children: (
              <Card style={{ maxWidth: 720 }}>
                <Form form={emailForm} layout="vertical" onFinish={sendEmail}>
                  <Form.Item name="to" label="To Email" rules={[{ required: true, type: "email" }]}>
                    <Input placeholder="user@example.com" />
                  </Form.Item>
                  <Form.Item name="subject" label="Subject" rules={[{ required: true }]}>
                    <Input placeholder="Subject" />
                  </Form.Item>
                  <Form.Item name="body" label="Message (HTML supported)" rules={[{ required: true }]}>
                    <Input.TextArea rows={8} placeholder="<p>Hello...</p>" />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" icon={<SendOutlined />} loading={sending}>
                    Send Email
                  </Button>
                </Form>
              </Card>
            ),
          },
          {
            key: "sms",
            label: "Send SMS (MSG91)",
            children: (
              <Card style={{ maxWidth: 640 }}>
                <Form form={smsForm} layout="vertical" onFinish={sendSMS}>
                  <Form.Item name="phone" label="Phone Number (with country code)" rules={[{ required: true }]}>
                    <Input placeholder="+919876543210" />
                  </Form.Item>
                  <Form.Item name="message" label="SMS Message" rules={[{ required: true }]}>
                    <Input.TextArea rows={3} placeholder="Your MaxxPixels notification..." />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" icon={<SendOutlined />} loading={sending}>
                    Send SMS
                  </Button>
                </Form>
              </Card>
            ),
          },
          {
            key: "history",
            label: `Dispatch History (${history.length})`,
            children: (
              <Card>
                <Table
                  rowKey={(r) => r.id || `${r.createdAt}-${Math.random()}`}
                  loading={loading}
                  dataSource={history}
                  columns={[
                    { title: "Title", dataIndex: "title" },
                    { title: "Body", dataIndex: "body", ellipsis: true },
                    { title: "Channel", dataIndex: "channel", width: 100, render: (v) => <Tag>{v || "PUSH"}</Tag> },
                    { title: "Target", dataIndex: "target", ellipsis: true },
                    { title: "Status", dataIndex: "status", width: 100, render: (v) => {
                      const status = String(v || "Unknown").toUpperCase();
                      const colors: Record<string, string> = { FAILED: "red", PARTIAL: "orange", SENT: "green" };
                      const color = colors[status];
                      return <Tag color={color}>{status}</Tag>;
                    } },
                    {
                      title: "Sent At",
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

      <Modal
        title={editingTpl ? "Edit Notification Template" : "Create Notification Template"}
        open={tplOpen}
        onOk={saveTpl}
        onCancel={() => setTplOpen(false)}
        width={600}
      >
        <Form form={tplForm} layout="vertical">
          <Form.Item name="code" label="Template Code" rules={[{ required: true }]}>
            <Input placeholder="plan_expiry_3d" disabled={Boolean(editingTpl)} />
          </Form.Item>
          <Form.Item name="title" label="Title (supports {{plan_name}}, {{days_left}})" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="body" label="Body" rules={[{ required: true }]}>
            <Input.TextArea rows={3} />
          </Form.Item>
          <Space size="large">
            <Form.Item name="channel" label="Channel">
              <Select
                style={{ width: 140 }}
                options={[
                  { value: "PUSH", label: "PUSH (FCM)" },
                  { value: "SMS", label: "SMS" },
                  { value: "EMAIL", label: "EMAIL" },
                ]}
              />
            </Form.Item>
            <Form.Item name="daysBeforeExpiry" label="Days Before Expiry">
              <InputNumber min={-30} max={365} />
            </Form.Item>
            <Form.Item name="isActive" label="Active" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
};

export default NotificationsPage;
