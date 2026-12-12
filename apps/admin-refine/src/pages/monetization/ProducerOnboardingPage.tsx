import React, { useState } from "react";
import { useNavigate } from "react-router";
import {
  Card, Form, Input, InputNumber, Select, Button, Row, Col, Space, Alert, Typography, message, Divider,
} from "antd";
import { ArrowLeftOutlined, CheckCircleOutlined, CopyOutlined } from "@ant-design/icons";
import { apiPost } from "../../providers/api";
import { ProducerDocumentUpload } from "../../components/ProducerDocumentUpload";

const { Title, Text } = Typography;

export const ProducerOnboardingPage: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [saving, setSaving] = useState(false);
  const [pendingUploads, setPendingUploads] = useState(0);
  const trackDocumentUpload = (uploading: boolean) => setPendingUploads(count => count + (uploading ? 1 : -1));
  const [receipt, setReceipt] = useState<any>(null);

  const onFinish = async (values: any) => {
    if (pendingUploads > 0) return;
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
                <ProducerDocumentUpload onUploadingChange={trackDocumentUpload} folder="producer-kyc/aadhaar" label="Aadhaar" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="panDocUrl" label="PAN Document Upload">
                <ProducerDocumentUpload onUploadingChange={trackDocumentUpload} folder="producer-kyc/pan" label="PAN" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="bankDocUrl" label="Bank Proof Upload (Cheque / Passbook)">
                <ProducerDocumentUpload onUploadingChange={trackDocumentUpload} folder="producer-kyc/bank" label="Bank Proof" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="agreementUrl" label="Agreement Upload">
                <ProducerDocumentUpload onUploadingChange={trackDocumentUpload} folder="producer-agreements" label="Agreement" />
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
            <Button type="primary" htmlType="submit" loading={saving} disabled={pendingUploads > 0}>Onboard Producer</Button>
            <Button disabled={pendingUploads > 0} onClick={() => { form.resetFields(); setReceipt(null); }}>Reset</Button>
          </Space>
        </Form>
      </Card>
    </div>
  );
};

export default ProducerOnboardingPage;
