import React, { useEffect, useState } from "react";
import { Alert, Button, Card, DatePicker, Input, Space, Table, Tag, Typography } from "antd";
import { DownloadOutlined, ReloadOutlined } from "@ant-design/icons";
import { Link } from "react-router";
import dayjs from "dayjs";
import { apiGet, apiGetBlob } from "../../providers/api";

type Purchase = {
  id: number;
  contentId: number;
  contentTitle?: string;
  productionHouse?: string;
  producerName?: string;
  userId: number;
  userName?: string;
  userEmail?: string;
  purchasedAt?: string;
  expiresAt?: string;
  amountPaid?: number;
  currency?: string;
  status?: string;
};

type PurchasesResponse = { items: Purchase[]; total: number; pageSize: number };

const dateFormat = new Intl.DateTimeFormat("en-IN", {
  dateStyle: "medium",
  timeStyle: "medium",
  timeZone: "Asia/Kolkata",
});

function formatDate(value?: string) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "—" : dateFormat.format(date);
}

export const TVODPurchasesPage: React.FC = () => {
  const [filters, setFilters] = useState({ search: "", title: "", productionHouse: "", producerName: "", from: "", to: "", page: 1 });
  const [refresh, setRefresh] = useState(0);
  const [data, setData] = useState<PurchasesResponse>({ items: [], total: 0, pageSize: 25 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    const params = new URLSearchParams({ ...filters, page: String(filters.page) });
    void apiGet<PurchasesResponse>(`/admin/payments/tvod?${params}`)
      .then(result => { if (active) setData(result); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Could not load TVOD purchases.");
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [filters, refresh]);

  const download = async () => {
    const { search, title, productionHouse, producerName, from, to } = filters;
    if (!from || !to) return;
    setExporting(true);
    setExportError("");
    try {
      const params = new URLSearchParams({ search, title, productionHouse, producerName, from, to });
      const blob = await apiGetBlob(`/admin/payments/tvod/export?${params}`);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `tvod-purchases-${from}-to-${to}.xlsx`;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (err: unknown) {
      setExportError(err instanceof Error ? err.message : "Could not download TVOD purchases.");
    } finally {
      setExporting(false);
    }
  };

  return (
    <Card
      title="TVOD Purchases"
      extra={<Link to="/admin/payments">Payment Transactions</Link>}
    >
      <Space wrap style={{ marginBottom: 16 }}>
        <Input.Search
          allowClear
          aria-label="Content title"
          placeholder="Search by title"
          onSearch={title => setFilters(current => ({ ...current, title: title.trim(), page: 1 }))}
          style={{ width: 235 }}
        />
        <Input.Search
          allowClear
          aria-label="Production house"
          placeholder="Filter by production house"
          onSearch={productionHouse => setFilters(current => ({ ...current, productionHouse: productionHouse.trim(), page: 1 }))}
          style={{ width: 235 }}
        />
        <Input.Search
          allowClear
          aria-label="Producer name"
          placeholder="Filter by producer name"
          onSearch={producerName => setFilters(current => ({ ...current, producerName: producerName.trim(), page: 1 }))}
          style={{ width: 235 }}
        />
        <Input.Search
          allowClear
          aria-label="Search TVOD purchases"
          placeholder="Title, buyer name, email or ID"
          onSearch={search => setFilters(current => ({ ...current, search: search.trim(), page: 1 }))}
          style={{ width: 290 }}
        />
        <DatePicker.RangePicker
          aria-label="Purchase date range (IST)"
          placeholder={["From date", "To date"]}
          format="DD MMM YYYY"
          value={filters.from && filters.to ? [dayjs(filters.from), dayjs(filters.to)] : null}
          onChange={dates => {
            setExportError("");
            setFilters(current => ({ ...current, from: dates?.[0]?.format("YYYY-MM-DD") || "", to: dates?.[1]?.format("YYYY-MM-DD") || "", page: 1 }));
          }}
        />
        <Button type="primary" icon={<DownloadOutlined />} disabled={!filters.from || !filters.to || loading || Boolean(error)} loading={exporting} onClick={download}>
          Download Excel
        </Button>
        <Button icon={<ReloadOutlined />} onClick={() => setRefresh(value => value + 1)}>Refresh</Button>
      </Space>
      <Typography.Paragraph type="secondary">Dates are in IST. Select both dates to download the matching purchases.</Typography.Paragraph>
      {exportError && <Alert type="error" message={exportError} showIcon style={{ marginBottom: 16 }} />}
      {error ? <Alert type="error" message={error} showIcon /> : (
        <Table<Purchase>
          rowKey="id"
          loading={loading}
          dataSource={data.items}
          locale={{ emptyText: "No TVOD purchases found" }}
          scroll={{ x: 1200 }}
          pagination={{
            current: filters.page,
            pageSize: data.pageSize,
            total: data.total,
            showSizeChanger: false,
            onChange: page => setFilters(current => ({ ...current, page })),
          }}
          columns={[
            { title: "Purchase ID", dataIndex: "id" },
            { title: "Content", render: (_, row) => <>
              <div>{row.contentTitle || "Title unavailable"}</div>
              <Typography.Text type="secondary">#{row.contentId}</Typography.Text>
            </> },
            { title: "Production house", dataIndex: "productionHouse", render: value => value || "—" },
            { title: "Producer", dataIndex: "producerName", render: value => value || "—" },
            { title: "Buyer", render: (_, row) => <>
              <div>{row.userName || row.userEmail || "User unavailable"} (#{row.userId})</div>
              {row.userName && row.userEmail && <Typography.Text type="secondary">{row.userEmail}</Typography.Text>}
            </> },
            { title: "Purchased (IST)", dataIndex: "purchasedAt", render: formatDate },
            { title: "Expires (IST)", dataIndex: "expiresAt", render: formatDate },
            { title: "Amount paid", render: (_, row) => row.amountPaid == null ? "—" : `${row.currency || "INR"} ${row.amountPaid.toFixed(2)}` },
            { title: "Status", dataIndex: "status", render: value => {
              const status = String(value || "Unknown").toUpperCase();
              return <Tag color={status === "ACTIVE" ? "green" : status === "REFUNDED" ? "orange" : "default"}>{status}</Tag>;
            } },
          ]}
        />
      )}
    </Card>
  );
};
