'use client';

import React, { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router";
import { Card, Row, Col, Typography, Table, Tag, Select, Space, Button, Spin, Statistic, theme } from "antd";
import { LogoutOutlined, ReloadOutlined } from "@ant-design/icons";
import { LineChart, Line, BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from "recharts";
import { apiGet, hasPortalSession, clearPortalSession } from "../../providers/api";
import { registerPortalDevice } from "../../utils/deviceInfo";

const { Title, Text } = Typography;

export default function ProducerDashboardPage() {
  const { token } = theme.useToken();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<any>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [selectedContentId, setSelectedContentId] = useState<number | undefined>(undefined);

  const isProducerHost = typeof window !== "undefined" && window.location.hostname.toLowerCase().startsWith("producer.");
  const loginPath = isProducerHost ? "/login" : "/producer/login";

  const load = async (contentId?: number) => {
    if (!hasPortalSession()) {
      navigate(loginPath, { replace: true });
      return;
    }
    setLoading(true);
    setLoadError(null);
    try {
      const qs = contentId ? `?contentId=${contentId}` : "";
      const res = await apiGet<any>(`/producer/analytics/dashboard${qs}`);
      // The Monolith returns `summary` and `content`; the Go API compatibility
      // handler returns `totalTitles` and `titles`. Normalize both here so a
      // valid response from either service does not show an empty dashboard.
      const rawContent = Array.isArray(res?.content) ? res.content : Array.isArray(res?.titles) ? res.titles : [];
      const normalized = {
        ...res,
        profile: res?.profile || {},
        summary: res?.summary || {
          totalSubmissions: res?.totalTitles,
          totalViews: res?.totalViews,
          monthlyViews: res?.monthlyViews,
          uniqueViews: res?.uniqueViews,
          watchHours: res?.watchHours,
          vastAdsPlayed: res?.vastAdsPlayed,
          adsGateUniqueViews: res?.adsGateUniqueViews,
        },
        content: rawContent,
        series: Array.isArray(res?.series) ? res.series : [],
      };
      setData(normalized);
      const sid = normalized?.selectedContentId || normalized?.content?.[0]?.id;
      if (sid) setSelectedContentId(Number(sid));
    } catch (e: any) {
      const error = e?.message || "Failed to load producer dashboard";
      setLoadError(error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    try {
      const key = "maxxpixels.producer-device-registered";
      if (hasPortalSession() && !sessionStorage.getItem(key)) {
        sessionStorage.setItem(key, "1");
        registerPortalDevice("PRODUCER_DASHBOARD").catch(() => {});
      }
    } catch {}
  }, []);

  const onSelectContent = (id: number) => {
    setSelectedContentId(id);
    load(id);
  };

  const logout = () => {
    void clearPortalSession();
    navigate(loginPath, { replace: true });
  };

  const summary = data?.summary || {};
  const content = Array.isArray(data?.content) ? data.content : [];
  const series = Array.isArray(data?.series) ? data.series : [];
  const profile = data?.profile || {};

  const selectedTitle = useMemo(() => content.find((c: any) => Number(c.id) === Number(selectedContentId))?.title, [content, selectedContentId]);

  return (
    <div className="admin-console admin-producer-dashboard" style={{ padding: 24, minHeight: "100vh", background: token.colorBgLayout, color: token.colorText }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 20, gap: 12, flexWrap: "wrap" }}>
        <div>
          <Title level={3} style={{ color: token.colorText, margin: 0 }}>Producer Dashboard</Title>
          <Text type="secondary">{profile.studioName || profile.companyName || profile.email || "Studio"} {profile.email ? `• ${profile.email}` : ""}</Text>
        </div>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => load(selectedContentId)}>Refresh</Button>
          <Button danger icon={<LogoutOutlined />} onClick={logout}>Logout</Button>
        </Space>
      </div>

      {loadError && !loading ? (
        <Card style={{ marginBottom: 16 }}>
          <Space direction="vertical">
            <Text type="danger">Dashboard data could not be loaded.</Text>
            <Text type="secondary">{loadError}</Text>
            <Button icon={<ReloadOutlined />} onClick={() => load(selectedContentId)}>Try again</Button>
          </Space>
        </Card>
      ) : null}

      {data && !loadError ? <Spin spinning={loading}>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={12} md={4}><Card ><Statistic title="Content" value={summary.totalSubmissions || 0} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Total Views" value={summary.totalViews || 0} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Views This Month" value={summary.monthlyViews || 0} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Unique Views" value={summary.uniqueViews || 0} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Watch Hours" value={Number(summary.watchHours || 0).toFixed(2)} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Ads / VAST Played" value={summary.vastAdsPlayed || 0} /></Card></Col>
          <Col xs={12} md={4}><Card ><Statistic title="Ads Gate" value={`${summary.adsGateUniqueViews || 1000} UV`} valueStyle={{ color: token.colorWarning }} /></Card></Col>
        </Row>

        <Card style={{ marginBottom: 16 }} title="Content Performance"
          extra={
            <Space>
              <Text type="secondary">Select content:</Text>
              <Select
                style={{ width: 280, maxWidth: "100%" }}
                value={selectedContentId}
                onChange={onSelectContent}
                options={content.map((c: any) => ({ value: Number(c.id), label: `${c.title || "Untitled"} (#${c.id})` }))}
                placeholder="Select content"
              />
            </Space>
          }
        >
          <Table
            rowKey={(r: any) => String(r.id)}
            dataSource={content}
            pagination={{ pageSize: 10 }}
            size="small"
            onRow={(r: any) => ({ onClick: () => onSelectContent(Number(r.id)), style: { cursor: "pointer" } })}
            columns={[
              { title: "Title", dataIndex: "title", render: (v: string, r: any) => <Space><span>{v || "—"}</span>{Number(r.id)===Number(selectedContentId)?<Tag color="blue">Selected</Tag>:null}</Space> },
              { title: "Status", dataIndex: "status", render: (v: string) => <Tag>{v || "—"}</Tag> },
              { title: "Total Views", dataIndex: "totalViews", render: (v: number) => v ?? 0 },
              { title: "Unique Views", dataIndex: "uniqueViews", render: (v: number) => <span>{v ?? 0} {(Number(v||0) < 1000) ? <Tag color="orange">Ads locked</Tag> : <Tag color="green">Ads enabled</Tag>}</span> },
              { title: "Watch Hours", dataIndex: "watchHours", render: (v: number) => Number(v || 0).toFixed(2) },
              { title: "VAST Ads Played", dataIndex: "vastAdsPlayed", render: (v: number) => v ?? 0 },
              { title: "Ad Events", dataIndex: "adsRun", render: (v: number) => v ?? 0 },
            ]}
          />
        </Card>

        <Row gutter={[16, 16]}>
          <Col xs={24} lg={14}>
            <Card title={`Views & Ads Trend ${selectedTitle ? `- ${selectedTitle}` : ""}`}>
              <div style={{ width: "100%", height: 300 }}>
                <ResponsiveContainer>
                  <LineChart data={series}>
                    <CartesianGrid strokeDasharray="3 3" stroke={token.colorBorderSecondary} />
                    <XAxis dataKey="label" stroke={token.colorTextSecondary} />
                    <YAxis stroke={token.colorTextSecondary} />
                    <Tooltip />
                    <Legend />
                    <Line type="monotone" dataKey="views" stroke="#3b82f6" name="Total Views" />
                    <Line type="monotone" dataKey="uniqueViews" stroke="#22c55e" name="Unique Views" />
                    <Line type="monotone" dataKey="adsRun" stroke="#f59e0b" name="Ads Run" />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            </Card>
          </Col>
          <Col xs={24} lg={10}>
            <Card title={`Watch Hours ${selectedTitle ? `- ${selectedTitle}` : ""}`}>
              <div style={{ width: "100%", height: 300 }}>
                <ResponsiveContainer>
                  <BarChart data={series}>
                    <CartesianGrid strokeDasharray="3 3" stroke={token.colorBorderSecondary} />
                    <XAxis dataKey="label" stroke={token.colorTextSecondary} />
                    <YAxis stroke={token.colorTextSecondary} />
                    <Tooltip />
                    <Bar dataKey="watchHours" fill="#8b5cf6" name="Watch Hours" />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            </Card>
          </Col>
        </Row>
      </Spin> : loading ? <Spin /> : null}
    </div>
  );
}
