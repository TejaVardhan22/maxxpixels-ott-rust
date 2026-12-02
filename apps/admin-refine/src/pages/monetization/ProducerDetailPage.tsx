import React, { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router";
import { Card, Descriptions, Table, Tag, Button, Space, Typography, Spin, message, Modal } from "antd";
import { ArrowLeftOutlined, ReloadOutlined, KeyOutlined, CopyOutlined } from "@ant-design/icons";
import { apiGet, apiPost, extractArray } from "../../providers/api";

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

export const ProducerDetailPage: React.FC = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [producer, setProducer] = useState<any>(null);
  const [content, setContent] = useState<any[]>([]);

  const load = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const [p, c] = await Promise.all([
        apiGet(`/admin/producers/${id}`).catch(() => null),
        apiGet(`/admin/producers/${id}/content`).catch(() => []),
      ]);
      setProducer(p);
      setContent(extractArray(c));
    } catch (e: any) {
      message.error(e?.message || "Failed to load producer");
    } finally {
      setLoading(false);
    }
  };

  const resetPassword = async () => {
    if (!id) return;
    try {
      const res = await apiPost<any>(`/admin/producers/${id}/reset-password`, {});
      const email = res?.email || producer?.email || "";
      const newPassword = res?.newPassword || "";
      if (newPassword) {
        copyProducerLoginDetails(email, newPassword);
      }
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
    } catch (e: any) {
      message.error(e?.message || "Failed to reset password");
    }
  };

  useEffect(() => { load(); }, [id]);

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("/admin/producers")}>Back to Producers</Button>
        <Button icon={<ReloadOutlined />} onClick={load}>Refresh</Button>
        <Button icon={<CopyOutlined />} disabled={!producer?.email} onClick={() => copyProducerLoginDetails(producer?.email)} title="Existing passwords are encrypted; use Reset PW & Copy to include a password">Copy URL & Email</Button>
        <Button type="primary" icon={<KeyOutlined />} onClick={resetPassword}>Reset PW & Copy Details</Button>
      </Space>
      <Spin spinning={loading}>
        <Card title={`Producer: ${producer?.companyName || producer?.name || producer?.fullName || id || ""}`} style={{ marginBottom: 16 }}>
          {producer && (
            <Descriptions size="small" column={2} bordered>
              <Descriptions.Item label="ID">{producer.id}</Descriptions.Item>
              <Descriptions.Item label="Status"><Tag color={producer.status === "APPROVED" || producer.status === "ACTIVE" ? "green" : "orange"}>{producer.status || "—"}</Tag></Descriptions.Item>
              <Descriptions.Item label="Name / Studio">{producer.companyName || producer.name || producer.fullName || "—"}</Descriptions.Item>
              <Descriptions.Item label="Login Email">{producer.email || "—"}</Descriptions.Item>
              <Descriptions.Item label="Portal Login URL" span={2}>
                <a href={PRODUCER_PORTAL_URL} target="_blank" rel="noreferrer">{PRODUCER_PORTAL_URL}</a>
              </Descriptions.Item>
              <Descriptions.Item label="Phone">{producer.phoneNumber || producer.phone || "—"}</Descriptions.Item>
              <Descriptions.Item label="KYC Status">{producer.kycStatus || "—"}</Descriptions.Item>
              <Descriptions.Item label="User ID">{producer.userId || "—"}</Descriptions.Item>
              <Descriptions.Item label="Revenue Share">{producer.revenueSharePercent ?? producer.revenueShare ?? "—"}</Descriptions.Item>
              <Descriptions.Item label="GST">{producer.gstNumber || "—"}</Descriptions.Item>
              <Descriptions.Item label="PAN">{producer.panNumber || "—"}</Descriptions.Item>
              <Descriptions.Item label="Bank">{producer.bankName || "—"} {producer.ifscCode || producer.bankIfsc || ""}</Descriptions.Item>
              <Descriptions.Item label="Created">{(producer.createdAt || producer.created_at) ? new Date(producer.createdAt || producer.created_at).toLocaleString() : "—"}</Descriptions.Item>
            </Descriptions>
          )}
        </Card>
        <Card title={`Producer Content (${content.length})`}>
          <Table
            rowKey={(r) => String(r.id)}
            dataSource={content}
            pagination={{ pageSize: 20 }}
            columns={[
              { title: "ID", dataIndex: "id", width: 70 },
              { title: "Title", dataIndex: "title", render: (v, r) => <a onClick={() => navigate(`/admin/movies/${r.id}/edit`)}>{v || "—"}</a> },
              { title: "Type", dataIndex: "contentType", render: (v, r) => v || r.type || "—" },
              { title: "Status", dataIndex: "status", render: (v) => <Tag color={v === "PUBLISHED" ? "green" : v === "DRAFT" ? "orange" : "default"}>{v || "—"}</Tag> },
              { title: "Views", dataIndex: "viewCount", render: (v, r) => v ?? r.views ?? 0 },
              { title: "Created", dataIndex: "createdAt", render: (v, r) => { const d = v || r.created_at; return d ? new Date(d).toLocaleDateString() : "—"; } },
            ]}
          />
        </Card>
      </Spin>
    </div>
  );
};

export default ProducerDetailPage;
