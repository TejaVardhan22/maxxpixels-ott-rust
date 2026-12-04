import React, { useState } from "react";
import { useNavigate } from "react-router";
import {
  Card, Form, Input, InputNumber, Select, Button, Row, Col, Space, Alert, Typography, message, Upload, Divider,
} from "antd";
import { ArrowLeftOutlined, CheckCircleOutlined, CopyOutlined, UploadOutlined } from "@ant-design/icons";
import { apiPost, apiUpload } from "../../providers/api";
import { producerDocumentUrl } from "../../utils/externalUrl";

const { Title, Text } = Typography;

const uploadDoc = async (file: File, folder: string) => {
  const res = await apiUpload(`/admin/producers/documents?folder=${encodeURIComponent(folder)}`, file);
  return res?.url || res?.fileUrl || res?.publicUrl || res?.path || res?.key || "";
};

const DocUpload: React.FC<{ value?: string; onChange?: (v: string) => void; folder: string; label: string }> = ({ value, onChange, folder, label }) => {
  const [uploading, setUploading] = useState(false);
  const href = producerDocumentUrl(value);
  return (
    <Space direction="vertical" style={{ width: "100%" }} size={4}>
      <Upload
        showUploadList={false}
        accept=".pdf,.jpg,.jpeg,.png,.webp"
        customRequest={async ({ file, onSuccess, onError }) => {
          try {
            setUploading(true);
            const url = await uploadDoc(file as File, folder);
            onChange?.(url);
            message.success(`${label} uploaded`);
            onSuccess?.({ url } as any);
          } catch (e: any) {
            message.error(e?.message || `Failed to upload ${label}`);
            onError?.(e);
          } finally {
            setUploading(false);
          }
        }}
      >
        <Button icon={<UploadOutlined />} loading={uploading}>Upload {label}</Button>
      </Upload>
      {href ? <a href={href} target="_blank" rel="noreferrer">View uploaded file</a> : <Text type="secondary" style={{ fontSize: 12 }}>No file uploaded</Text>}
    </Space>
  );
};

export const ProducerOnboardingPage: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [saving, setSaving] = useState(false);
  const [receipt, setReceipt] = useState<any>(null);

  const onFinish = async (values: any) => {
    setSaving(true);
    try {
      const res = await apiPost<any>("/admin/producers/onboard", values);
      setReceipt(res || values);
      message.success("Producer onboarded successfully");
    } catch (e: any) {
      message.error(e.message || "Failed to onboard producer");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0 }}>Producer Onboarding</Title>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("/admin/producers")}>Back to Producers</Button>
      </div>

      {receipt && (
        <Alert
          type="success"
          showIcon
          icon={<CheckCircleOutlined />}
          style={{ marginBottom: 16 }}
          message={`Producer "${receipt.studioName || receipt.companyName || ""}" Onboarded`}
          description={
            <Space direction="vertical" size={6}>
              <Text>Portal URL: <a href="https://producer.maxxpixels.com/login" target="_blank" rel="noreferrer"><strong>https://producer.maxxpixels.com/login</strong></a></Text>
              <Text>Login Email: <strong>{receipt.contactEmail || receipt.email || "—"}</strong></Text>
              {receipt.loginPassword && (
                <Space>
                  <Text>Provisioned Password: <code>{receipt.loginPassword}</code></Text>
                  <Button size="small" icon={<CopyOutlined />} onClick={() => { navigator.clipboard?.writeText(receipt.loginPassword); message.success("Password copied"); }}>Copy Password</Button>
                </Space>
              )}
              <Text>Revenue Share: <strong>{receipt.defaultRevenueSharePercentage ?? 70}%</strong></Text>
              <Button
                type="primary"
                size="small"
                icon={<CopyOutlined />}
                onClick={() => {
                  const lines = [
                    "MaxxPixels Producer Portal Login Details",
                    "Portal URL: https://producer.maxxpixels.com/login",
                    `Email: ${receipt.contactEmail || receipt.email || "—"}`,
                    ...(receipt.loginPassword ? [`Password: ${receipt.loginPassword}`] : []),
                  ].join("\n");
                  navigator.clipboard?.writeText(lines);
                  message.success("All login details copied to clipboard");
                }}
              >
                Copy All Login Details
              </Button>
            </Space>
          }
        />
      )}

      <Card>
        <Form form={form} layout="vertical" onFinish={onFinish} initialValues={{ defaultRevenueSharePercentage: 70 }}>
          <Title level={5}>1. Producer / Studio Details</Title>
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="studioName" label="Production House / Studio Name" rules={[{ required: true, message: "Production house name is required" }]}>
                <Input placeholder="Apex Digital Entertainment" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="producerName" label="Producer Name" rules={[{ required: true, message: "Producer name is required" }]}>
                <Input placeholder="Producer full name" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="contactEmail" label="Producer Email" rules={[{ required: true, type: "email", message: "Valid email is required" }]}>
                <Input placeholder="producer@studio.com" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="contactPhone" label="Mobile Number" rules={[{ required: true, message: "Mobile number is required" }]}>
                <Input placeholder="+919876543210" />
              </Form.Item>
            </Col>
          </Row>

          <Divider />
          <Title level={5}>2. KYC & Bank Details</Title>
          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="aadharNumber" label="Aadhaar Number">
                <Input placeholder="12-digit Aadhaar number" maxLength={12} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="panNumber" label="PAN Number">
                <Input placeholder="ABCDE1234F" maxLength={10} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="gstNumber" label="GSTIN (optional)">
                <Input placeholder="36ABCDE1234F1Z5" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="bankName" label="Bank Name">
                <Input placeholder="HDFC Bank" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="bankAccountNumber" label="Bank Account Number">
                <Input placeholder="Account number" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="ifscCode" label="IFSC Code">
                <Input placeholder="HDFC0001234" />
              </Form.Item>
            </Col>
          </Row>

          <Divider />
          <Title level={5}>3. Documents Upload</Title>
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="aadharDocUrl" label="Aadhaar Document Upload">
                <DocUpload folder="producer-kyc/aadhaar" label="Aadhaar" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="panDocUrl" label="PAN Document Upload">
                <DocUpload folder="producer-kyc/pan" label="PAN" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="bankDocUrl" label="Bank Proof Upload (Cheque / Passbook)">
                <DocUpload folder="producer-kyc/bank" label="Bank Proof" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="agreementUrl" label="Agreement Upload">
                <DocUpload folder="producer-agreements" label="Agreement" />
              </Form.Item>
            </Col>
          </Row>

          <Divider />
          <Title level={5}>4. Revenue Share</Title>
          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="defaultRevenueSharePercentage" label="Net Revenue Share (%)" rules={[{ required: true, message: "Revenue share is required" }]}>
                <InputNumber min={0} max={100} style={{ width: "100%" }} addonAfter="%" />
              </Form.Item>
            </Col>
          </Row>

          <Space>
            <Button type="primary" htmlType="submit" loading={saving}>Onboard Producer</Button>
            <Button onClick={() => { form.resetFields(); setReceipt(null); }}>Reset</Button>
          </Space>
        </Form>
      </Card>
    </div>
  );
};

export default ProducerOnboardingPage;
