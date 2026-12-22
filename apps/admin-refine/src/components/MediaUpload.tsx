import React, { useEffect, useRef, useState } from "react";
import { openGoogleDriveSignIn } from "../providers/googleDrive";
import { Button, Input, Space, Modal, Segmented, List, Tag, message, Spin, Image, Progress } from "antd";
import { UploadOutlined, CloudOutlined, LinkOutlined, SearchOutlined } from "@ant-design/icons";
import { apiUpload, apiRequest, authHeaders } from "../providers/api";
import { uploadVideo } from "../providers/videoUpload";

interface MediaUploadProps {
  value?: string;
  onChange?: (url: string) => void;
  type?: "image" | "video" | "file";
  folder?: string;
  placeholder?: string;
  accept?: string;
  onUploadingChange?: (uploading: boolean) => void;
}

export const MediaUpload: React.FC<MediaUploadProps> = ({
  value,
  onChange,
  type = "image",
  folder = "posters",
  placeholder = "Paste URL or upload / import from Google Drive",
  accept,
  onUploadingChange,
}) => {
  const [uploading, setUploading] = useState(false);
  const [uploadProgress, setUploadProgress] = useState<number | null>(null);
  const uploadController = useRef<AbortController | null>(null);
  useEffect(() => () => uploadController.current?.abort(), []);
  const [driveOpen, setDriveOpen] = useState(false);
  const [driveConnected, setDriveConnected] = useState(false);
  const [driveFiles, setDriveFiles] = useState<any[]>([]);
  const [driveLoading, setDriveLoading] = useState(false);
  const [scope, setScope] = useState<string>("shared");
  const [searchQ, setSearchQ] = useState("");
  const [importingId, setImportingId] = useState<string | null>(null);

  const loadDriveFiles = async (nextScope = scope, nextQ = searchQ) => {
    setDriveLoading(true);
    try {
      const res = await fetch(
        `/api/gdrive/files?scope=${encodeURIComponent(nextScope)}&type=${type}&q=${encodeURIComponent(nextQ)}`,
        { headers: authHeaders() }
      );
      const data = await res.json();
      setDriveConnected(Boolean(data?.connected !== false && !data?.error));
      setDriveFiles(Array.isArray(data?.files) ? data.files : []);
    } catch {
      setDriveConnected(false);
    } finally {
      setDriveLoading(false);
    }
  };

  useEffect(() => {
    if (driveOpen) loadDriveFiles(scope, searchQ);
  }, [driveOpen, scope]);

  const handleConnectDrive = async () => {
    try {
      await openGoogleDriveSignIn();
      message.info("Complete Google sign-in in the popup, then click Refresh.");
    } catch (err) {
      message.error(err instanceof Error ? err.message : "Could not start Google Drive sign-in.");
    }
  };

  const handleDirectUpload = async (file: File) => {
    if (uploadController.current || importingId) return;
    const controller = new AbortController();
    uploadController.current = controller;
    setUploading(true);
    onUploadingChange?.(true);
    try {
      if (type === "video") {
        setUploadProgress(0);
        const video = await uploadVideo(file, setUploadProgress, controller.signal);
        onChange?.(video.hlsUrl);
        message.success("Video uploaded. Bunny Stream is encoding it for playback.");
        return;
      }
      const data = await apiUpload(`/storage/upload?folder=${encodeURIComponent(folder)}`, file, "file", controller.signal);
      const url = data?.url || data?.hlsUrl || data?.streamUrl || data?.path || "";
      if (url) {
        onChange?.(url);
        message.success("Uploaded successfully");
      } else {
        message.warning("Upload succeeded but no URL returned");
      }
    } catch (e: any) {
      if (!controller.signal.aborted) message.error(e?.message || "Upload failed");
    } finally {
      uploadController.current = null;
      setUploading(false);
      setUploadProgress(null);
      onUploadingChange?.(false);
    }
  };

  const handleImportDrive = async (file: any) => {
    if (uploadController.current || importingId) return;
    setImportingId(file.id);
    onUploadingChange?.(true);
    try {
      if (type === "image") {
        const data = await apiRequest("/api/gdrive/import-image", {
          method: "POST",
          headers: authHeaders({ "Content-Type": "application/json" }),
          body: JSON.stringify({ fileId: file.id, fileName: file.name, folder }),
        });
        const url = data?.url || data?.data?.url;
        if (url) {
          onChange?.(url);
          message.success(`Imported ${file.name}`);
          setDriveOpen(false);
        } else {
          message.error(data?.error || "Image import failed");
        }
      } else {
        const data = await apiRequest("/api/stream-gdrive", {
          method: "POST",
          headers: authHeaders({ "Content-Type": "application/json" }),
          body: JSON.stringify({ fileId: file.id, title: file.name }),
        });
        const url = data?.hlsUrl || data?.streamUrl || data?.guid;
        if (url) {
          onChange?.(url);
          message.success(`Streaming ${file.name} to Bunny Stream`);
          setDriveOpen(false);
        } else if (data?.jobId) {
          message.loading({ content: `Streaming ${file.name} from Drive to Bunny...`, key: data.jobId, duration: 0 });
          setDriveOpen(false);
          const jobId = data.jobId;
          for (let i = 0; i < 120; i++) {
            await new Promise((r) => setTimeout(r, 3000));
            try {
              const jRes = await fetch(`/api/jobs/${encodeURIComponent(jobId)}`, { headers: authHeaders() });
              const jData = await jRes.json();
              const hls = jData?.hlsUrl || jData?.hls_url || jData?.videoMetadata?.hlsUrl || jData?.videoMetadata?.HLSURL;
              const status = String(jData?.status || "").toLowerCase();
              if (hls || status === "completed") {
                if (hls) onChange?.(hls);
                message.success({ content: `Stream ready: ${file.name}`, key: jobId });
                return;
              }
              if (status === "failed" || jData?.error) {
                message.error({ content: jData?.error || "Drive stream failed", key: jobId });
                return;
              }
            } catch { /* keep polling */ }
          }
          message.warning({ content: "Stream is still processing. Check job status later.", key: jobId });
        } else {
          message.error(data?.error || "Video import failed");
        }
      }
    } catch (e: any) {
      message.error(e?.message || "Drive import failed");
    } finally {
      setImportingId(null);
      onUploadingChange?.(false);
    }
  };

  return (
    <Space direction="vertical" style={{ width: "100%" }} size="small">
      <Space.Compact style={{ width: "100%" }}>
        <Input
          prefix={<LinkOutlined />}
          value={value}
          onChange={(e) => onChange?.(e.target.value)}
          placeholder={placeholder}
        />
        <Button loading={uploading} icon={<UploadOutlined />} onClick={() => {
          const inp = document.createElement("input");
          inp.type = "file";
          inp.accept = accept || (type === "video" ? "video/*" : type === "image" ? "image/*" : "*/*");
          inp.onchange = () => {
            if (inp.files?.[0]) handleDirectUpload(inp.files[0]);
          };
          inp.click();
        }}>
          Upload
        </Button>
        <Button icon={<CloudOutlined />} disabled={uploading || Boolean(importingId)} onClick={() => setDriveOpen(true)}>
          Drive
        </Button>
      </Space.Compact>

      {uploadProgress !== null && (
        <Space style={{ width: "100%" }}>
          <Progress percent={uploadProgress} status="active" size="small" style={{ width: 220 }} />
          <Button size="small" onClick={() => uploadController.current?.abort()}>Cancel upload</Button>
        </Space>
      )}

      {type === "image" && value && (
        <Image src={value} height={80} style={{ borderRadius: 6, objectFit: "cover" }} fallback="" />
      )}

      <Modal
        title={`Import ${type === "video" ? "Video" : "Image"} from Google Drive`}
        open={driveOpen}
        onCancel={() => setDriveOpen(false)}
        footer={null}
        width={680}
      >
        <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 12 }} wrap>
          <Segmented
            value={scope}
            onChange={(v) => setScope(String(v))}
            options={[
              { label: "Shared with me", value: "shared" },
              { label: "My Drive", value: "my" },
              { label: "All", value: "all" },
            ]}
          />
          <Space>
            <Input
              prefix={<SearchOutlined />}
              placeholder="Search Drive..."
              value={searchQ}
              onChange={(e) => setSearchQ(e.target.value)}
              onPressEnter={() => loadDriveFiles(scope, searchQ)}
              style={{ width: 180 }}
            />
            <Button onClick={() => loadDriveFiles(scope, searchQ)}>Refresh</Button>
            {!driveConnected && (
              <Button type="primary" onClick={handleConnectDrive}>
                Connect Google Drive
              </Button>
            )}
          </Space>
        </Space>

        {driveLoading ? (
          <div style={{ textAlign: "center", padding: 32 }}><Spin /></div>
        ) : !driveConnected ? (
          <div style={{ textAlign: "center", padding: 24 }}>
            <p>Google Drive is not connected yet.</p>
            <Button type="primary" icon={<CloudOutlined />} onClick={handleConnectDrive}>
              Connect Google Drive
            </Button>
          </div>
        ) : (
          <List
            dataSource={driveFiles}
            locale={{ emptyText: "No matching files found in Drive" }}
            renderItem={(item: any) => (
              <List.Item
                actions={[
                  <Button
                    key="imp"
                    type="primary"
                    size="small"
                    loading={importingId === item.id}
                    onClick={() => handleImportDrive(item)}
                  >
                    Import
                  </Button>,
                ]}
              >
                <List.Item.Meta
                  title={item.name}
                  description={
                    <Space size="small">
                      <Tag>{item.mimeType}</Tag>
                      {item.size && <span>{(Number(item.size) / (1024 * 1024)).toFixed(1)} MB</span>}
                    </Space>
                  }
                />
              </List.Item>
            )}
          />
        )}
      </Modal>
    </Space>
  );
};
