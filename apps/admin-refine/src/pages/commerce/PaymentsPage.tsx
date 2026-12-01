import React, { useEffect, useState } from "react";
import { Card, Table, Button, Space, Tag, Input, Popconfirm, message, Typography, Modal, Descriptions } from "antd";
import { SearchOutlined, ReloadOutlined, RollbackOutlined, EyeOutlined } from "@ant-design/icons";
import { apiGet, apiPost, extractArray } from "../../providers/api";

export const PaymentsPage: React.FC = () => {
  const [rows, setRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [refundModal, setRefundModal] = useState<any>(null);
  const [refundOtp, setRefundOtp] = useState("");
  const [otpSent, setOtpSent] = useState(false);
  const [otpLoading, setOtpLoading] = useState(false);
  const [refundLoading, setRefundLoading] = useState(false);
  const [devOtp, setDevOtp] = useState("");
  const [viewPayment, setViewPayment] = useState<any>(null);

  const load = async () => {
    setLoading(true);
    try {
      const data = await apiGet(`/admin/payments?size=100${search ? `&search=${encodeURIComponent(search)}` : ""}`);
      setRows(extractArray(data));
    } catch (e: any) {
      message.error(e?.message || "Failed loading payments");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const openRefund = (p: any) => {
    setRefundModal(p);
    setRefundOtp("");
    setOtpSent(false);
    setDevOtp("");
  };

  const requestRefundOtp = async () => {
    if (!refundModal) return;
    setOtpLoading(true);
    try {
      const res = await apiPost<any>(`/admin/payments/${refundModal.id}/refund/request-otp`, {});
      setOtpSent(true);
      if (res?.devOtp) setDevOtp(String(res.devOtp));
      message.success(res?.message || "OTP sent for refund verification");
    } catch (e: any) {
      message.error(e?.message || "Failed to send OTP");
    } finally {
      setOtpLoading(false);
    }
  };

  const confirmRefund = async () => {
    if (!refundModal) return;
    if (!refundOtp.trim()) { message.warning("Enter OTP"); return; }
    setRefundLoading(true);
    try {
      await apiPost(`/admin/payments/${refundModal.id}/refund/confirm`, { otp: refundOtp.trim(), reason: "Admin verified refund" });
      message.success("Refund completed");
      setRefundModal(null);
      load();
    } catch (e: any) {
      message.error(e?.message || "Refund failed");
    } finally {
      setRefundLoading(false);
    }
  };

  return (
    <Card
      title={<Typography.Title level={4} style={{ margin: 0 }}>Payments & Transactions</Typography.Title>}
      extra={
        <Space>
          <Input prefix={<SearchOutlined />} placeholder="Search order / payment ID..." value={search} onChange={(e) => setSearch(e.target.value)} onPressEnter={load} style={{ width: 240 }} />
          <Button onClick={async () => { try { const r:any = await apiPost("/admin/razorpay/sync", {}); message.success(`Razorpay synced: ${JSON.stringify(r?.synced || r)}`); load(); } catch(e:any){ message.error(e?.message||"Sync failed"); } }}>Sync Razorpay</Button>
          <Button icon={<ReloadOutlined />} onClick={load} />
        </Space>
      }
    >
      <Table
        rowKey="id"
        loading={loading}
        dataSource={rows}
        pagination={{ pageSize: 15 }}
        columns={[
          { title: "ID", dataIndex: "id", width: 70 },
          { title: "Transaction / Payment ID", dataIndex: "transactionId", render: (v, r) => <div><div>{v || r.providerPaymentId || r.orderId || "—"}</div><div style={{fontSize:12,opacity:0.7}}>{r.orderId && r.orderId !== (v || r.providerPaymentId) ? r.orderId : ""}</div></div> },
          { title: "User", dataIndex: "userName", render: (v, r) => <div><strong>{r.userPhone || r.phone || "—"}</strong><div style={{fontSize:12,opacity:0.7}}>{v || r.userEmail || "—"}</div></div> },
          { title: "Amount", dataIndex: "amount", render: (v, r) => `${r.currency || "INR"} ${v ?? 0}` },
          { title: "Provider", dataIndex: "provider", render: (v) => <Tag>{v || "RAZORPAY"}</Tag> },
          { title: "Status", dataIndex: "status", render: (v) => { const s = String(v||"").toUpperCase(); const ok = ["CAPTURED","PAID","SUCCESS","COMPLETED"].includes(s); const refunded = s === "REFUNDED"; return <Tag color={ok?"green":refunded?"orange":"red"}>{ok?"SUCCESS":refunded?"REFUNDED":"FAILED"}</Tag>; } },
          { title: "Date", dataIndex: "createdAt", render: (v) => { if(!v) return "—"; const d=new Date(v); return isNaN(d.getTime())?String(v):d.toLocaleString(); } },
          {
            title: "Actions",
            width: 170,
            render: (_, r) => {
              const s = String(r.status||"").toUpperCase();
              const canRefund = ["CAPTURED","PAID","SUCCESS","COMPLETED"].includes(s);
              return (
                <Space>
                  <Button size="small" icon={<EyeOutlined />} onClick={() => setViewPayment(r)} />
                  {canRefund ? <Button size="small" danger icon={<RollbackOutlined />} onClick={() => openRefund(r)}>Refund</Button> : null}
                </Space>
              );
            },
          },
        ]}
      />

      <Modal title="Transaction Details" open={Boolean(viewPayment)} onCancel={() => setViewPayment(null)} footer={<Button onClick={() => setViewPayment(null)}>Close</Button>} width={720}>
        {viewPayment && (
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label="ID">{viewPayment.id}</Descriptions.Item>
            <Descriptions.Item label="Transaction ID">{viewPayment.transactionId || viewPayment.transaction_id || "—"}</Descriptions.Item>
            <Descriptions.Item label="Order ID">{viewPayment.orderId || viewPayment.order_id || "—"}</Descriptions.Item>
            <Descriptions.Item label="Provider Payment ID">{viewPayment.providerPaymentId || viewPayment.provider_payment_id || "—"}</Descriptions.Item>
            <Descriptions.Item label="Provider Order ID">{viewPayment.providerOrderId || viewPayment.provider_order_id || "—"}</Descriptions.Item>
            <Descriptions.Item label="User">{viewPayment.userName || "—"} ({viewPayment.userPhone || "—"}) {viewPayment.userEmail ? `- ${viewPayment.userEmail}` : ""}</Descriptions.Item>
            <Descriptions.Item label="Amount">{viewPayment.currency || "INR"} {viewPayment.amount ?? "—"}</Descriptions.Item>
            <Descriptions.Item label="Refunded Amount">{viewPayment.currency || "INR"} {viewPayment.refundedAmount ?? viewPayment.refunded_amount ?? 0}</Descriptions.Item>
            <Descriptions.Item label="Provider">{viewPayment.provider || "RAZORPAY"}</Descriptions.Item>
            <Descriptions.Item label="Status">{String(viewPayment.status || "").toUpperCase()}</Descriptions.Item>
            <Descriptions.Item label="Payment Method">{viewPayment.paymentMethod || viewPayment.payment_method || "—"}</Descriptions.Item>
            <Descriptions.Item label="Created At">{viewPayment.createdAt ? new Date(viewPayment.createdAt).toLocaleString() : "—"}</Descriptions.Item>
            <Descriptions.Item label="Paid At">{viewPayment.paidAt || viewPayment.paid_at ? new Date(viewPayment.paidAt || viewPayment.paid_at).toLocaleString() : "—"}</Descriptions.Item>
            <Descriptions.Item label="Error / Reason">{viewPayment.failureReason || viewPayment.failure_reason || viewPayment.errorDescription || viewPayment.error_description || "—"}</Descriptions.Item>
            <Descriptions.Item label="Razorpay">{(viewPayment.provider || "RAZORPAY").toUpperCase().includes("RAZORPAY") ? "Integrated (order/payment IDs shown above)" : "—"}</Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
      <Modal
        title="Confirm Refund"
        open={Boolean(refundModal)}
        onCancel={() => setRefundModal(null)}
        footer={[
          <Button key="cancel" onClick={() => setRefundModal(null)}>Cancel</Button>,
          !otpSent ? <Button key="otp" type="primary" loading={otpLoading} onClick={requestRefundOtp}>Send OTP</Button> : null,
          otpSent ? <Button key="refund" danger type="primary" loading={refundLoading} onClick={confirmRefund}>Verify OTP & Refund</Button> : null,
        ]}
      >
        {refundModal && (
          <Space direction="vertical" style={{ width: "100%" }} size="middle">
            <Descriptions size="small" column={1} bordered>
              <Descriptions.Item label="Payment ID">{refundModal.transactionId || refundModal.providerPaymentId || refundModal.id}</Descriptions.Item>
              <Descriptions.Item label="User">{refundModal.userName || "—"} ({refundModal.userPhone || "—"})</Descriptions.Item>
              <Descriptions.Item label="Amount">{refundModal.currency || "INR"} {refundModal.amount}</Descriptions.Item>
              <Descriptions.Item label="Status">{String(refundModal.status || "").toUpperCase()}</Descriptions.Item>
            </Descriptions>
            {otpSent && (
              <>
                <Input placeholder="Enter 6-digit OTP" value={refundOtp} onChange={(e) => setRefundOtp(e.target.value)} maxLength={6} />
                {devOtp ? <Tag color="gold">Dev OTP: {devOtp}</Tag> : null}
              </>
            )}
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              Admin OTP verification is required before refund. In production, OTP should be delivered via configured SMS/email.
            </Typography.Text>
          </Space>
        )}
      </Modal>
    </Card>
  );
};
