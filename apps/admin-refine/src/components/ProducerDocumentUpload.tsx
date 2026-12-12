import { useState } from "react";
import { Button, Progress, Space, Typography, Upload, message } from "antd";
import { UploadOutlined } from "@ant-design/icons";
import { apiUploadProducerDocument } from "../providers/api";
import { producerDocumentUrl } from "../utils/externalUrl";

interface Props {
  value?: string;
  onChange?: (url: string) => void;
  onUploadingChange?: (uploading: boolean) => void;
  folder: string;
  label: string;
}

export function ProducerDocumentUpload({ value, onChange, onUploadingChange, folder, label }: Props) {
  const [progress, setProgress] = useState<number | null>(null);
  const uploading = progress !== null;
  const href = producerDocumentUrl(value);

  return (
    <Space direction="vertical" style={{ width: "100%" }} size={4}>
      <Upload
        showUploadList={false}
        disabled={uploading}
        accept=".pdf,.jpg,.jpeg,.png,.webp"
        customRequest={async ({ file, onSuccess, onError }) => {
          setProgress(0);
          onUploadingChange?.(true);
          try {
            const url = await apiUploadProducerDocument(file as File, folder, setProgress);
            onChange?.(url);
            onSuccess?.({ url });
            message.success(`${label} uploaded`);
          } catch (error) {
            const uploadError = error instanceof Error ? error : new Error(`Failed to upload ${label}`);
            onError?.(uploadError);
            message.error(uploadError.message);
          } finally {
            setProgress(null);
            onUploadingChange?.(false);
          }
        }}
      >
        <Button icon={<UploadOutlined />} loading={uploading} disabled={uploading}>
          {progress === 100 ? "Saving document…" : value ? `Replace ${label}` : `Upload ${label}`}
        </Button>
      </Upload>
      {progress !== null && <Progress percent={progress} size="small" status="active" />}
      {href ? (
        <a href={href} target="_blank" rel="noreferrer">View uploaded file</a>
      ) : !uploading && (
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>No file uploaded</Typography.Text>
      )}
    </Space>
  );
}
