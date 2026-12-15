import React, { useEffect, useMemo, useState } from "react";
import { Card, Tabs, Table, Button, Space, Tag, Input, Modal, Form, Popconfirm, message, Typography, Drawer, Descriptions } from "antd";
import { SearchOutlined, ReloadOutlined, KeyOutlined, StopOutlined, LaptopOutlined, EyeOutlined } from "@ant-design/icons";
import { apiGet, apiPost, apiPut, extractArray } from "../../providers/api";

function formatLastSuccessfulPayment(method?: string, type?: string) {
  if (!type) return "—";
  const label = type === "TVOD" ? "Movie rental" : type === "SUBSCRIPTION" ? "Subscription" : "Type unknown";
  return `${label} · ${method?.toUpperCase() || "Method unknown"}`;
}

export const UsersPage: React.FC = () => {
  const [users, setUsers] = useState<any[]>([]);
  const [devices, setDevices] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [pwModal, setPwModal] = useState<any>(null);
  const [viewUser, setViewUser] = useState<any>(null);
  const [viewDevice, setViewDevice] = useState<any>(null);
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

  const handleRevokeDevice = async (device: any) => {
    try {
      await apiPost(`/admin/devices/${device.id}/revoke`, {});
      message.success("Device revoked");
      load();
    } catch (e: any) {
      message.error(e?.message || "Failed revoking device");
    }
  };

  const filteredDevices = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return devices;
    return devices.filter((d) =>
      [
        d.userId,
        d.userName,
        d.userEmail,
        d.userPhone,
        d.deviceName,
        d.deviceBrand,
        d.deviceModel,
        d.deviceId,
        d.deviceType,
        d.platform,
        d.browserName,
        d.osName,
        d.appSource,
        d.ipAddress,
        d.appVersion,
      ]
        .filter((v) => v !== undefined && v !== null && v !== "")
        .some((v) => String(v).toLowerCase().includes(q)),
    );
  }, [devices, search]);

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
                  { title: "Plan", dataIndex: "packageName", render: (v) => <Tag color="purple">{v || "—"}</Tag> },
                  { title: "Subscription", dataIndex: "subscriptionStatus", render: (v) => { const s=String(v||"").toUpperCase(); const color=s==="ACTIVE"?"green":s==="CANCELLED"||s==="EXPIRED"?"red":s?"orange":"default"; return <Tag color={color}>{s || "NONE"}</Tag>; } },
                  { title: "AutoPay", dataIndex: "autoRenew", render: (v) => <Tag color={v ? "blue" : "default"}>{v ? "ON" : "OFF"}</Tag> },
                  { title: "Last Successful Payment", dataIndex: "lastPaymentMethod", render: (v, r) => formatLastSuccessfulPayment(v, r.lastPaymentType) },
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
            label: `Registered Devices (${filteredDevices.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={filteredDevices}
                pagination={{ pageSize: 15 }}
                columns={[
                  {
                    title: "User",
                    dataIndex: "userId",
                    width: 210,
                    render: (v, r) => {
                      const primary = r.userName || r.userEmail || `User #${v}`;
                      const contact = r.userEmail || r.userPhone;
                      return (
                        <div>
                          <strong>{primary}</strong>
                          <div style={{ fontSize: 12, opacity: 0.7 }}>
                            #{v}{contact && contact !== primary ? ` · ${contact}` : ""}
                          </div>
                        </div>
                      );
                    },
                  },
                  {
                    title: "Device",
                    dataIndex: "deviceName",
                    render: (v, r) => {
                      const primary = v || r.deviceModel || r.deviceId || "—";
                      const subParts: string[] = [];
                      if (r.deviceBrand) subParts.push(r.deviceBrand);
                      if (r.deviceModel && r.deviceModel !== primary) subParts.push(r.deviceModel);
                      if (r.deviceId && r.deviceId !== primary) subParts.push(r.deviceId);
                      return (
                        <div>
                          <Space size={6} wrap>
                            <strong>{primary}</strong>
                            {r.appSource && <Tag>{String(r.appSource)}</Tag>}
                          </Space>
                          {subParts.length > 0 && (
                            <div style={{ fontSize: 12, opacity: 0.7 }}>{subParts.join(" · ")}</div>
                          )}
                        </div>
                      );
                    },
                  },
                  {
                    title: "Browser / OS",
                    dataIndex: "osName",
                    width: 170,
                    render: (v, r) => {
                      const browser = [r.browserName, r.browserVersion].filter(Boolean).join(" ");
                      const os = [v, r.osVersion].filter(Boolean).join(" ");
                      return (
                        <div>
                          <div>{browser || r.platform || "—"}</div>
                          {os && <div style={{ fontSize: 12, opacity: 0.7 }}>{os}</div>}
                        </div>
                      );
                    },
                  },
                  {
                    title: "Type",
                    dataIndex: "deviceType",
                    width: 120,
                    render: (v, r) => {
                      const typeLabel = String(v || r.platform || "—").toUpperCase();
                      const platLabel = String(r.platform || "").toUpperCase();
                      const color =
                        typeLabel === "ANDROID"
                          ? "green"
                          : typeLabel === "IOS"
                          ? "blue"
                          : typeLabel === "WEB" || typeLabel === "DESKTOP"
                          ? "purple"
                          : typeLabel === "TABLET"
                          ? "cyan"
                          : typeLabel === "TV"
                          ? "gold"
                          : "default";
                      return (
                        <div>
                          <Tag color={color}>{typeLabel}</Tag>
                          {platLabel && platLabel !== typeLabel && (
                            <div style={{ fontSize: 11, opacity: 0.7 }}>{platLabel}</div>
                          )}
                        </div>
                      );
                    },
                  },
                  {
                    title: "App Version",
                    dataIndex: "appVersion",
                    width: 135,
                    render: (v, r) => (
                      <div>
                        <span>{v || "—"}</span>
                        {r.appBuild && (
                          <div style={{ fontSize: 12, opacity: 0.7 }}>Build {r.appBuild}</div>
                        )}
                      </div>
                    ),
                  },
                  {
                    title: "Status",
                    dataIndex: "isActive",
                    width: 135,
                    render: (v, r) => {
                      const active = v === true || v === "true" || v === 1;
                      const streaming = r.isStreaming === true || r.isStreaming === "true" || r.isStreaming === 1;
                      return (
                        <Space size={4} wrap>
                          <Tag color={active ? "green" : "default"}>{active ? "ACTIVE" : "REVOKED"}</Tag>
                          {active && streaming && <Tag color="processing">STREAMING</Tag>}
                        </Space>
                      );
                    },
                  },
                  {
                    title: "Last Seen",
                    dataIndex: "lastSeen",
                    width: 170,
                    render: (v, r) => {
                      const raw = v || r.lastActiveAt || r.createdAt;
                      if (!raw) return "—";
                      const d = new Date(raw);
                      return isNaN(d.getTime()) ? String(raw) : d.toLocaleString();
                    },
                  },
                  {
                    title: "Actions",
                    width: 175,
                    render: (_, r) => {
                      const active = r.isActive === true || r.isActive === "true" || r.isActive === 1;
                      return (
                        <Space>
                          <Button size="small" icon={<EyeOutlined />} onClick={() => setViewDevice(r)}>
                            View
                          </Button>
                          {active ? (
                            <Popconfirm title="Revoke this device?" onConfirm={() => handleRevokeDevice(r)}>
                              <Button size="small" danger icon={<StopOutlined />}>
                                Revoke
                              </Button>
                            </Popconfirm>
                          ) : null}
                        </Space>
                      );
                    },
                  },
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
            <Descriptions.Item label="Plan">{viewUser.packageName || "—"}</Descriptions.Item>
            <Descriptions.Item label="Subscription Status">{String(viewUser.subscriptionStatus || "NONE").toUpperCase()}</Descriptions.Item>
            <Descriptions.Item label="Subscription Ends">{viewUser.subscriptionEndsAt ? new Date(viewUser.subscriptionEndsAt).toLocaleString("en-IN", { timeZone: "Asia/Kolkata", timeZoneName: "short" }) : "—"}</Descriptions.Item>
            <Descriptions.Item label="AutoPay / Auto-Renew">{viewUser.autoRenew ? "ON" : "OFF"}</Descriptions.Item>
            <Descriptions.Item label="Last Successful Payment">{formatLastSuccessfulPayment(viewUser.lastPaymentMethod, viewUser.lastPaymentType)}</Descriptions.Item>
            <Descriptions.Item label="Created At">{viewUser.createdAt ? new Date(viewUser.createdAt).toLocaleString() : "—"}</Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
      <Drawer title="Device & User Details" open={Boolean(viewDevice)} onClose={() => setViewDevice(null)} width={560}>
        {viewDevice && (
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label="User Name">{viewDevice.userName || "—"}</Descriptions.Item>
            <Descriptions.Item label="User ID">#{viewDevice.userId}</Descriptions.Item>
            <Descriptions.Item label="Email">{viewDevice.userEmail || "—"}</Descriptions.Item>
            <Descriptions.Item label="Mobile">{viewDevice.userPhone || "—"}</Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag color={viewDevice.isActive === true || viewDevice.isActive === "true" || viewDevice.isActive === 1 ? "green" : "default"}>
                {viewDevice.isActive === true || viewDevice.isActive === "true" || viewDevice.isActive === 1 ? "ACTIVE" : "REVOKED"}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Streaming Now">
              <Tag color={viewDevice.isStreaming ? "processing" : "default"}>
                {viewDevice.isStreaming ? "STREAMING" : "IDLE"}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="App Source">{viewDevice.appSource || "—"}</Descriptions.Item>
            <Descriptions.Item label="Device Name">{viewDevice.deviceName || "—"}</Descriptions.Item>
            <Descriptions.Item label="Brand">{viewDevice.deviceBrand || "—"}</Descriptions.Item>
            <Descriptions.Item label="Model">{viewDevice.deviceModel || "—"}</Descriptions.Item>
            <Descriptions.Item label="Device Type">{viewDevice.deviceType || "—"}</Descriptions.Item>
            <Descriptions.Item label="Platform">{viewDevice.platform || "—"}</Descriptions.Item>
            <Descriptions.Item label="Browser">
              {[viewDevice.browserName, viewDevice.browserVersion].filter(Boolean).join(" ") || "—"}
            </Descriptions.Item>
            <Descriptions.Item label="OS">
              {[viewDevice.osName, viewDevice.osVersion].filter(Boolean).join(" ") || "—"}
            </Descriptions.Item>
            <Descriptions.Item label="App Version / Build">
              {[viewDevice.appVersion, viewDevice.appBuild ? `Build ${viewDevice.appBuild}` : ""].filter(Boolean).join(" · ") || "—"}
            </Descriptions.Item>
            <Descriptions.Item label="Tablet / Emulator">
              {`Tablet: ${viewDevice.isTablet ? "Yes" : "No"} · Emulator: ${viewDevice.isEmulator ? "Yes" : "No"}`}
            </Descriptions.Item>
            <Descriptions.Item label="IP Address">{viewDevice.ipAddress || "—"}</Descriptions.Item>
            <Descriptions.Item label="Device ID">
              <Typography.Text copyable style={{ wordBreak: "break-all" }}>{viewDevice.deviceId || "—"}</Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="User-Agent">
              <div style={{ fontSize: 12, wordBreak: "break-all" }}>{viewDevice.userAgent || "—"}</div>
            </Descriptions.Item>
            <Descriptions.Item label="Last Seen">
              {viewDevice.lastSeen ? new Date(viewDevice.lastSeen).toLocaleString() : "—"}
            </Descriptions.Item>
            <Descriptions.Item label="Registered At">
              {viewDevice.createdAt ? new Date(viewDevice.createdAt).toLocaleString() : "—"}
            </Descriptions.Item>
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
