import React, { useEffect, useRef, useState } from "react";
import { useLocation, useNavigate, useParams, useSearchParams } from "react-router";
import {
  Table,
  Button,
  Space,
  Tag,
  Drawer,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  Switch,
  Popconfirm,
  Row,
  Col,
  Tabs,
  Descriptions,
  Spin,
  Divider,
  Empty,
  message,
  Typography,
  Card,
  Image,
} from "antd";
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ReloadOutlined,
  PlaySquareOutlined,
  EyeOutlined,
  SearchOutlined,
  VideoCameraOutlined,
} from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiDelete, extractArray } from "../../providers/api";
import { MediaUpload } from "../../components/MediaUpload";
import { CalendarDatePicker, CalendarDateTimePicker, TimerPicker } from "../../components/DateTimePickers";

const { Title, Text } = Typography;

function parseDurationToSeconds(raw: string): number {
  if (!raw) return 0;
  const s = String(raw).trim();
  if (/^\d+$/.test(s)) return Number(s);
  if (s.includes(":")) {
    const parts = s.split(":").map((p) => Number(p) || 0);
    if (parts.length === 3) return parts[0] * 3600 + parts[1] * 60 + parts[2];
    if (parts.length === 2) return parts[0] * 60 + parts[1];
  }
  return 0;
}

function secondsToHMS(secs?: number | null): string {
  if (!secs || secs <= 0) return "";
  const h = Math.floor(secs / 3600);
  const m = Math.floor((secs % 3600) / 60);
  const s = secs % 60;
  return [h, m, s].map((n) => String(n).padStart(2, "0")).join(":");
}

function metadataNames(raw: any): string[] {
  const values = Array.isArray(raw) ? raw : raw == null ? [] : [raw];
  return [...new Set(values.map(v => typeof v === "object" && v ? (v.name || v.title || v.id || "") : String(v ?? "")).filter(Boolean))];
}
function metadataOptions(available: string[], selected: string[]) {
  return [...new Set([...available, ...selected])].map(value => ({ value, label: value }));
}

export const SeriesPage: React.FC = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const { id } = useParams<{ id?: string }>();
  const [params] = useSearchParams();
  const manageId = params.get("manage");
  const [rows, setRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [mediaBusy, setMediaBusy] = useState<Record<string, boolean>>({});
  const mediaStatus = (key: string) => (busy: boolean) => setMediaBusy(prev => ({ ...prev, [key]: busy }));
  const seriesUploading = Boolean(mediaBusy.seriesPoster || mediaBusy.seriesBanner || mediaBusy.seriesTrailer);
  const seasonUploading = Boolean(mediaBusy.seasonPoster);
  const episodeUploading = Boolean(mediaBusy.episodeVideo || mediaBusy.episodeThumbnail);

  // Master data dropdowns (DB-driven, matching MovieFormPage)
  const [categories, setCategories] = useState<string[]>([]);
  const [genres, setGenres] = useState<string[]>([]);
  const [languages, setLanguages] = useState<string[]>([]);
  const [producers, setProducers] = useState<string[]>([]);

  // Create / Edit Series Drawer
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [saving, setSaving] = useState(false);
  const [editLoading, setEditLoading] = useState(false);
  const editRequest = useRef(0);
  const [form] = Form.useForm();
  const watchedStatus = Form.useWatch("status", form) || "PUBLISHED";
  const watchedPoster = Form.useWatch("posterUrl", form) || "";
  const watchedBanner = Form.useWatch("bannerUrl", form) || "";
  const watchedCategories = metadataNames(Form.useWatch("categories", form));
  const watchedGenres = metadataNames(Form.useWatch("genres", form));
  const watchedProducer = metadataNames(Form.useWatch("producer", form));

  // View Series Drawer
  const [viewOpen, setViewOpen] = useState(false);
  const [viewItem, setViewItem] = useState<any>(null);

  // Seasons & Episodes Manager Drawer
  const [episodesDrawerOpen, setEpisodesDrawerOpen] = useState(false);
  const [activeSeries, setActiveSeries] = useState<any>(null);
  const [seasons, setSeasons] = useState<any[]>([]);
  const [seasonsLoading, setSeasonsLoading] = useState(false);
  const [activeSeasonId, setActiveSeasonId] = useState<string>("");
  const [episodesMap, setEpisodesMap] = useState<Record<number, any[]>>({});
  const [episodesLoading, setEpisodesLoading] = useState(false);
  const [episodeLoadErrors, setEpisodeLoadErrors] = useState<Record<number, string>>({});

  // Add Season Modal
  const [seasonModalOpen, setSeasonModalOpen] = useState(false);
  const [seasonSaving, setSeasonSaving] = useState(false);
  const [seasonForm] = Form.useForm();

  // Add / Edit Episode Modal
  const [epModalOpen, setEpModalOpen] = useState(false);
  const [editingEp, setEditingEp] = useState<any>(null);
  const [epSaving, setEpSaving] = useState(false);
  const [epForm] = Form.useForm();

  const loadMasterData = async () => {
    try {
      const [catRes, genRes, langRes, prodRes] = await Promise.all([
        apiGet("/admin/categories").catch(() => []),
        apiGet("/admin/genres").catch(() => []),
        apiGet("/admin/languages").catch(() => []),
        apiGet("/admin/producers").catch(() => []),
      ]);
      setCategories(extractArray(catRes).map((c: any) => c.name || c).filter(Boolean));
      setGenres(extractArray(genRes).map((g: any) => g.name || g).filter(Boolean));
      setLanguages(extractArray(langRes).map((l: any) => l.name || l).filter(Boolean));
      setProducers(extractArray(prodRes).map((p: any) => p.studioName || p.companyName || p.producerName || p.contactPerson || p.name).filter(Boolean));
    } catch {}
  };

  const loadSeries = async () => {
    setLoading(true);
    try {
      const data = await apiGet("/admin/series?size=200");
      setRows(extractArray(data));
    } catch (e: any) {
      message.error(e?.message || "Failed to load web series");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadMasterData();
    loadSeries();
  }, []);

  const openCreateSeries = () => {
    editRequest.current++;
    setEditLoading(false);
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({
      status: "PUBLISHED",
      monetization: "SVOD",
      ageRating: "UA_13+",
      isPremium: true,
      rentPrice: 0,
      validityHours: 48,
    });
    setDrawerOpen(true);
  };

  const openEditSeries = async (rec: any) => {
    const request = ++editRequest.current;
    setEditLoading(true);
    setEditing(rec);
    form.resetFields();
    setDrawerOpen(true);
    const applyDetail = (d: any) => {
      const banner = (item: any) => item?.landscapeImageUrl || item?.bannerImageUrl || item?.backdropUrl || item?.bannerUrl || item?.landscapeUrl || item?.landscape_image_url || item?.banner_image_url || item?.backdrop_url;
      form.setFieldsValue({
        title: d.title,
        description: d.description || "",
        language: d.originalLanguage || d.language || d.originalLanguageCode || "",
        categories: metadataNames(d.categories ?? d.category),
        genres: metadataNames(d.genres ?? d.genre),
        producer: d.producer || d.productionHouse || d.productionName || d.producerName || d.production_name || "",
        ageRating: d.ageRating || "UA_13+",
        releaseDate: d.releaseDate ? String(d.releaseDate).slice(0, 10) : d.releaseYear ? `${d.releaseYear}-01-01` : "",
        monetization: d.monetization || d.accessType || "SVOD",
        rentPrice: Number(d.rentPrice ?? d.rent_price ?? 0),
        validityHours: Number(d.validityHours ?? d.validity_hours) || undefined,
        scheduledPublishAt: d.scheduledPublishAt,
        expiresAt: d.expiresAt,
        status: d.status || "PUBLISHED",
        isPremium: d.monetization !== "AVOD" && d.monetization !== "FREE",
        posterUrl: d.posterUrl || "",
        bannerUrl: banner(d) || banner(rec) || "",
        trailerUrl: d.trailerUrl || "",
      });
    };
    applyDetail(rec);
    try {
      const detail = await apiGet<any>(`/admin/series/${rec.id}`);
      if (request === editRequest.current && detail) applyDetail(detail);
    } catch {
      if (request === editRequest.current) message.warning("Could not refresh series details. Reopen the editor before saving.");
      return;
    }
    if (request === editRequest.current) setEditLoading(false);
  };

  const handleSaveSeries = async (values: any) => {
    if (editLoading) return;
    if (seriesUploading) { message.warning("Wait for the media upload to finish."); return; }
    if (values.monetization === "TVOD" && (!Number.isFinite(values.rentPrice) || values.rentPrice < 0 || (values.rentPrice > 0 && (values.rentPrice < 1 || !Number.isSafeInteger(values.validityHours) || values.validityHours <= 0)))) {
      message.error("Enter ₹0 for episode-only rentals, or a price of at least ₹1 and a valid duration.");
      return;
    }
    if (values.status === "SCHEDULED" && !values.scheduledPublishAt) {
      message.warning("Pick a Schedule Publish Date & Time");
      return;
    }
    const sched = values.scheduledPublishAt ? new Date(values.scheduledPublishAt) : null;
    const expires = values.expiresAt ? new Date(values.expiresAt) : null;
    if (sched && isNaN(sched.getTime())) { message.error("Invalid Schedule Publish Date & Time"); return; }
    if (values.status === "SCHEDULED" && sched && sched.getTime() <= Date.now()) { message.error("Schedule Publish Date & Time must be in the future"); return; }
    if (expires && isNaN(expires.getTime())) { message.error("Invalid Auto-Expire / License End date"); return; }
    if (expires && sched && expires.getTime() <= sched.getTime()) { message.error("Auto-Expire / License End must be after Publish Date & Time"); return; }
    setSaving(true);
    try {
      const payload = {
        ...values,
        contentType: "SERIES",
        backdropUrl: values.bannerUrl,
        bannerUrl: values.bannerUrl,
        landscapeUrl: values.bannerUrl,
        bannerImageUrl: values.bannerUrl,
        landscapeImageUrl: values.bannerUrl,
        ...(values.monetization === "TVOD" && values.rentPrice === 0 ? { validityHours: 0 } : {}),
        accessType: values.monetization,
        isPremium: values.monetization !== "AVOD" && values.monetization !== "FREE",
      };
      if (editing?.id) {
        await apiPut(`/admin/series/${editing.id}`, payload);
        message.success("Web Series updated");
        setDrawerOpen(false);
        loadSeries();
      } else {
        const created = await apiPost<any>("/admin/series", payload);
        message.success("Web Series created! Now add Seasons & Episodes.");
        setDrawerOpen(false);
        await loadSeries();
        if (created?.id) {
          openSeasonsManager(created);
        }
      }
    } catch (e: any) {
      message.error(e?.message || "Save failed");
    } finally {
      setSaving(false);
    }
  };

  // --- Seasons & Episodes Manager ---

  const loadSeasonEpisodes = async (seriesId: number, seasonId: number) => {
    setEpisodesLoading(true);
    try {
      const eps = extractArray(await apiGet(`/admin/series/${seriesId}/seasons/${seasonId}/episodes`));
      setEpisodesMap((prev) => ({ ...prev, [seasonId]: eps }));
      setEpisodeLoadErrors(prev => ({ ...prev, [seasonId]: "" }));
    } catch (e: any) {
      setEpisodeLoadErrors(prev => ({ ...prev, [seasonId]: e.message || "Could not load episodes" }));
    } finally {
      setEpisodesLoading(false);
    }
  };

  const loadSeasons = async (series: any) => {
    if (!series?.id) return;
    setSeasonsLoading(true);
    try {
      const list = extractArray(await apiGet(`/admin/series/${series.id}/seasons`));
      setSeasons(list);
      if (list.length > 0) {
        const firstId = list[0].id;
        setActiveSeasonId(String(firstId));
        await loadSeasonEpisodes(series.id, firstId);
      } else {
        setActiveSeasonId("");
      }
    } catch (e: any) {
      message.error(e?.message || "Failed to load seasons");
    } finally {
      setSeasonsLoading(false);
    }
  };

  const openSeasonsManager = (series: any) => {
    setActiveSeries(series);
    setSeasons([]);
    setEpisodesMap({});
    setEpisodeLoadErrors({});
    setEpisodesDrawerOpen(true);
    loadSeasons(series);
  };

  // Direct links from the all-content catalog work on desktop and the admin WebView.
  useEffect(() => {
    if (location.pathname.endsWith("/new")) {
      openCreateSeries();
      navigate("/admin/series", { replace: true });
      return;
    }
    const targetId = id || manageId;
    if (!targetId || !/^\d+$/.test(targetId)) return;
    let cancelled = false;
    apiGet<any>(`/admin/series/${targetId}`).then(rec => {
      if (cancelled || !rec?.id) return;
      if (id) void openEditSeries(rec); else openSeasonsManager(rec);
      navigate("/admin/series", { replace: true });
    }).catch((e: any) => { if (!cancelled) message.error(e?.message || "Unable to open this web series"); });
    return () => { cancelled = true; };
  }, [location.pathname, id, manageId]);

  const handleCreateSeason = async (vals: any) => {
    if (seasonUploading) { message.warning("Wait for the season poster upload to finish."); return; }
    if (!activeSeries?.id) return;
    setSeasonSaving(true);
    try {
      const created = await apiPost<any>(`/admin/series/${activeSeries.id}/seasons`, vals);
      message.success(`Season ${created?.seasonNumber || vals.seasonNumber} added`);
      setSeasonModalOpen(false);
      await loadSeasons(activeSeries);
      void loadSeries();
      if (created?.id) {
        setActiveSeasonId(String(created.id));
        await loadSeasonEpisodes(activeSeries.id, created.id);
      }
    } catch (e: any) {
      message.error(e?.message || "Failed to create season");
    } finally {
      setSeasonSaving(false);
    }
  };

  const handleDeleteSeason = async (seasonId: number) => {
    if (!activeSeries?.id) return;
    try {
      await apiDelete(`/admin/series/${activeSeries.id}/seasons/${seasonId}`);
      message.success("Season deleted");
      loadSeasons(activeSeries);
      void loadSeries();
    } catch (e: any) {
      message.error(e?.message || "Failed to delete season");
    }
  };

  const openAddEpisode = (seasonId: number) => {
    const existing = episodesMap[seasonId] || [];
    const nextNum = existing.length > 0 ? Math.max(...existing.map((e: any) => Number(e.episodeNumber || 0))) + 1 : 1;
    setEditingEp(null);
    epForm.resetFields();
    epForm.setFieldsValue({
      episodeNumber: nextNum,
      title: `Episode ${nextNum}`,
      status: "PUBLISHED",
      accessType: activeSeries?.monetization || activeSeries?.accessType || "SVOD",
      isFreePreview: false,
      rentPrice: 0,
      validityHours: activeSeries?.validityHours || 48,
    });
    setEpModalOpen(true);
  };

  const openEditEpisode = (ep: any) => {
    setEditingEp(ep);
    epForm.resetFields();
    epForm.setFieldsValue({
      episodeNumber: ep.episodeNumber,
      title: ep.title,
      description: ep.description || ep.synopsis || "",
      videoUrl: ep.videoUrl || "",
      thumbnailUrl: ep.thumbnailUrl || ep.stillImageUrl || "",
      durationTime: secondsToHMS(ep.durationSeconds || (ep.durationMinutes ? ep.durationMinutes * 60 : 0)),
      releaseDate: ep.releaseDate ? String(ep.releaseDate).slice(0, 10) : "",
      accessType: (activeSeries?.monetization || activeSeries?.accessType) === "TVOD" ? "TVOD" : ep.accessType || activeSeries?.monetization || "SVOD",
      rentPrice: ep.rentPrice ?? 0,
      validityHours: ep.validityHours || activeSeries?.validityHours || 48,
      isFreePreview: Boolean(ep.isFreePreview),
      status: ep.status || "PUBLISHED",
    });
    setEpModalOpen(true);
  };

  const handleSaveEpisode = async (vals: any) => {
    if (episodeUploading) { message.warning("Wait for the episode media upload to finish."); return; }
    if (!activeSeries?.id || !activeSeasonId) return;
    const sid = Number(activeSeasonId);
    setEpSaving(true);
    try {
      const durSecs = parseDurationToSeconds(vals.durationTime || "");
      const payload = {
        episodeNumber: vals.episodeNumber,
        title: vals.title,
        description: vals.description || "",
        synopsis: vals.description || "",
        videoUrl: vals.videoUrl || "",
        hlsUrl: vals.videoUrl || "",
        thumbnailUrl: vals.thumbnailUrl || "",
        stillImageUrl: vals.thumbnailUrl || "",
        durationSeconds: durSecs || undefined,
        releaseDate: vals.releaseDate || undefined,
        accessType: (activeSeries?.monetization || activeSeries?.accessType) === "TVOD" ? "TVOD" : vals.accessType || "SVOD",
        ...((activeSeries?.monetization || activeSeries?.accessType) === "TVOD" ? { rentPrice: vals.rentPrice || 0, validityHours: vals.validityHours || 48 } : {}),
        isFreePreview: (activeSeries?.monetization || activeSeries?.accessType) !== "TVOD" && Boolean(vals.isFreePreview),
        status: vals.status || "PUBLISHED",
      };
      if (editingEp?.id) {
        await apiPut(`/admin/series/${activeSeries.id}/seasons/${sid}/episodes/${editingEp.id}`, payload);
        message.success("Episode updated");
      } else {
        await apiPost(`/admin/series/${activeSeries.id}/seasons/${sid}/episodes`, payload);
        message.success("Episode added");
      }
      setEpModalOpen(false);
      loadSeasonEpisodes(activeSeries.id, sid);
      void loadSeries();
    } catch (e: any) {
      message.error(e?.message || "Failed to save episode");
    } finally {
      setEpSaving(false);
    }
  };

  const handleDeleteEpisode = async (seasonId: number, epId: number) => {
    if (!activeSeries?.id) return;
    try {
      await apiDelete(`/admin/series/${activeSeries.id}/seasons/${seasonId}/episodes/${epId}`);
      message.success("Episode deleted");
      loadSeasonEpisodes(activeSeries.id, seasonId);
      void loadSeries();
    } catch (e: any) {
      message.error(e?.message || "Failed to delete episode");
    }
  };

  const filteredRows = search.trim()
    ? rows.filter((r) => String(r.title || "").toLowerCase().includes(search.trim().toLowerCase()))
    : rows;

  return (
    <Card
      title={<Title level={4} style={{ margin: 0 }}>Web Series, Seasons &amp; Episodes</Title>}
      extra={
        <Space wrap>
          <Input
            prefix={<SearchOutlined />}
            placeholder="Search series..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ width: 220 }}
            allowClear
          />
          <Button icon={<ReloadOutlined />} onClick={loadSeries} />
          <Button type="primary" danger icon={<PlusOutlined />} onClick={openCreateSeries}>
            Add Web Series
          </Button>
        </Space>
      }
    >
      <Table
        rowKey="id"
        loading={loading}
        dataSource={filteredRows}
        pagination={{ pageSize: 15 }}
        scroll={{ x: 760 }}
        locale={{ emptyText: "No web series yet — click 'Add Web Series' to create one" }}
        columns={[
          {
            title: "Poster",
            dataIndex: "posterUrl",
            width: 72,
            render: (v) =>
              v ? <Image src={v} width={48} height={64} style={{ objectFit: "cover", borderRadius: 4 }} /> : "-",
          },
          {
            title: "Series Title",
            dataIndex: "title",
            render: (v, r) => (
              <div>
                <strong>{v}</strong>
                <div style={{ fontSize: 12, opacity: 0.7 }}>
                  {r.originalLanguageCode || r.language || "N/A"}
                  {r.releaseYear ? ` • ${r.releaseYear}` : ""}
                  {r.ageRating ? ` • ${r.ageRating}` : ""}
                  {r.seasonCount != null ? ` • ${r.seasonCount} seasons · ${r.episodeCount || 0} episodes` : ""}
                </div>
              </div>
            ),
          },
          {
            title: "Access",
            dataIndex: "monetization",
            width: 110,
            render: (v, r) => (
              <Space direction="vertical" size={2}><Tag color={v === "TVOD" ? "gold" : v === "SVOD" ? "purple" : "green"}>{v || r.accessType || "SVOD"}</Tag>{(v || r.accessType) === "TVOD" && <Text>{Number(r.rentPrice || 0) === 0 ? "Episode-only rental" : `Series: ₹${r.rentPrice}`}</Text>}</Space>
            ),
          },
          {
            title: "Status",
            dataIndex: "status",
            width: 110,
            render: (v) => <Tag color={v === "PUBLISHED" ? "blue" : "default"}>{v || "DRAFT"}</Tag>,
          },
          {
            title: "Actions",
            width: 280,
            render: (_, r) => (
              <Space wrap>
                <Button
                  size="small"
                  type="primary"
                  icon={<PlaySquareOutlined />}
                  onClick={() => openSeasonsManager(r)}
                >
                  Episodes
                </Button>
                <Button
                  size="small"
                  icon={<EyeOutlined />}
                  title="View Details"
                  onClick={async () => {
                    setViewItem(r);
                    setViewOpen(true);
                    try {
                      const d = await apiGet<any>(`/admin/series/${r.id}`);
                      if (d) setViewItem({ ...r, ...d });
                    } catch {}
                  }}
                />
                <Button size="small" icon={<EditOutlined />} title="Edit Series" onClick={() => openEditSeries(r)} />
                <Popconfirm
                  title="Delete this series and its seasons?"
                  onConfirm={async () => {
                    await apiDelete(`/admin/series/${r.id}`);
                    message.success("Series deleted");
                    loadSeries();
                  }}
                >
                  <Button size="small" danger icon={<DeleteOutlined />} title="Delete" />
                </Popconfirm>
              </Space>
            ),
          },
        ]}
      />

      {/* 1. CREATE / EDIT WEB SERIES DRAWER */}
      <Drawer
        title={editing ? `Edit Web Series: ${editing.title}` : "Create New Web Series"}
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        width="min(680px, 100vw)"
        extra={
          <Space>
            <Button onClick={() => setDrawerOpen(false)}>Cancel</Button>
            <Button type="primary" loading={saving} disabled={seriesUploading || editLoading} onClick={() => form.submit()}>
              {editing ? "Save Changes" : "Create & Add Episodes"}
            </Button>
          </Space>
        }
      >
        <Form form={form} layout="vertical" onFinish={handleSaveSeries} disabled={editLoading}>
          <Form.Item name="title" label="Series Title" rules={[{ required: true, message: "Title is required" }]}>
            <Input size="large" placeholder="e.g. Mirzapur / Panchayat" />
          </Form.Item>

          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="language" label="Original Language" rules={[{ required: true, message: "Language is required" }]}>
                <Select
                  showSearch
                  allowClear
                  options={languages.map((l) => ({ value: l, label: l }))}
                  placeholder="Select language"
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="releaseDate" label="Release Date">
                <CalendarDatePicker placeholder="Select release date" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="categories" label="Categories" rules={[{ required: true, message: "Select at least one category" }]}>
                <Select mode="multiple" options={metadataOptions(categories, watchedCategories)} placeholder="Select categories" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="genres" label="Genres" rules={[{ required: true, message: "Select at least one genre" }]}>
                <Select mode="multiple" options={metadataOptions(genres, watchedGenres)} placeholder="Select genres" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="producer" label="Producer / Production House" rules={[{ required: true, message: "Producer is required" }]}>
                <Select allowClear showSearch options={metadataOptions(producers, watchedProducer)} placeholder="Select producer" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="ageRating" label="Maturity Age Rating">
                <Select
                  options={[
                    { value: "U", label: "U (All Ages)" },
                    { value: "UA_7+", label: "U/A 7+" },
                    { value: "UA_13+", label: "U/A 13+" },
                    { value: "UA_16+", label: "U/A 16+" },
                    { value: "A", label: "A 18+" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="monetization" label="Monetization" rules={[{ required: true }]} >
                <Select options={[{label: "Subscription (SVOD)",value:"SVOD"},{label:"Ads (AVOD)",value:"AVOD"},{label:"Rental (TVOD)",value:"TVOD"},{label:"Free",value:"FREE"}]} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="status" label="Status">
                <Select options={["PUBLISHED", "DRAFT", "SCHEDULED", "ARCHIVED"].map((v) => ({ label: v, value: v }))} />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item noStyle shouldUpdate={(prev, next) => prev.monetization !== next.monetization || prev.rentPrice !== next.rentPrice}>
            {({ getFieldValue }) => getFieldValue("monetization") === "TVOD" ? (
              <Card size="small" title="TVOD rental settings" style={{ marginBottom: 16 }}>
                <Row gutter={16}>
                  <Col xs={24} sm={12}>
                    <Form.Item name="rentPrice" label="Complete series price (₹)" rules={[{ required: true, type: "number", min: 0 }, { validator: (_, value) => value === 0 || value >= 1 ? Promise.resolve() : Promise.reject(new Error("Enter ₹0 or at least ₹1")) }]} extra="₹0 disables complete-series rentals; set prices on individual episodes.">
                      <InputNumber min={0} precision={2} style={{ width: "100%" }} />
                    </Form.Item>
                  </Col>
                  {Number(getFieldValue("rentPrice")) > 0 && <Col xs={24} sm={12}>
                    <Form.Item name="validityHours" label="Rental duration (hours)" rules={[{ required: true, type: "integer", min: 1, message: "Enter the number of hours." }]} extra="24 = 1 day; 48 = 2 days; 168 = 7 days.">
                      <InputNumber min={1} precision={0} style={{ width: "100%" }} placeholder="e.g. 48" />
                    </Form.Item>
                  </Col>}
                </Row>
              </Card>
            ) : null}
          </Form.Item>
          {watchedStatus === "SCHEDULED" && (
            <Row gutter={16}>
              <Col xs={24} md={12}>
                <Form.Item name="scheduledPublishAt" label="Publish Date & Time *" rules={[{ required: true, message: "Schedule time required" }]}>
                  <CalendarDateTimePicker placeholder="Pick publish date & time" />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item name="expiresAt" label="Auto-Expire / License End (Optional)">
                  <CalendarDateTimePicker placeholder="Pick expiry date & time" />
                </Form.Item>
              </Col>
            </Row>
          )}

          <Form.Item name="description" label="Synopsis / Description" rules={[{ required: true, message: "Description is required" }]}>
            <Input.TextArea rows={3} placeholder="Series storyline..." />
          </Form.Item>

          <Divider>Artwork &amp; Trailer (Bunny Storage / Bunny Stream / Google Drive)</Divider>

          <Form.Item name="posterUrl" label="Vertical Poster (2:3 Ratio)" rules={[{ required: true, message: "Poster is required" }]}>
            <MediaUpload type="image" folder="posters" onUploadingChange={mediaStatus("seriesPoster")} />
          </Form.Item>
          {watchedPoster && <Image src={watchedPoster} width={90} height={125} style={{ objectFit: "cover", borderRadius: 6, marginBottom: 12 }} />}

          <Form.Item name="bannerUrl" label="Landscape Banner (16:9 Ratio)" rules={[{ required: true, message: "Banner is required" }]}>
            <MediaUpload type="image" folder="banners" onUploadingChange={mediaStatus("seriesBanner")} />
          </Form.Item>
          {watchedBanner && <Image src={watchedBanner} width={220} height={124} style={{ objectFit: "cover", borderRadius: 6, marginBottom: 12 }} />}

          <Form.Item name="trailerUrl" label="Series Trailer (Bunny Stream / Drive)">
            <MediaUpload type="video" folder="trailers" onUploadingChange={mediaStatus("seriesTrailer")} />
          </Form.Item>
        </Form>
      </Drawer>

      {/* 2. SEASONS & EPISODES STUDIO DRAWER */}
      <Drawer
        title={
          <Space>
            <PlaySquareOutlined style={{ color: "#1677ff" }} />
            <span>Seasons &amp; Episodes — {activeSeries?.title || "Web Series"}</span>
          </Space>
        }
        open={episodesDrawerOpen}
        onClose={() => setEpisodesDrawerOpen(false)}
        width="min(900px, 100vw)"
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              const nextNum =
                seasons.length > 0 ? Math.max(...seasons.map((s: any) => Number(s.seasonNumber || 0))) + 1 : 1;
              seasonForm.resetFields();
              seasonForm.setFieldsValue({ seasonNumber: nextNum, title: `Season ${nextNum}` });
              setSeasonModalOpen(true);
            }}
          >
            Add Season
          </Button>
        }
      >
        <Spin spinning={seasonsLoading}>
          {seasons.length === 0 ? (
            <Empty description="No seasons yet. Click 'Add Season' to create Season 1 and start adding episodes." />
          ) : (
            <Tabs
              activeKey={activeSeasonId}
              onChange={(key) => {
                setActiveSeasonId(key);
                if (activeSeries?.id) loadSeasonEpisodes(activeSeries.id, Number(key));
              }}
              items={seasons.map((season: any) => {
                const eps = episodesMap[season.id] || [];
                return {
                  key: String(season.id),
                  label: `S${season.seasonNumber}: ${season.title || `Season ${season.seasonNumber}`}${episodesMap[season.id] ? ` (${eps.length})` : ""}`,
                  children: (
                    <div>
                      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12, flexWrap: "wrap", gap: 8 }}>
                        <Space>
                          <Tag color="blue">Season {season.seasonNumber}</Tag>
                          {season.releaseDate && <Text type="secondary">Release: {String(season.releaseDate).slice(0, 10)}</Text>}
                        </Space>
                        <Space>
                          <Button type="primary" icon={<PlusOutlined />} onClick={() => openAddEpisode(season.id)}>
                            Add Episode
                          </Button>
                          <Popconfirm title="Delete this season and all its episodes?" onConfirm={() => handleDeleteSeason(season.id)}>
                            <Button danger icon={<DeleteOutlined />}>Delete Season</Button>
                          </Popconfirm>
                        </Space>
                      </div>

                      {episodeLoadErrors[season.id] && <Space wrap style={{ marginBottom: 12 }}><Text type="danger">{episodeLoadErrors[season.id]}</Text><Button onClick={() => loadSeasonEpisodes(activeSeries.id, season.id)}>Retry</Button></Space>}
                      <Table
                        scroll={{ x: 680 }}
                        rowKey="id"
                        loading={episodesLoading}
                        dataSource={eps}
                        size="small"
                        pagination={false}
                        locale={{ emptyText: "No episodes in this season yet — click 'Add Episode'" }}
                        columns={[
                          {
                            title: "Ep #",
                            dataIndex: "episodeNumber",
                            width: 65,
                            render: (v) => <Tag color="geekblue">E{v}</Tag>,
                          },
                          {
                            title: "Still",
                            width: 84,
                            render: (_, ep) => {
                              const img = ep.thumbnailUrl || ep.stillImageUrl;
                              return img ? (
                                <Image src={img} width={68} height={40} style={{ objectFit: "cover", borderRadius: 4 }} />
                              ) : (
                                "-"
                              );
                            },
                          },
                          {
                            title: "Episode",
                            dataIndex: "title",
                            render: (v, ep) => (
                              <div>
                                <strong>{v}</strong>
                                <div style={{ fontSize: 11, opacity: 0.7 }}>
                                  {ep.videoUrl ? (
                                    <Tag color="green" icon={<VideoCameraOutlined />}>Video Linked</Tag>
                                  ) : (
                                    <Tag color="orange">No Video</Tag>
                                  )}
                                  {ep.isFreePreview && <Tag color="cyan">Free Preview</Tag>}
                                  {(activeSeries?.monetization || activeSeries?.accessType) === "TVOD" && <Tag color="gold">{Number(ep.rentPrice) > 0 ? `₹${ep.rentPrice} / ${ep.validityHours}h` : "Series rental"}</Tag>}
                                </div>
                              </div>
                            ),
                          },
                          {
                            title: "Duration",
                            width: 95,
                            render: (_, ep) =>
                              secondsToHMS(ep.durationSeconds || (ep.durationMinutes ? ep.durationMinutes * 60 : 0)) || "-",
                          },
                          {
                            title: "Status",
                            dataIndex: "status",
                            width: 100,
                            render: (v) => <Tag color={v === "PUBLISHED" ? "blue" : "default"}>{v || "PUBLISHED"}</Tag>,
                          },
                          {
                            title: "Actions",
                            width: 110,
                            render: (_, ep) => (
                              <Space>
                                <Button size="small" icon={<EditOutlined />} onClick={() => openEditEpisode(ep)} />
                                <Popconfirm
                                  title="Delete episode?"
                                  onConfirm={() => handleDeleteEpisode(season.id, ep.id)}
                                >
                                  <Button size="small" danger icon={<DeleteOutlined />} />
                                </Popconfirm>
                              </Space>
                            ),
                          },
                        ]}
                      />
                    </div>
                  ),
                };
              })}
            />
          )}
        </Spin>
      </Drawer>

      {/* 3. ADD SEASON MODAL */}
      <Modal
        title="Add New Season"
        open={seasonModalOpen}
        onCancel={() => setSeasonModalOpen(false)}
        onOk={() => seasonForm.submit()}
        confirmLoading={seasonSaving}
        okButtonProps={{ disabled: seasonUploading }}
      >
        <Form form={seasonForm} layout="vertical" onFinish={handleCreateSeason}>
          <Row gutter={12}>
            <Col xs={24} sm={8}>
              <Form.Item name="seasonNumber" label="Season #" rules={[{ required: true }]}>
                <InputNumber min={1} style={{ width: "100%" }} />
              </Form.Item>
            </Col>
            <Col span={16}>
              <Form.Item name="title" label="Season Title" rules={[{ required: true }]}>
                <Input placeholder="e.g. Season 1" />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item name="releaseDate" label="Release Date">
            <CalendarDatePicker placeholder="Select season release date" />
          </Form.Item>
          <Form.Item name="description" label="Synopsis">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item name="posterUrl" label="Season Poster (Optional)">
            <MediaUpload type="image" folder="posters" onUploadingChange={mediaStatus("seasonPoster")} />
          </Form.Item>
        </Form>
      </Modal>

      {/* 4. ADD / EDIT EPISODE MODAL */}
      <Modal
        title={editingEp ? `Edit Episode E${editingEp.episodeNumber}` : "Add New Episode"}
        open={epModalOpen}
        onCancel={() => setEpModalOpen(false)}
        onOk={() => epForm.submit()}
        confirmLoading={epSaving}
        okButtonProps={{ disabled: episodeUploading }}
        width="min(640px, 100vw)"
      >
        <Form form={epForm} layout="vertical" onFinish={handleSaveEpisode}>
          <Row gutter={12}>
            <Col span={6}>
              <Form.Item name="episodeNumber" label="Episode #" rules={[{ required: true }]}>
                <InputNumber min={1} style={{ width: "100%" }} />
              </Form.Item>
            </Col>
            <Col span={18}>
              <Form.Item name="title" label="Episode Title" rules={[{ required: true }]}>
                <Input placeholder="e.g. Pilot / The Beginning" />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item
            name="videoUrl"
            label="Episode Video (Upload to Bunny Stream, Google Drive, or HLS URL)"
            rules={[{ required: true, message: "Upload or link the episode video" }]}
          >
            <MediaUpload type="video" folder="episodes" onUploadingChange={mediaStatus("episodeVideo")} placeholder="Upload video, import from Drive, or paste .m3u8 URL" />
          </Form.Item>

          <Form.Item name="thumbnailUrl" label="Episode Thumbnail / Still (16:9 Image)" rules={[{ required: true, message: "Thumbnail is required" }]}>
            <MediaUpload type="image" folder="posters" onUploadingChange={mediaStatus("episodeThumbnail")} />
          </Form.Item>

          <Row gutter={12}>
            <Col xs={24} sm={8}>
              <Form.Item name="durationTime" label="Duration (HH:MM:SS)" rules={[{ required: true, message: "Duration is required" }]}>
                <TimerPicker placeholder="00:42:00" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={8}>
              <Form.Item name="releaseDate" label="Release Date" rules={[{ required: true, message: "Release date is required" }]}>
                <CalendarDatePicker placeholder="Select date" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={8}>
              <Form.Item name="status" label="Status">
                <Select options={["PUBLISHED", "DRAFT"].map((v) => ({ value: v, label: v }))} />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={12}>
            <Col xs={24} sm={12}>
              <Form.Item name="accessType" label="Access" rules={[{ required: true, message: "Access type is required" }]}>
                <Select disabled={(activeSeries?.monetization || activeSeries?.accessType) === "TVOD"} options={["SVOD", "AVOD", "FREE", "TVOD"].map((v) => ({ value: v, label: v }))} />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item name="isFreePreview" label="Free Preview Episode (Watch without subscription)" valuePropName="checked">
                <Switch disabled={(activeSeries?.monetization || activeSeries?.accessType) === "TVOD"} />
              </Form.Item>
            </Col>
          </Row>

          {(activeSeries?.monetization || activeSeries?.accessType) === "TVOD" && (
            <Row gutter={12}>
              <Col xs={24} sm={12}>
                <Form.Item name="rentPrice" label="Individual episode price (₹)" extra="0 = not sold individually. Requires an existing or available complete-series rental." rules={[{ type: "number", min: 0 }, { validator: (_, value) => value == null || value === 0 || value >= 1 ? Promise.resolve() : Promise.reject(new Error("Minimum episode price is ₹1")) }]}>
                  <InputNumber min={0} precision={2} style={{ width: "100%" }} />
                </Form.Item>
              </Col>
              <Col xs={24} sm={12}>
                <Form.Item name="validityHours" label="Episode rental validity (hours)" rules={[{ required: true, type: "number", min: 1 }]}>
                  <InputNumber min={1} precision={0} style={{ width: "100%" }} />
                </Form.Item>
              </Col>
            </Row>
          )}
          <Form.Item name="description" label="Episode Synopsis" rules={[{ required: true, message: "Episode synopsis is required" }]}>
            <Input.TextArea rows={2} placeholder="Short episode summary..." />
          </Form.Item>
        </Form>
      </Modal>

      {/* 5. VIEW SERIES DETAILS DRAWER */}
      <Drawer
        title={viewItem?.title || "Series Details"}
        open={viewOpen}
        onClose={() => setViewOpen(false)}
        width="min(600px, 100vw)"
        extra={
          viewItem?.id && (
            <Button
              type="primary"
              icon={<PlaySquareOutlined />}
              onClick={() => {
                setViewOpen(false);
                openSeasonsManager(viewItem);
              }}
            >
              Manage Seasons &amp; Episodes
            </Button>
          )
        }
      >
        {viewItem && (
          <div>
            <Space align="start" size={14} style={{ marginBottom: 16 }}>
              {viewItem.posterUrl && <Image src={viewItem.posterUrl} width={100} height={140} style={{ objectFit: "cover", borderRadius: 6 }} />}
              {(viewItem.landscapeImageUrl || viewItem.bannerImageUrl || viewItem.backdropUrl || viewItem.bannerUrl || viewItem.landscapeUrl) && (
                <Image
                  src={viewItem.landscapeImageUrl || viewItem.bannerImageUrl || viewItem.backdropUrl || viewItem.bannerUrl || viewItem.landscapeUrl}
                  width={240}
                  height={140}
                  style={{ objectFit: "cover", borderRadius: 6 }}
                />
              )}
            </Space>
            <Descriptions bordered size="small" column={{ xs: 1, sm: 2 }}>
              <Descriptions.Item label="ID">{viewItem.id}</Descriptions.Item>
              <Descriptions.Item label="Status"><Tag color="blue">{viewItem.status || "DRAFT"}</Tag></Descriptions.Item>
              <Descriptions.Item label="Language">{viewItem.originalLanguage || viewItem.language || "-"}</Descriptions.Item>
              <Descriptions.Item label="Access"><Tag color="purple">{viewItem.monetization || "SVOD"}</Tag></Descriptions.Item>
              {(viewItem.monetization || viewItem.accessType) === "TVOD" && <Descriptions.Item label="Complete series rental">{Number(viewItem.rentPrice || 0) === 0 ? "Episode-only rental" : `₹${viewItem.rentPrice} / ${viewItem.validityHours || "?"}h`}</Descriptions.Item>}
              <Descriptions.Item label="Age Rating">{viewItem.ageRating || "-"}</Descriptions.Item>
              <Descriptions.Item label="Release Date">{viewItem.releaseDate ? String(viewItem.releaseDate).slice(0, 10) : "-"}</Descriptions.Item>
              <Descriptions.Item label="Producer" span={{ xs: 1, sm: 2 }}>{viewItem.producer || viewItem.productionHouse || viewItem.productionName || "-"}</Descriptions.Item>
              <Descriptions.Item label="Categories">{metadataNames(viewItem.categories).join(", ") || "-"}</Descriptions.Item>
              <Descriptions.Item label="Genres">{metadataNames(viewItem.genres).join(", ") || "-"}</Descriptions.Item>
            </Descriptions>
            {viewItem.description && (
              <>
                <Divider style={{ margin: "12px 0" }} />
                <Typography.Paragraph>{viewItem.description}</Typography.Paragraph>
              </>
            )}
          </div>
        )}
      </Drawer>
    </Card>
  );
};
