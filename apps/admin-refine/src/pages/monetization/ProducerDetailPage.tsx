import React, { useEffect, useState } from "react";
import { useParams, useNavigate, useSearchParams } from "react-router";
import {
  Card,
  Descriptions,
  Table,
  Tag,
  Button,
  Space,
  Typography,
  Spin,
  message,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  Row,
  Col,
  Divider,
  Upload,
} from "antd";
import {
  ArrowLeftOutlined,
  ReloadOutlined,
  KeyOutlined,
  CopyOutlined,
  EditOutlined,
  UploadOutlined,
} from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiUpload, extractArray } from "../../providers/api";

const { Text } = Typography;
const PRODUCER_PORTAL_URL = "https://producer.maxxpixels.com/login";

const uploadDoc = async (file: File, folder: string) => {
  const res = await apiUpload(`/storage/upload?folder=${encodeURIComponent(folder)}`, file);
  return res?.url || res?.fileUrl || res?.publicUrl || res?.path || res?.key || "";
};

const DocUpload: React.FC<{ value?: string; onChange?: (v: string) => void; folder: string; label: string }> = ({
  value,
  onChange,
  folder,
  label,
}) => {
  const [uploading, setUploading] = useState(false);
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
        <Button size="small" icon={<UploadOutlined />} loading={uploading}>
          {value ? `Replace ${label}` : `Upload ${label}`}
        </Button>
      </Upload>
      {value ? (
        <a href={value} target="_blank" rel="noreferrer">
          View uploaded file
        </a>
      ) : (
        <Text type="secondary" style={{ fontSize: 12 }}>
          No file uploaded
        </Text>
      )}
    </Space>
  );
};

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
  const [searchParams, setSearchParams] = useSearchParams();
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [producer, setProducer] = useState<any>(null);
  const [content, setContent] = useState<any[]>([]);
  const [form] = Form.useForm();

  const populateForm = (p: any) => {
    if (!p) return;
    form.setFieldsValue({
      studioName: p.studioName || p.companyName || p.name || "",
      producerName: p.producerName || p.contactPerson || p.fullName || "",
      contactEmail: p.contactEmail || p.email || "",
      contactPhone: p.contactPhone || p.phoneNumber || p.phone || "",
      status: p.status || "APPROVED",
      kycStatus: p.kycStatus || "PENDING",
      defaultRevenueSharePercentage: Number(p.revenueSharePercent ?? p.revenueShare ?? 70),
      aadharNumber: p.aadharNumber || p.aadhaarNumber || "",
      panNumber: p.panNumber || "",
      gstNumber: p.gstNumber || "",
      bankName: p.bankName || "",
      bankAccountNumber: p.bankAccountNumber || p.accountNumber || "",
      ifscCode: p.ifscCode || p.bankIfsc || "",
      aadharDocUrl: p.aadharDocUrl || p.aadhaarDocUrl || "",
      panDocUrl: p.panDocUrl || "",
      bankDocUrl: p.bankDocUrl || "",
      agreementUrl: p.agreementUrl || p.signedAgreementUrl || "",
    });
  };

  const openEditModal = (p?: any) => {
    const target = p || producer;
    populateForm(target);
    setEditOpen(true);
  };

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
      if (p && searchParams.get("edit") === "1") {
        openEditModal(p);
        setSearchParams({}, { replace: true });
      }
    } catch (e: any) {
      message.error(e?.message || "Failed to load producer");
    } finally {
      setLoading(false);
    }
  };

  const handleSaveEdit = async () => {
    if (!id) return;
    try {
      const values = await form.validateFields();
      setSaving(true);
      const updated = await apiPut<any>(`/admin/producers/${id}`, values);
      message.success("Producer onboarding details updated");
      setEditOpen(false);
      if (updated?.id && String(updated.id) !== String(id)) {
        navigate(`/admin/producers/${updated.id}`, { replace: true });
      } else {
        await load();
      }
    } catch (e: any) {
      if (e?.errorFields) return; // form validation error
      message.error(e?.message || "Failed to update producer details");
    } finally {
      setSaving(false);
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
            <div>
              <b>Portal URL:</b>{" "}
              <a href={PRODUCER_PORTAL_URL} target="_blank" rel="noreferrer">
                {PRODUCER_PORTAL_URL}
              </a>
            </div>
            <div>
              <b>Email:</b> {email || "—"}
            </div>
            <div>
              <b>New Password:</b> <code>{newPassword}</code>
            </div>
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

  useEffect(() => {
    load();
  }, [id]);

  return (
    <div>
      <Space style={{ marginBottom: 16 }} wrap>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("/admin/producers")}>
          Back to Producers
        </Button>
        <Button icon={<ReloadOutlined />} onClick={load}>
          Refresh
        </Button>
        <Button icon={<EditOutlined />} disabled={!producer} onClick={() => openEditModal()}>
          Edit Onboarding Details
        </Button>
        <Button
          icon={<CopyOutlined />}
          disabled={!producer?.email}
          onClick={() => copyProducerLoginDetails(producer?.email)}
          title="Existing passwords are encrypted; use Reset PW & Copy to include a password"
        >
          Copy URL & Email
        </Button>
        <Button type="primary" icon={<KeyOutlined />} onClick={resetPassword}>
          Reset PW & Copy Details
        </Button>
      </Space>

      <Spin spinning={loading}>
        <Card
          title={`Producer: ${producer?.studioName || producer?.companyName || producer?.name || producer?.fullName || id || ""}`}
          style={{ marginBottom: 16 }}
        >
          {producer && (
            <Descriptions size="small" column={2} bordered>
              <Descriptions.Item label="ID">{producer.id}</Descriptions.Item>
              <Descriptions.Item label="Status">
                <Tag color={producer.status === "APPROVED" || producer.status === "ACTIVE" ? "green" : "orange"}>
                  {producer.status || "—"}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="Studio / Company">
                {producer.studioName || producer.companyName || producer.name || "—"}
              </Descriptions.Item>
              <Descriptions.Item label="Producer / Contact Person">
                {producer.producerName || producer.contactPerson || producer.fullName || "—"}
              </Descriptions.Item>
              <Descriptions.Item label="Login Email">{producer.contactEmail || producer.email || "—"}</Descriptions.Item>
              <Descriptions.Item label="Phone">
                {producer.contactPhone || producer.phoneNumber || producer.phone || "—"}
              </Descriptions.Item>
              <Descriptions.Item label="Portal Login URL" span={2}>
                <a href={PRODUCER_PORTAL_URL} target="_blank" rel="noreferrer">
                  {PRODUCER_PORTAL_URL}
                </a>
              </Descriptions.Item>
              <Descriptions.Item label="KYC Status">
                <Tag color={producer.kycStatus === "VERIFIED" || producer.kycStatus === "APPROVED" ? "green" : "orange"}>
                  {producer.kycStatus || "—"}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="Revenue Share">
                {producer.revenueSharePercent ?? producer.revenueShare ?? "—"}%
              </Descriptions.Item>
              <Descriptions.Item label="Aadhaar">{producer.aadharNumber || producer.aadhaarNumber || "—"}</Descriptions.Item>
              <Descriptions.Item label="PAN">{producer.panNumber || "—"}</Descriptions.Item>
              <Descriptions.Item label="GSTIN">{producer.gstNumber || "—"}</Descriptions.Item>
              <Descriptions.Item label="Bank Name">{producer.bankName || "—"}</Descriptions.Item>
              <Descriptions.Item label="Bank Account">
                {producer.bankAccountNumber || producer.accountNumber || "—"}
              </Descriptions.Item>
              <Descriptions.Item label="IFSC Code">{producer.ifscCode || producer.bankIfsc || "—"}</Descriptions.Item>
              <Descriptions.Item label="Documents" span={2}>
                <Space wrap>
                  {(producer.aadharDocUrl || producer.aadhaarDocUrl) && (
                    <a href={producer.aadharDocUrl || producer.aadhaarDocUrl} target="_blank" rel="noreferrer">
                      Aadhaar Doc
                    </a>
                  )}
                  {producer.panDocUrl && (
                    <a href={producer.panDocUrl} target="_blank" rel="noreferrer">
                      PAN Doc
                    </a>
                  )}
                  {producer.bankDocUrl && (
                    <a href={producer.bankDocUrl} target="_blank" rel="noreferrer">
                      Bank Proof
                    </a>
                  )}
                  {(producer.agreementUrl || producer.signedAgreementUrl) && (
                    <a href={producer.agreementUrl || producer.signedAgreementUrl} target="_blank" rel="noreferrer">
                      Agreement
                    </a>
                  )}
                  {!producer.aadharDocUrl &&
                    !producer.aadhaarDocUrl &&
                    !producer.panDocUrl &&
                    !producer.bankDocUrl &&
                    !producer.agreementUrl &&
                    !producer.signedAgreementUrl && "—"}
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="User ID">{producer.userId || "—"}</Descriptions.Item>
              <Descriptions.Item label="Created">
                {producer.createdAt || producer.created_at
                  ? new Date(producer.createdAt || producer.created_at).toLocaleString()
                  : "—"}
              </Descriptions.Item>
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
              {
                title: "Title",
                dataIndex: "title",
                render: (v, r) => <a onClick={() => navigate(`/admin/movies/${r.id}/edit`)}>{v || "—"}</a>,
              },
              { title: "Type", dataIndex: "contentType", render: (v, r) => v || r.type || "—" },
              {
                title: "Status",
                dataIndex: "status",
                render: (v) => (
                  <Tag color={v === "PUBLISHED" ? "green" : v === "DRAFT" ? "orange" : "default"}>{v || "—"}</Tag>
                ),
              },
              { title: "Views", dataIndex: "viewCount", render: (v, r) => v ?? r.views ?? 0 },
              {
                title: "Created",
                dataIndex: "createdAt",
                render: (v, r) => {
                  const d = v || r.created_at;
                  return d ? new Date(d).toLocaleDateString() : "—";
                },
              },
            ]}
          />
        </Card>
      </Spin>

      <Modal
        title="Edit Producer Onboarding Details"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={handleSaveEdit}
        okText="Save Changes"
        confirmLoading={saving}
        width={780}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item
                name="studioName"
                label="Production House / Studio Name"
                rules={[{ required: true, message: "Studio name is required" }]}
              >
                <Input placeholder="Apex Digital Entertainment" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="producerName" label="Producer / Contact Person Name">
                <Input placeholder="Producer full name" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                name="contactEmail"
                label="Login / Contact Email"
                rules={[{ required: true, type: "email", message: "Valid email is required" }]}
              >
                <Input placeholder="producer@studio.com" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="contactPhone" label="Mobile Number">
                <Input placeholder="+919876543210" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="status" label="Account Status">
                <Select
                  options={[
                    { value: "APPROVED", label: "APPROVED" },
                    { value: "PENDING", label: "PENDING" },
                    { value: "REJECTED", label: "REJECTED" },
                    { value: "SUSPENDED", label: "SUSPENDED" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="kycStatus" label="KYC Status">
                <Select
                  options={[
                    { value: "PENDING", label: "PENDING" },
                    { value: "VERIFIED", label: "VERIFIED" },
                    { value: "APPROVED", label: "APPROVED" },
                    { value: "REJECTED", label: "REJECTED" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="defaultRevenueSharePercentage" label="Net Revenue Share (%)">
                <InputNumber min={0} max={100} style={{ width: "100%" }} addonAfter="%" />
              </Form.Item>
            </Col>
          </Row>

          <Divider style={{ margin: "12px 0" }}>KYC & Bank Details</Divider>
          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="aadharNumber" label="Aadhaar Number">
                <Input placeholder="12-digit Aadhaar" maxLength={12} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="panNumber" label="PAN Number">
                <Input placeholder="ABCDE1234F" maxLength={10} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="gstNumber" label="GSTIN">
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

          <Divider style={{ margin: "12px 0" }}>Documents</Divider>
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="aadharDocUrl" label="Aadhaar Document">
                <DocUpload folder="producer-kyc/aadhaar" label="Aadhaar" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="panDocUrl" label="PAN Document">
                <DocUpload folder="producer-kyc/pan" label="PAN" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="bankDocUrl" label="Bank Proof">
                <DocUpload folder="producer-kyc/bank" label="Bank Proof" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="agreementUrl" label="Signed Agreement">
                <DocUpload folder="producer-agreements" label="Agreement" />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>
    </div>
  );
};

export default ProducerDetailPage;
