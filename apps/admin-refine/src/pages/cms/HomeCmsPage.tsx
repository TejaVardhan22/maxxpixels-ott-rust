import React, { useEffect, useState } from "react";
import {
  Card,
  Table,
  Button,
  Tag,
  Space,
  Modal,
  Form,
  Input,
  Select,
  Switch,
  InputNumber,
  Popconfirm,
  Typography,
  Row,
  Col,
  Statistic,
  Tabs,
  List,
  Alert,
  message,
} from "antd";
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ReloadOutlined,
  ArrowUpOutlined,
  ArrowDownOutlined,
  AppstoreAddOutlined,
} from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiDelete, extractArray } from "../../providers/api";

const { Title } = Typography;

type CatalogOption = { value: string; label: string };
type Portal = "KANNADA" | "ALL_INDIAN" | "SHARED";
const portalOptions = [
  { value: "KANNADA", label: "Kannada" },
  { value: "ALL_INDIAN", label: "All Indian Languages (except Kannada)" },
  { value: "SHARED", label: "Shared — both portals" },
];
const portalOf = (row: any): Portal => {
  const scope = row?.portalScope ?? row?.portal_scope;
  if (scope === "KANNADA" || scope === "ALL_INDIAN" || scope === "SHARED") return scope;
  const slug = String(row?.slug ?? "");
  if (/^(cms-kannada-|continue-watching-kannada)/.test(slug)) return "KANNADA";
  if (/^(cms-all-indian-|continue-watching-all-indian-languages)/.test(slug)) return "ALL_INDIAN";
  return "SHARED";
};
const isKannada = (code: string) => ["kn", "kan", "kannada"].includes(code.toLowerCase());
const isDynamic = (row: any) => ["CONTINUE_WATCHING", "LIVE_TV"].includes(String(row?.sectionType ?? row?.section_type ?? row?.type ?? "").toUpperCase());

export const HomeCmsPage: React.FC = () => {
  const [sections, setSections] = useState<any[]>([]);
  const [portal, setPortal] = useState<Portal>("KANNADA");
  const visibleSections = sections.filter(row => portalOf(row) === portal);
  const [saving, setSaving] = useState(false);
  const [attached, setAttached] = useState<any[]>([]);
  const [itemsLoading, setItemsLoading] = useState(false);
  const [itemsError, setItemsError] = useState(false);
  const [loading, setLoading] = useState(false);
  const [mutatingId, setMutatingId] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [form] = Form.useForm();

  const [itemModal, setItemModal] = useState<{ open: boolean; section?: any }>({ open: false });
  const [languages, setLanguages] = useState<CatalogOption[]>([]);
  const [contentTypes, setContentTypes] = useState<CatalogOption[]>([]);
  const [language, setLanguage] = useState<string>();
  const [contentType, setContentType] = useState<string>();
  const [titleQuery, setTitleQuery] = useState("");
  const [catalog, setCatalog] = useState<CatalogOption[]>([]);
  const [catalogLoading, setCatalogLoading] = useState(false);
  const [catalogError, setCatalogError] = useState(false);
  const [selectedTitle, setSelectedTitle] = useState<CatalogOption>();
  const [attaching, setAttaching] = useState(false);

  const loadSections = async () => {
    setLoading(true);
    try {
      const res = await apiGet("/admin/cms/sections");
      const list = extractArray(res).sort((a: any, b: any) => (a.displayOrder ?? 0) - (b.displayOrder ?? 0));
      setSections(list);
    } catch (e: any) {
      message.error(e.message || "Failed to load Home CMS sections");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadSections();
  }, []);

  useEffect(() => {
    if (!itemModal.open) return;
    let active = true;

    apiGet("/admin/languages").then((response) => {
      if (!active) return;
      setLanguages(extractArray(response)
        .map((row) => ({ value: String(row.code || "").trim(), label: row.name || row.code }))
        .filter((option) => option.value));
    }).catch(() => { if (active) message.error("Failed to load languages"); });

    apiGet("/admin/content-types").then((response) => {
      if (!active) return;
      setContentTypes(extractArray(response)
        .map((row) => ({
          value: String(row.slug || row.code || row.title || row.name || "").trim().toUpperCase().replace(/[\s-]+/g, "_"),
          label: row.title || row.name || row.slug || row.code,
        }))
        .filter((option) => option.value));
    }).catch(() => { if (active) message.error("Failed to load content types"); });

    return () => { active = false; };
  }, [itemModal.open]);

  const loadItems = async (sectionId: string | number) => {
    setItemsLoading(true);
    setItemsError(false);
    try {
      setAttached(extractArray(await apiGet(`/admin/cms/sections/${sectionId}/items`)));
    } catch (e: any) {
      setItemsError(true);
      message.error(e.message || "Failed to load attached titles");
    } finally { setItemsLoading(false); }
  };

  useEffect(() => {
    if (!itemModal.open) return;
    let active = true;
    const filters = new URLSearchParams({ size: "100", status: "PUBLISHED" });
    const scope = portalOf(itemModal.section);
    if (scope === "KANNADA") filters.set("language", "kannada");
    else if (language) filters.set("language", language);
    else if (scope === "ALL_INDIAN") filters.set("language", "non-kannada");
    if (contentType) filters.set("contentType", contentType);
    if (titleQuery.trim()) filters.set("q", titleQuery.trim());

    setCatalog([]);
    setCatalogError(false);
    setCatalogLoading(true);
    const timer = window.setTimeout(async () => {
      try {
        const response = await apiGet(`/admin/movies?${filters}`);
        if (!active) return;
        setCatalog(extractArray(response).filter(row => {
          const code = String(row.originalLanguageCode ?? row.original_language_code ?? "").trim();
          return String(row.status ?? "").toUpperCase() === "PUBLISHED"
            && (scope === "SHARED" || (scope === "KANNADA" ? isKannada(code) : Boolean(code) && !isKannada(code)));
        }).map((row) => ({
          value: String(row.id),
          label: [row.title, row.contentType || row.type || "MOVIE", row.originalLanguage].filter(Boolean).join(" · "),
        })));
      } catch {
        if (active) setCatalogError(true);
      } finally {
        if (active) setCatalogLoading(false);
      }
    }, titleQuery ? 250 : 0);

    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [itemModal.open, itemModal.section, language, contentType, titleQuery]);

  const openModal = (rec?: any, preset?: { title: string; sectionType: string; layout: string }) => {
    setEditing(rec || null);
    form.resetFields();
    if (rec) {
      form.setFieldsValue({ ...rec, portalScope: portalOf(rec), active: rec.active !== false && rec.isActive !== false });
    } else if (preset) {
      form.setFieldsValue({
        ...preset,
        targetAudience: "ALL",
        portalScope: portal,
        displayOrder: Math.max(0, ...visibleSections.map(s => Number(s.displayOrder ?? 0))) + 1,
        active: true,
      });
    } else {
      form.setFieldsValue({
        sectionType: "TRENDING_RAIL",
        layout: "PORTRAIT",
        targetAudience: "ALL",
        portalScope: portal,
        displayOrder: Math.max(0, ...visibleSections.map(s => Number(s.displayOrder ?? 0))) + 1,
        active: true,
      });
    }
    setModalOpen(true);
  };

  const saveSection = async () => {
    if (saving) return;
    setSaving(true);
    try {
      const values = await form.validateFields();
      const destination = values.portalScope as Portal;
      if (editing?.id) {
        if (destination === portalOf(editing)) delete values.portalScope;
        await apiPut(`/admin/cms/sections/${editing.id}`, values);
        message.success("Home row updated");
      } else {
        await apiPost("/admin/cms/sections", values);
        message.success("Home row created");
      }
      setModalOpen(false);
      setPortal(destination);
      await loadSections();
    } catch (e: any) {
      if (e?.errorFields) return;
      message.error(e.message || "Failed to save home row");
    } finally { setSaving(false); }
  };

  const toggleActive = async (rec: any, active: boolean) => {
    if (mutatingId !== null) return;
    setMutatingId(String(rec.id));
    try {
      await apiPut(`/admin/cms/sections/${rec.id}`, { active });
      setSections(rows => rows.map(row => row.id === rec.id ? { ...row, active, isActive: active, is_active: active } : row));
      message.success(active ? "Home row activated" : "Home row hidden");
      await loadSections();
    } catch (e: any) {
      message.error(e.message || "Failed to toggle row");
    } finally {
      setMutatingId(null);
    }
  };

  const moveRow = async (index: number, delta: number) => {
    const target = index + delta;
    if (mutatingId !== null || target < 0 || target >= visibleSections.length) return;
    const copy = [...visibleSections];
    const [moved] = copy.splice(index, 1);
    copy.splice(target, 0, moved);
    setMutatingId(String(moved.id));
    try {
      // Reorder only this portal, without modifying the other portal's rows.
      await apiPut("/admin/cms/sections/reorder", { ids: copy.map(s => s.id) });
      message.success("Row order saved");
    } catch (e: any) {
      message.error(e.message || "Failed to reorder");
    } finally {
      await loadSections();
      setMutatingId(null);
    }
  };

  const deleteSection = async (id: string | number) => {
    if (mutatingId !== null) return;
    setMutatingId(String(id));
    try {
      await apiDelete(`/admin/cms/sections/${id}`);
      setSections(rows => rows.filter(row => String(row.id) !== String(id)));
      message.success("Home row deleted");
      await loadSections();
    } catch (e: any) {
      message.error(e.message || "Failed to delete row");
    } finally {
      setMutatingId(null);
    }
  };

  const openAttachModal = (section: any) => {
    setLanguage(portalOf(section) === "KANNADA" ? "kn" : undefined);
    setAttached([]);
    setContentType(undefined);
    setTitleQuery("");
    setSelectedTitle(undefined);
    setItemModal({ open: true, section });
    void loadItems(section.id);
  };

  const attachItem = async () => {
    if (!itemModal.section?.id || !selectedTitle || attaching) return;
    setAttaching(true);
    try {
      await apiPost(`/admin/cms/sections/${itemModal.section.id}/items`, { contentId: selectedTitle.value });
      message.success("Title attached to home row");
      setSelectedTitle(undefined);
      await loadItems(itemModal.section.id);
      await loadSections();
    } catch (e: any) {
      message.error(e.message || "Failed to attach item");
    } finally {
      setAttaching(false);
    }
  };

  const removeItem = async (id: string | number) => {
    if (attaching || !itemModal.section?.id) return;
    setAttaching(true);
    try {
      await apiDelete(`/admin/cms/sections/${itemModal.section.id}/items/${id}`);
      await loadItems(itemModal.section.id);
      await loadSections();
      message.success("Title removed from rail");
    } catch (e: any) { message.error(e.message || "Failed to remove title"); }
    finally { setAttaching(false); }
  };

  const activeCount = visibleSections.filter((s) => s.active !== false && s.isActive !== false).length;

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0 }}>Home Screen CMS — Layout Manager</Title>
        <Space>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => openModal()}>
            New Home Row
          </Button>
          <Button icon={<ReloadOutlined />} onClick={loadSections}>
            Refresh
          </Button>
        </Space>
      </div>

      <Tabs activeKey={portal} onChange={key => setPortal(key as Portal)} items={portalOptions.map(option => ({ key: option.value, label: `${option.label} (${sections.filter(row => portalOf(row) === option.value).length})` }))} />
      {portal === "SHARED" && <Alert style={{ marginBottom: 16 }} type="info" showIcon message="Shared rails appear in both portals, with titles filtered by language. Existing unassigned rails are kept here." />}
      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}><Card><Statistic title="Total Home Rows" value={visibleSections.length} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="Active Rails" value={activeCount} valueStyle={{ color: "#52c41a" }} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="Hero Banners" value={visibleSections.filter((s) => s.sectionType === "HERO_BANNER").length} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="Attached Titles" value={visibleSections.reduce((acc, s) => acc + (s.itemCount || s.items?.length || 0), 0)} /></Card></Col>
      </Row>

      <Card size="small" style={{ marginBottom: 16 }}>
        <Space wrap>
          <span style={{ opacity: 0.7 }}>Quick Add Row:</span>
          <Button size="small" onClick={() => openModal(undefined, { title: "Hero Spotlight", sectionType: "HERO_BANNER", layout: "BANNER" })}>+ Hero Banner</Button>
          <Button size="small" onClick={() => openModal(undefined, { title: "Trending Now", sectionType: "TRENDING_RAIL", layout: "PORTRAIT" })}>+ Trending Row</Button>
          <Button size="small" onClick={() => openModal(undefined, { title: "Top 10 in India", sectionType: "TOP_10", layout: "PORTRAIT" })}>+ Top 10 Ranked</Button>
          <Button size="small" onClick={() => openModal(undefined, { title: "Featured Genre", sectionType: "GENRE_TRAY", layout: "LANDSCAPE" })}>+ Genre Row</Button>
          <Button size="small" onClick={() => openModal(undefined, { title: "Continue Watching", sectionType: "CONTINUE_WATCHING", layout: "LANDSCAPE" })}>+ Continue Watching</Button>
          {["Movies", "Short Films", "Micro Dramas", "Web Series", "Music Albums", "Podcasts", "AI Cinema"].map(title => (
            <Button key={title} size="small" onClick={() => openModal(undefined, {
              title: `${portal === "KANNADA" ? "Kannada " : portal === "ALL_INDIAN" ? "All Indian " : ""}${title}`,
              sectionType: "CURATED",
              layout: title === "Music Albums" || title === "Podcasts" ? "SQUARE" : "PORTRAIT",
            })}>+ {title}</Button>
          ))}
        </Space>
      </Card>

      <Card>
        <Table
          rowKey={(r) => String(r.id)}
          loading={loading}
          dataSource={visibleSections}
          pagination={false}
          columns={[
            {
              title: "Order",
              width: 110,
              render: (_: any, __: any, index: number) => (
                <Space size={4}>
                  <Button size="small" icon={<ArrowUpOutlined />} disabled={mutatingId !== null || index === 0} onClick={() => moveRow(index, -1)} />
                  <Button size="small" icon={<ArrowDownOutlined />} disabled={mutatingId !== null || index === visibleSections.length - 1} onClick={() => moveRow(index, 1)} />
                </Space>
              ),
            },
            { title: "Row Title", dataIndex: "title", render: (v) => <strong>{v}</strong> },
            { title: "Type", dataIndex: "sectionType", render: (v) => <Tag color="blue">{v || "RAIL"}</Tag> },
            { title: "Layout", dataIndex: "layout", render: (v) => <Tag>{v || "PORTRAIT"}</Tag> },
            { title: "Audience", dataIndex: "targetAudience", render: (v) => <Tag color="purple">{v || "ALL"}</Tag> },
            { title: "Items", render: (_: any, r: any) => r.itemCount ?? r.items?.length ?? 0, width: 80 },
            {
              title: "Active",
              width: 90,
              render: (_: any, r: any) => (
                <Switch
                  checked={r.active !== false && r.isActive !== false}
                  loading={mutatingId === String(r.id)}
                  disabled={mutatingId !== null}
                  onChange={(val) => toggleActive(r, val)}
                />
              ),
            },
            {
              title: "Actions",
              width: 150,
              render: (_: any, r: any) => (
                <Space>
                  <Button size="small" icon={<AppstoreAddOutlined />} title={isDynamic(r) ? "This row is populated automatically" : "Manage attached titles"} disabled={isDynamic(r)} onClick={() => openAttachModal(r)} />
                  <Button size="small" icon={<EditOutlined />} onClick={() => openModal(r)} />
                  <Popconfirm title="Delete home row?" description="Attached titles will remain in the catalog." onConfirm={() => deleteSection(r.id)} disabled={mutatingId !== null}>
                    <Button size="small" danger icon={<DeleteOutlined />} disabled={mutatingId !== null} />
                  </Popconfirm>
                </Space>
              ),
            },
          ]}
        />
      </Card>

      <Modal
        title={editing ? "Edit Home Row" : "Create Home Row"}
        open={modalOpen}
        confirmLoading={saving}
        onOk={saveSection}
        onCancel={() => setModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="portalScope" label="Portal" extra={editing ? "Remove any incompatible titles before moving this rail to another portal." : undefined} rules={[{ required: true }]}>
            <Select options={portalOptions} />
          </Form.Item>
          <Form.Item name="title" label="Row Title" rules={[{ required: true }]}>
            <Input placeholder="Trending Movies in India" />
          </Form.Item>
          <Form.Item name="sectionType" label="Row Type" rules={[{ required: true }]}>
            <Select
              options={[
                { value: "HERO_BANNER", label: "Hero Banner" },
                { value: "CURATED", label: "Curated Content Rail" },
                { value: "TRENDING_RAIL", label: "Trending Row" },
                { value: "TOP_10", label: "Top 10 Ranked" },
                { value: "GENRE_TRAY", label: "Genre / Category Row" },
                { value: "LIVE_TV", label: "Live TV (mobile)" },
                { value: "CONTINUE_WATCHING", label: "Continue Watching" },
              ]}
            />
          </Form.Item>
          <Form.Item name="layout" label="Card Aspect Ratio" rules={[{ required: true }]}>
            <Select
              options={[
                { value: "PORTRAIT", label: "Portrait Poster (3:4)" },
                { value: "LANDSCAPE", label: "Landscape Card (16:9)" },
                { value: "BANNER", label: "Full-Width Hero Banner" },
                { value: "SQUARE", label: "Square Tile (1:1)" },
              ]}
            />
          </Form.Item>
          <Form.Item name="targetAudience" label="Target Audience">
            <Select
              options={[
                { value: "ALL", label: "All Viewers" },
                { value: "SUBSCRIBERS_ONLY", label: "Paid Subscribers Only" },
                { value: "FREE_TIER", label: "Free / Guest Users Only" },
              ]}
            />
          </Form.Item>
          <Space size="large">
            <Form.Item name="displayOrder" label="Display Order">
              <InputNumber min={0} />
            </Form.Item>
            <Form.Item name="active" label="Active" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>

      <Modal
        title={`Manage Titles — ${itemModal.section?.title || ""}`}
        open={itemModal.open}
        okText="Attach Title"
        okButtonProps={{ disabled: !selectedTitle }}
        confirmLoading={attaching}
        onOk={attachItem}
        onCancel={() => { if (!attaching) setItemModal({ open: false }); }}
      >
        <List size="small" loading={itemsLoading} dataSource={attached} locale={{ emptyText: itemsError ? "Unable to load attached titles" : "No titles attached" }} renderItem={(item: any) => (
          <List.Item actions={[<Popconfirm key="remove" title="Remove title from this rail?" onConfirm={() => removeItem(item.id)}><Button size="small" danger disabled={attaching} icon={<DeleteOutlined />} /></Popconfirm>]}>
            <List.Item.Meta title={item.title || `Content #${item.contentId ?? item.content_id}`} description={[item.originalLanguageCode ?? item.original_language_code, item.status].filter(Boolean).join(" · ")} />
          </List.Item>
        )} />
        <Form layout="vertical" disabled={attaching} style={{ marginTop: 16 }}>
          <Row gutter={12}>
            <Col xs={24} sm={12}>
              <Form.Item label="Language" htmlFor="rail-title-language">
                <Select
                  id="rail-title-language"
                  allowClear={portalOf(itemModal.section) !== "KANNADA"}
                  disabled={portalOf(itemModal.section) === "KANNADA"}
                  showSearch={{ optionFilterProp: "label" }}
                  placeholder={portalOf(itemModal.section) === "ALL_INDIAN" ? "All except Kannada" : "All languages"}
                  value={language}
                  options={languages.filter(option => portalOf(itemModal.section) === "KANNADA" ? isKannada(option.value) : portalOf(itemModal.section) === "ALL_INDIAN" ? !isKannada(option.value) : true)}
                  onChange={(value) => { setLanguage(value); setSelectedTitle(undefined); }}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item label="Content Type" htmlFor="rail-title-type">
                <Select
                  id="rail-title-type"
                  allowClear
                  showSearch={{ optionFilterProp: "label" }}
                  placeholder="All content types"
                  value={contentType}
                  options={contentTypes}
                  onChange={(value) => { setContentType(value); setSelectedTitle(undefined); }}
                />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item label="Title" htmlFor="rail-title">
            <Select
              id="rail-title"
              labelInValue
              showSearch={{ searchValue: titleQuery, onSearch: setTitleQuery, filterOption: false }}
              placeholder="Search by title"
              loading={catalogLoading}
              notFoundContent={catalogLoading ? "Loading titles…" : catalogError ? "Could not load titles" : "No matching titles"}
              value={selectedTitle}
              onChange={setSelectedTitle}
              options={catalog.filter(option => !attached.some(item => String(item.contentId ?? item.content_id) === option.value))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default HomeCmsPage;
