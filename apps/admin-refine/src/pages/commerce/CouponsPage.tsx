import React, { useEffect, useState } from "react";
import { Card, Table, Button, Space, Tag, Modal, Form, Input, InputNumber, Select, Switch, Popconfirm, message, Typography, Descriptions, Row, Col } from "antd";
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined, EyeOutlined } from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiDelete, extractArray } from "../../providers/api";
import { CalendarDateTimePicker } from "../../components/DateTimePickers";

export const CouponsPage: React.FC = () => {
  const [rows, setRows] = useState<any[]>([]);
  const [plans, setPlans] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [view, setView] = useState<any>(null);
  const [form] = Form.useForm();

  const load = async () => {
    setLoading(true);
    try {
      const [c, p] = await Promise.all([apiGet("/admin/coupons").catch(() => []), apiGet("/admin/plans").catch(() => [])]);
      setRows(extractArray(c));
      setPlans(extractArray(p));
    } catch (e: any) {
      message.error(e?.message || "Failed loading coupons");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const handleSave = async (vals: any) => {
    try {
      if (editing?.id) {
        await apiPut(`/admin/coupons/${editing.id}`, vals);
      } else {
        await apiPost("/admin/coupons", vals);
      }
      message.success("Coupon saved");
      setOpen(false);
      load();
    } catch (e: any) {
      message.error(e?.message || "Save failed");
    }
  };

  return (
    <Card
      title={<Typography.Title level={4} style={{ margin: 0 }}>Promo Coupons</Typography.Title>}
      extra={
        <Space>
          <Button icon={<ReloadOutlined />} onClick={load} />
          <Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditing(null); form.resetFields(); form.setFieldsValue({ discountType: "PERCENTAGE", discountValue: 20, maxUses: 100, usagePerUser: 1, isActive: true }); setOpen(true); }}>
            New Coupon
          </Button>
        </Space>
      }
    >
      <Table
        rowKey="id"
        loading={loading}
        dataSource={rows}
        columns={[
          { title: "Code", dataIndex: "code", render: (v) => <Tag color="blue">{v}</Tag> },
          { title: "Discount", render: (_, r) => r.discountType === "PERCENTAGE" ? `${r.discountValue}%` : `₹${r.discountValue}` },
          { title: "Used / Max", render: (_, r) => `${r.usedCount ?? r.used_count ?? 0} / ${r.maxUses ?? r.usageLimit ?? r.usage_limit ?? "∞"}` },
          { title: "Active", dataIndex: "isActive", render: (v) => <Tag color={v !== false ? "green" : "default"}>{v !== false ? "ACTIVE" : "OFF"}</Tag> },
          {
            title: "Actions",
            width: 160,
            render: (_, r) => (
              <Space>
                <Button size="small" icon={<EyeOutlined />} onClick={() => setView(r)} />
                <Button size="small" icon={<EditOutlined />} onClick={() => { setEditing(r); form.setFieldsValue({ ...r, maxUses: r.maxUses ?? r.usageLimit, minOrderAmount: r.minOrderAmount ?? r.minimumAmount, maxDiscountAmount: r.maxDiscountAmount ?? r.maximumDiscount }); setOpen(true); }} />
                <Popconfirm title="Delete coupon?" onConfirm={async () => { await apiDelete(`/admin/coupons/${r.id}`); load(); }}>
                  <Button size="small" danger icon={<DeleteOutlined />} />
                </Popconfirm>
              </Space>
            ),
          },
        ]}
      />

      <Modal title="Coupon Details" open={Boolean(view)} onCancel={() => setView(null)} footer={<Button onClick={() => setView(null)}>Close</Button>} width={640}>
        {view && (
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label="ID">{view.id}</Descriptions.Item>
            <Descriptions.Item label="Code">{view.code}</Descriptions.Item>
            <Descriptions.Item label="Description">{view.description || "—"}</Descriptions.Item>
            <Descriptions.Item label="Discount">{view.discountType === "PERCENTAGE" ? `${view.discountValue}%` : `${view.currency || "INR"} ${view.discountValue}`}</Descriptions.Item>
            <Descriptions.Item label="Max Discount">{view.maxDiscountAmount ?? view.maximumDiscount ?? "—"}</Descriptions.Item>
            <Descriptions.Item label="Min Order Amount">{view.minOrderAmount ?? view.minimumAmount ?? "—"}</Descriptions.Item>
            <Descriptions.Item label="Usage">{view.usedCount ?? 0} / {view.maxUses ?? view.usageLimit ?? "∞"}</Descriptions.Item>
            <Descriptions.Item label="Usage Per User">{view.usagePerUser ?? "—"}</Descriptions.Item>
            <Descriptions.Item label="Applicable Plan ID">{view.applicablePlanId ?? "All"}</Descriptions.Item>
            <Descriptions.Item label="Valid From">{view.validFrom ? new Date(view.validFrom).toLocaleString() : "—"}</Descriptions.Item>
            <Descriptions.Item label="Valid Until">{view.validUntil ? new Date(view.validUntil).toLocaleString() : "—"}</Descriptions.Item>
            <Descriptions.Item label="Active">{(view.isActive !== false) ? "ACTIVE" : "OFF"}</Descriptions.Item>
            <Descriptions.Item label="Created At">{view.createdAt ? new Date(view.createdAt).toLocaleString() : "—"}</Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
      <Modal title={editing ? "Edit Coupon" : "Create Coupon"} open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} width={760}>
        <Form form={form} layout="vertical" onFinish={handleSave}>
          <Row gutter={12}>
            <Col span={12}><Form.Item name="code" label="Coupon Code" rules={[{ required: true }]}><Input placeholder="MAXX50" /></Form.Item></Col>
            <Col span={12}><Form.Item name="description" label="Description"><Input placeholder="Festival offer..." /></Form.Item></Col>
            <Col span={8}><Form.Item name="discountType" label="Discount Type" rules={[{ required: true }]}><Select options={[{ label: "Percentage (%)", value: "PERCENTAGE" }, { label: "Flat (INR)", value: "FIXED" }]} /></Form.Item></Col>
            <Col span={8}><Form.Item name="discountValue" label="Discount Value" rules={[{ required: true }]}><InputNumber style={{ width: "100%" }} min={0} /></Form.Item></Col>
            <Col span={8}><Form.Item name="maxDiscountAmount" label="Max Discount (₹)"><InputNumber style={{ width: "100%" }} min={0} placeholder="Cap for %" /></Form.Item></Col>
            <Col span={8}><Form.Item name="minOrderAmount" label="Min Order Amount (₹)"><InputNumber style={{ width: "100%" }} min={0} /></Form.Item></Col>
            <Col span={8}><Form.Item name="maxUses" label="Max Uses"><InputNumber style={{ width: "100%" }} min={1} /></Form.Item></Col>
            <Col span={8}><Form.Item name="usagePerUser" label="Usage Per User"><InputNumber style={{ width: "100%" }} min={1} /></Form.Item></Col>
            <Col span={12}><Form.Item name="validFrom" label="Valid From"><CalendarDateTimePicker placeholder="Start date/time" /></Form.Item></Col>
            <Col span={12}><Form.Item name="validUntil" label="Valid Until"><CalendarDateTimePicker placeholder="End date/time" /></Form.Item></Col>
            <Col span={16}><Form.Item name="applicablePlanId" label="Applicable Plan (optional)"><Select allowClear placeholder="All plans" options={plans.map((p:any)=>({ value: p.id, label: `${p.name} (${p.code || p.id})` }))} /></Form.Item></Col>
            <Col span={8}><Form.Item name="isActive" label="Active" valuePropName="checked"><Switch /></Form.Item></Col>
          </Row>
        </Form>
      </Modal>
    </Card>
  );
};
