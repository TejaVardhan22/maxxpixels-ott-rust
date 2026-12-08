import React, { useEffect, useState } from "react";
import { Alert, Button, Card, Input, Space, Table, Tag, Typography } from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import { Link } from "react-router";
import { apiGet } from "../../providers/api";

type Purchase = {
  id: number;
  contentId: number;
  contentTitle?: string;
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
  const [filters, setFilters] = useState({ search: "", page: 1 });
  const [refresh, setRefresh] = useState(0);
  const [data, setData] = useState<PurchasesResponse>({ items: [], total: 0, pageSize: 25 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    const params = new URLSearchParams({ search: filters.search, page: String(filters.page) });
    void apiGet<PurchasesResponse>(`/admin/payments/tvod?${params}`)
      .then(result => { if (active) setData(result); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Could not load TVOD purchases.");
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [filters, refresh]);

  return (
    <Card
      title="TVOD Purchases"
      extra={<Link to="/admin/payments">Payment Transactions</Link>}
    >
      <Space wrap style={{ marginBottom: 16 }}>
        <Input.Search
          allowClear
          aria-label="Search TVOD purchases"
          placeholder="Title, buyer name, email or ID"
          onSearch={search => setFilters({ search: search.trim(), page: 1 })}
          style={{ width: 290 }}
        />
        <Button icon={<ReloadOutlined />} onClick={() => setRefresh(value => value + 1)}>Refresh</Button>
      </Space>
      {error ? <Alert type="error" message={error} showIcon /> : (
        <Table<Purchase>
          rowKey="id"
          loading={loading}
          dataSource={data.items}
          locale={{ emptyText: "No TVOD purchases found" }}
          scroll={{ x: 960 }}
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
