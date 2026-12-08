import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { Card, Table, Button, Space, Tag, Input, Select, message, Typography, Modal, Descriptions } from "antd";
import { SearchOutlined, ReloadOutlined, RollbackOutlined, EyeOutlined } from "@ant-design/icons";
import { apiGet, apiPost, extractArray } from "../../providers/api";

const billingTypes = {
  DIRECT: { label: "Direct checkout", color: "blue" },
  AUTOPAY_INITIAL: { label: "Autopay first payment", color: "cyan" },
  AUTOPAY_RENEWAL: { label: "Autopay renewal", color: "purple" },
  UNKNOWN: { label: "Unclassified", color: "default" },
};

function billingTypeTag(value?: string) {
  const type = billingTypes[value as keyof typeof billingTypes] || billingTypes.UNKNOWN;
  return <Tag color={type.color}>{type.label}</Tag>;
}

export const PaymentsPage: React.FC = () => {
  const navigate = useNavigate();
  const [rows, setRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [billingType, setBillingType] = useState("ALL");
  const [syncing, setSyncing] = useState(false);
  const [refundModal, setRefundModal] = useState<any>(null);
  const [refundOtp, setRefundOtp] = useState("");
  const [otpSent, setOtpSent] = useState(false);
  const [otpLoading, setOtpLoading] = useState(false);
  const [refundLoading, setRefundLoading] = useState(false);
  const [viewPayment, setViewPayment] = useState<any>(null);

  const load = async (type = billingType) => {
    setLoading(true);
    try {
      const params = new URLSearchParams({ billingType: type });
      if (search.trim()) params.set("search", search.trim());
      const data = await apiGet(`/admin/payments?${params}`);
      setRows(extractArray(data));
    } catch (e: any) {
      message.error(e?.message || "Failed loading payments");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const syncRazorpay = async (subscriptionId?: string) => {
    setSyncing(true);
    try {
      const query = subscriptionId ? `?${new URLSearchParams({ subscriptionId })}` : "";
      const result = await apiPost(`/admin/razorpay/sync${query}`, {});
      const summary = `${result?.synced?.payments ?? 0} payments recovered. ${result?.synced?.subscriptions ?? 0} subscriptions checked.`;
      if (result?.status === "partial") {
        message.warning(`Razorpay sync completed with errors. ${summary}`);
      } else {
        message.success(result?.moreSubscriptions ? `${summary} The billing worker checks the remaining subscriptions.` : summary);
      }
      await load();
    } catch (e: any) {
      message.error(e?.message || "Razorpay sync failed");
    } finally {
      setSyncing(false);
    }
  };

  const openRefund = (p: any) => {
    setRefundModal(p);
    setRefundOtp("");
    setOtpSent(false);
  };

  const requestRefundOtp = async () => {
    if (!refundModal) return;
    setOtpLoading(true);
    try {
      const res = await apiPost<any>(`/admin/payments/${refundModal.id}/refund/request-otp`, {});
      setOtpSent(true);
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
        <Space wrap>
          <Button type="primary" onClick={() => navigate("/admin/payments/tvod")}>TVOD Purchases</Button>
          <Input prefix={<SearchOutlined />} placeholder="Order, payment or subscription ID" value={search} onChange={(e) => setSearch(e.target.value)} onPressEnter={() => load()} style={{ width: 260 }} />
          <Select
            aria-label="Billing type"
            value={billingType}
            style={{ minWidth: 180 }}
            options={[{ value: "ALL", label: "All billing types" }, ...Object.entries(billingTypes).map(([value, type]) => ({ value, label: type.label }))]}
            onChange={(type) => { setBillingType(type); load(type); }}
          />
          <Button loading={syncing} onClick={() => syncRazorpay(search.trim().startsWith("sub_") ? search.trim() : undefined)}>Sync Razorpay</Button>
          <Button aria-label="Refresh payments" icon={<ReloadOutlined />} onClick={() => load()} />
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
          { title: "Billing Type", dataIndex: "billingType", render: billingTypeTag },
          { title: "Status", dataIndex: "status", render: (v) => { const s = String(v||"").toUpperCase(); const ok = ["CAPTURED","PAID","SUCCESS","COMPLETED"].includes(s); const refunded = s === "REFUNDED"; return <Tag color={ok?"green":refunded?"orange":"red"}>{ok?"SUCCESS":refunded?"REFUNDED":"FAILED"}</Tag>; } },
          { title: "Date", dataIndex: "createdAt", render: (v, row) => { const date = row.paidAt || v; return date ? new Date(date).toLocaleString() : "—"; } },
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
            <Descriptions.Item label="Billing Type">{billingTypeTag(viewPayment.billingType)}</Descriptions.Item>
            <Descriptions.Item label="Razorpay Subscription ID">{viewPayment.providerSubscriptionId || "—"}</Descriptions.Item>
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
              </>
            )}
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              Enter the verification code sent to the finance mailbox to confirm the refund.
            </Typography.Text>
          </Space>
        )}
      </Modal>
    </Card>
  );
};
