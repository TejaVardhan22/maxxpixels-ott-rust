import React, { useEffect, useState } from "react";
import { Card, Tabs, Table, Button, Space, Tag, Input, Modal, Form, Popconfirm, message, Typography, Drawer, Descriptions } from "antd";
import { SearchOutlined, ReloadOutlined, KeyOutlined, StopOutlined, LaptopOutlined, EyeOutlined } from "@ant-design/icons";
import { apiGet, apiPost, apiPut, extractArray } from "../../providers/api";

export const UsersPage: React.FC = () => {
  const [users, setUsers] = useState<any[]>([]);
  const [devices, setDevices] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [pwModal, setPwModal] = useState<any>(null);
  const [viewUser, setViewUser] = useState<any>(null);
  const [form] = Form.useForm();

  const load = async () => {
    setLoading(true);
    try {
      const [u, d] = await Promise.all([
        apiGet(`/admin/users?size=100${search ? `&search=${encodeURIComponent(search)}` : ""}`),
        apiGet("/admin/devices?size=100").catch(() => []),
      ]);
      setUsers(extractArray(u));
      setDevices(extractArray(d));
    } catch (e: any) {
      message.error(e?.message || "Failed loading users");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const handleToggleStatus = async (u: any) => {
    const next = u.status === "ACTIVE" ? "SUSPENDED" : "ACTIVE";
    try {
      await apiPut(`/admin/users/${u.id}/status`, { status: next });
      message.success(`User marked ${next}`);
      load();
    } catch (e: any) {
      message.error(e?.message || "Status update failed");
    }
  };

  const handleRevokeDevices = async (u: any) => {
    try {
      await apiPost(`/admin/users/${u.id}/revoke-devices`, {});
      message.success("All user devices & sessions revoked");
      load();
    } catch (e: any) {
      message.error(e?.message || "Failed revoking devices");
    }
  };

  const handleResetPw = async (vals: any) => {
    try {
      await apiPost(`/admin/users/${pwModal.id}/reset-password`, { password: vals.password });
      message.success("Password updated");
      setPwModal(null);
      form.resetFields();
    } catch (e: any) {
      message.error(e?.message || "Password reset failed");
    }
  };

  return (
    <Card
      title={<Typography.Title level={4} style={{ margin: 0 }}>Users & Devices</Typography.Title>}
      extra={
        <Space>
          <Input prefix={<SearchOutlined />} placeholder="Search email / phone / name..." value={search} onChange={(e) => setSearch(e.target.value)} onPressEnter={load} style={{ width: 240 }} />
          <Button icon={<ReloadOutlined />} onClick={load} />
        </Space>
      }
    >
      <Tabs
        items={[
          {
            key: "users",
            label: `Users (${users.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={users}
                pagination={{ pageSize: 15 }}
                columns={[
                  { title: "ID", dataIndex: "id", width: 70 },
                  { title: "User", dataIndex: "fullName", render: (v, r) => <div><strong>{v || r.name || "—"}</strong><div style={{ fontSize: 12, opacity: 0.7 }}>{r.email || "—"}</div></div> },
                  { title: "Mobile Number", dataIndex: "phoneNumber", render: (v, r) => v || r.phone || "—" },
                  { title: "Plan", dataIndex: "packageName", render: (v) => <Tag color="purple">{v || "Free"}</Tag> },
                  { title: "Subscription", dataIndex: "subscriptionStatus", render: (v) => { const s=String(v||"").toUpperCase(); const color=s==="ACTIVE"?"green":s==="CANCELLED"||s==="EXPIRED"?"red":s?"orange":"default"; return <Tag color={color}>{s || "NONE"}</Tag>; } },
                  { title: "AutoPay", dataIndex: "autoRenew", render: (v) => <Tag color={v ? "blue" : "default"}>{v ? "ON" : "OFF"}</Tag> },
                  { title: "Payment Method", dataIndex: "lastPaymentMethod", render: (v) => v ? String(v).toUpperCase() : "—" },
                  { title: "Status", dataIndex: "status", render: (v) => <Tag color={v === "ACTIVE" ? "green" : "red"}>{v || "ACTIVE"}</Tag> },
                  {
                    title: "Actions",
                    width: 320,
                    render: (_, r) => (
                      <Space wrap>
                        <Button size="small" icon={<EyeOutlined />} onClick={() => setViewUser(r)}>View</Button>
                        <Button size="small" icon={<KeyOutlined />} onClick={() => setPwModal(r)}>Reset PW</Button>
                        <Popconfirm title="Revoke all devices & active streams?" onConfirm={() => handleRevokeDevices(r)}>
                          <Button size="small" icon={<LaptopOutlined />}>Logout All</Button>
                        </Popconfirm>
                        <Popconfirm title={`Set user ${r.status === "ACTIVE" ? "SUSPENDED" : "ACTIVE"}?`} onConfirm={() => handleToggleStatus(r)}>
                          <Button size="small" danger={r.status === "ACTIVE"} icon={<StopOutlined />}>{r.status === "ACTIVE" ? "Suspend" : "Activate"}</Button>
                        </Popconfirm>
                      </Space>
                    ),
                  },
                ]}
              />
            ),
          },
          {
            key: "devices",
            label: `Registered Devices (${devices.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={devices}
                pagination={{ pageSize: 15 }}
                columns={[
                  { title: "User ID", dataIndex: "userId", width: 90 },
                  { title: "Device", dataIndex: "deviceName", render: (v, r) => <div><strong>{v || r.deviceModel || r.deviceId || "—"}</strong><div style={{fontSize:12,opacity:0.7}}>{r.deviceModel || r.deviceId || ""}</div></div> },
                  { title: "Type", dataIndex: "deviceType", render: (v, r) => v || r.platform || "—" },
                  { title: "App Version", dataIndex: "appVersion", render: (v, r) => v || r.osVersion || "—" },
                  { title: "Active", dataIndex: "isActive", render: (v) => <Tag color={v === true || v === "true" || v === 1 ? "green" : "default"}>{v === true || v === "true" || v === 1 ? "ACTIVE" : "REVOKED"}</Tag> },
                  { title: "Last Seen", dataIndex: "lastSeen", render: (v, r) => { const raw = v || r.lastActiveAt || r.createdAt; if(!raw) return "—"; const d = new Date(raw); return isNaN(d.getTime()) ? String(raw) : d.toLocaleString(); } },
                ]}
              />
            ),
          },
        ]}
      />
      <Drawer title="User Details" open={Boolean(viewUser)} onClose={() => setViewUser(null)} width={520}>
        {viewUser && (
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label="ID">{viewUser.id}</Descriptions.Item>
            <Descriptions.Item label="Name">{viewUser.fullName || viewUser.name || "—"}</Descriptions.Item>
            <Descriptions.Item label="Email">{viewUser.email || "—"}</Descriptions.Item>
            <Descriptions.Item label="Mobile">{viewUser.phoneNumber || viewUser.phone || "—"}</Descriptions.Item>
            <Descriptions.Item label="Account Status">{viewUser.status || "—"}</Descriptions.Item>
            <Descriptions.Item label="Plan">{viewUser.packageName || "Free"}</Descriptions.Item>
            <Descriptions.Item label="Subscription Status">{String(viewUser.subscriptionStatus || "NONE").toUpperCase()}</Descriptions.Item>
            <Descriptions.Item label="AutoPay / Auto-Renew">{viewUser.autoRenew ? "ON" : "OFF"}</Descriptions.Item>
            <Descriptions.Item label="Last Payment Method">{viewUser.lastPaymentMethod ? String(viewUser.lastPaymentMethod).toUpperCase() : "—"}</Descriptions.Item>
            <Descriptions.Item label="Created At">{viewUser.createdAt ? new Date(viewUser.createdAt).toLocaleString() : "—"}</Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
      <Modal title={`Reset Password: ${pwModal?.email || pwModal?.id}`} open={Boolean(pwModal)} onCancel={() => setPwModal(null)} onOk={() => form.submit()}>
        <Form form={form} layout="vertical" onFinish={handleResetPw}>
          <Form.Item name="password" label="New Password" rules={[{ required: true, min: 6 }]}>
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};
