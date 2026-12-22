import React, { useEffect, useState } from "react";
import { openGoogleDriveSignIn } from "../../providers/googleDrive";
import { useNavigate, useParams } from "react-router";
import { isSeriesContent, isSeriesType } from "../../providers/contentKind";
import {
  Alert,
  Card,
  Form,
  Input,
  InputNumber,
  Select,
  Button,
  Space,
  Row,
  Col,
  Radio,
  Tag,
  Progress,
  Modal,
  Typography,
  Divider,
  message,
} from "antd";
import {
  ArrowLeftOutlined,
  SaveOutlined,
  CloudUploadOutlined,
  ClockCircleOutlined,
  FileTextOutlined,
  PlusOutlined,
  DeleteOutlined,
  PlayCircleOutlined,
  CloudSyncOutlined,
  KeyOutlined,
  FolderOpenOutlined,
  ThunderboltOutlined,
  CheckCircleOutlined,
  UserAddOutlined,
} from "@ant-design/icons";
import { apiGet, apiPost, apiPut, apiRequest, apiUpload, authHeaders, extractArray, getAdminContentDetails } from "../../providers/api";
import { MediaUpload } from "../../components/MediaUpload";
import { CalendarDatePicker, CalendarDateTimePicker, TimerPicker } from "../../components/DateTimePickers";

const { Title, Text } = Typography;

const CONTENT_WARNINGS = [
  "Violence",
  "Strong Language",
  "Substance Use",
  "Smoking",
  "Flashing Lights",
  "Sexual Content",
  "Mild Themes",
  "Horror / Fear",
];

const QUALITY_BADGES = [
  "4K UHD",
  "Full HD 1080p",
  "HD 720p",
  "HDR10",
  "Dolby Vision",
  "Dolby Atmos",
  "5.1 Surround",
];

function parseDurationToSeconds(raw: string): number {
  if (!raw) return 0;
  const s = raw.trim();
  if (/^\d+$/.test(s)) return Number(s) * 60;
  if (s.includes(":")) {
    const parts = s.split(":").map((p) => Number(p) || 0);
    if (parts.length === 3) return parts[0] * 3600 + parts[1] * 60 + parts[2];
    if (parts.length === 2) return parts[0] * 60 + parts[1];
  }
  let total = 0;
  const h = s.match(/(\d+)\s*h/i);
  const m = s.match(/(\d+)\s*m/i);
  const sec = s.match(/(\d+)\s*s/i);
  if (h) total += Number(h[1]) * 3600;
  if (m) total += Number(m[1]) * 60;
  if (sec) total += Number(sec[1]);
  return total;
}

function formatDurationSummary(raw: string): string {
  const secs = parseDurationToSeconds(raw);
  if (!secs) return "0m";
  const h = Math.floor(secs / 3600);
  const m = Math.floor((secs % 3600) / 60);
  const s = secs % 60;
  return `${h ? `${h}h ` : ""}${m}m${s ? ` ${s}s` : ""} (${Math.round(secs / 60)} mins)`;
}

// Ensure values exist in a string[] list, adding any missing ones
function ensureInList(list: string[], ...values: (string | undefined)[]): string[] {
  let result = list;
  for (const v of values) {
    if (v && !result.includes(v)) {
      result = [...result, v];
    }
  }
  return result;
}

export const MovieFormPage: React.FC = () => {
  const { id } = useParams<{ id?: string }>();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const [form] = Form.useForm();

  const [loading, setLoading] = useState(isEdit);
  const [loadedId, setLoadedId] = useState<string>();
  const [loadError, setLoadError] = useState("");
  const [loadAttempt, setLoadAttempt] = useState(0);
  const editPending = isEdit && loadedId !== id;
  const [saving, setSaving] = useState(false);
  const [activeStep, setActiveStep] = useState(1);

  // Master data dropdowns (100% DB-driven)
  const [mainTypes, setMainTypes] = useState<{ value: string; label: string }[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [genres, setGenres] = useState<string[]>([]);
  const [languages, setLanguages] = useState<string[]>(["Telugu", "Hindi", "Tamil", "English", "Kannada", "Malayalam"]);
  const [castList, setCastList] = useState<any[]>([]);
  const [producers, setProducers] = useState<string[]>([]);

  // Inline add cast
  const [showAddCast, setShowAddCast] = useState(false);
  const [newCastName, setNewCastName] = useState("");
  const [newCastRole, setNewCastRole] = useState("Actor");
  const [newCastBio, setNewCastBio] = useState("");
  const [newCastPhoto, setNewCastPhoto] = useState("");

  // Quick-add taxonomy modal
  const [quickAdd, setQuickAdd] = useState<{ open: boolean; kind?: "category" | "genre" | "language" | "content-type"; value: string; code: string }>({
    open: false,
    value: "",
    code: "",
  });

  // Video inspector & Google Drive -> Bunny Stream state
  const [showInspector, setShowInspector] = useState(false);
  const [gdriveLink, setGdriveLink] = useState("");
  const [gdriveStreaming, setGdriveStreaming] = useState(false);
  const [gdriveProgress, setGdriveProgress] = useState(0);
  const [gdriveStatus, setGdriveStatus] = useState("");
  const [gdriveConnected, setGdriveConnected] = useState(false);
  const [showGdriveBrowser, setShowGdriveBrowser] = useState(false);
  const [gdriveScope, setGdriveScope] = useState<"shared" | "my">("shared");
  const [gdriveSearch, setGdriveSearch] = useState("");
  const [gdriveFiles, setGdriveFiles] = useState<any[]>([]);
  const [gdriveLoading, setGdriveLoading] = useState(false);
  const [bunnyUploading, setBunnyUploading] = useState(false);

  const watchedType = Form.useWatch("contentType", form) || "";
  const watchedStatus = Form.useWatch("status", form) || "PUBLISHED";
  const watchedMonetization = Form.useWatch("monetization", form) || "SVOD";
  const watchedDuration = Form.useWatch("durationTime", form) || "";
  const watchedStreamUrl = Form.useWatch("masterPlaylistUrl", form) || "";
  const watchedPoster = Form.useWatch("posterUrl", form) || "";
  const watchedBanner = Form.useWatch("bannerUrl", form) || "";
  const watchedLogo = Form.useWatch("logoImageUrl", form) || "";
  const watchedRentPrice = Form.useWatch("rentPrice", form);
  const watchedValidity = Form.useWatch("validityHours", form);

  const loadMasterData = async (signal?: AbortSignal) => {
    const timeout = AbortSignal.timeout(12_000);
    const requestSignal = signal ? AbortSignal.any([signal, timeout]) : timeout;
    const fetchOptions = (path: string) => apiRequest(path, { signal: requestSignal }).then(extractArray).catch(() => undefined);
    await Promise.all([
      fetchOptions("/admin/content-types").then((rows) => {
        if (!rows || signal?.aborted) return;
        const options = rows.map((c: any) => {
          const label = c.title || c.name || c.slug || "";
          const value = String(c.slug || c.code || c.title || c.name || "").trim().toUpperCase().replace(/[\s-]+/g, "_");
          return { value, label };
        }).filter((option) => option.value && option.label);
        const selected = form.getFieldValue("contentType");
        setMainTypes(selected && !options.some(({ value }) => value === selected) ? [...options, { value: selected, label: selected }] : options);
      }),
      fetchOptions("/admin/categories").then((rows) => {
        if (rows && !signal?.aborted) setCategories(ensureInList(rows.map((c: any) => c.name || c).filter(Boolean), ...(form.getFieldValue("category") ?? [])));
      }),
      fetchOptions("/admin/genres").then((rows) => {
        if (rows && !signal?.aborted) setGenres(ensureInList(rows.map((g: any) => g.name || g).filter(Boolean), ...(form.getFieldValue("genres") ?? [])));
      }),
      fetchOptions("/admin/languages").then((rows) => {
        if (rows?.length && !signal?.aborted) setLanguages(ensureInList(rows.map((l: any) => l.name || l).filter(Boolean), form.getFieldValue("originalLanguage")));
      }),
      fetchOptions("/admin/cast").then((rows) => {
        if (!rows || signal?.aborted) return;
        const selected: string[] = form.getFieldValue("cast") ?? [];
        setCastList([...rows, ...selected.filter((name) => !rows.some((actor: any) => (actor.name || actor) === name)).map((name) => ({ name }))]);
      }),
      fetchOptions("/admin/producers").then((rows) => {
        if (rows && !signal?.aborted) setProducers(ensureInList(rows.map((p: any) => p.studioName || p.companyName || p.name).filter(Boolean), ...(form.getFieldValue("producer") ?? [])));
      }),
    ]);
  };

  const loadMovie = async (movieId: string, signal: AbortSignal) => {
    setLoading(true);
    setLoadError("");
    try {
      const raw = await getAdminContentDetails(movieId, signal);
      if (signal.aborted) return;
      // apiGet already unwraps one 'data' level from the API response.
      // The Go handler returns { success: true, data: { movie fields } }.
      // After unwrap, rec is the flat movie object with all fields.
      const rec = raw && typeof raw === 'object' && raw.data !== undefined && !raw.id && !raw.title
        ? raw.data
        : raw;

      if (!rec || (!rec.id && !rec.title)) {
        throw new Error("Content details were not found.");
      }

      // Helper to extract a field from multiple possible locations
      // (top-level, content sub-object, movie sub-object)
      const getField = (...keys: string[]): any => {
        for (const key of keys) {
          if (rec && rec[key] !== undefined && rec[key] !== null && rec[key] !== "") {
            return rec[key];
          }
          if (rec?.content?.[key] !== undefined && rec.content[key] !== null && rec.content[key] !== "") {
            return rec.content[key];
          }
          if (rec?.movie?.[key] !== undefined && rec.movie[key] !== null && rec.movie[key] !== "") {
            return rec.movie[key];
          }
        }
        return undefined;
      };
      if (isSeriesContent(rec)) {
        navigate(`/admin/series/${movieId}/edit`, { replace: true });
        return;
      }
      // Normalize content type with multiple fallback field names
      const rawContentType = getField(
        "contentType", "type", "mainType", "main_type",
        "content_type", "contentType"
      );
      const normContentType = String(rawContentType ?? "")
        .trim()
        .toUpperCase()
        .replace(/[\s-]+/g, "_");
      if (normContentType) {
        setMainTypes((prev) => prev.some((t) => t.value === normContentType) ? prev : [...prev, { label: normContentType, value: normContentType }]);
      }

      // Normalize categories - handle both array and single value, and objects
      const rawCat = getField(
        "categories", "category", "category_list", "categoryList",
        "cats", "categoryIds", "category_ids", "subType", "sub_type"
      );
      let safeCategory: string[] = [];
      if (Array.isArray(rawCat)) {
        safeCategory = rawCat.map((c: any) => (typeof c === "string" ? c.trim() : c?.name || c?.slug || c?.title || "").trim()).filter(Boolean);
      } else if (rawCat) {
        const s = String(rawCat).trim();
        if (s) {
          // Split on comma if it's a comma-separated string
          safeCategory = s.includes(",")
            ? s.split(",").map((x) => x.trim()).filter(Boolean)
            : [s];
        }
      }

      // Normalize genres
      const rawGenres = getField("genres", "genre_list", "genreList", "genre", "genreIds", "genre_ids") ?? [];
      let safeGenres: string[] = [];
      if (Array.isArray(rawGenres)) {
        safeGenres = rawGenres.map((g: any) => (typeof g === "string" ? g.trim() : g?.name || g?.slug || "").trim()).filter(Boolean);
      } else if (rawGenres) {
        const s = String(rawGenres).trim();
        if (s) {
          safeGenres = s.includes(",")
            ? s.split(",").map((x) => x.trim()).filter(Boolean)
            : [s];
        }
      }

      // Normalize producer with multiple fallback field names (handle object or string)
      const rawProd = getField(
        "producer", "productionHouse", "production_house",
        "producerName", "producer_name",
        "companyName", "name", "studioName"
      );
      let prodName = "";
      if (rawProd && typeof rawProd === "object") {
        prodName = String(
          rawProd.studioName || rawProd.companyName || rawProd.producerName ||
          rawProd.producer_name || rawProd.name || rawProd.title || ""
        ).trim();
      } else {
        prodName = String(rawProd || "").trim();
      }

      // Normalize language with multiple fallback field names
      let mappedLang = String(
        getField(
          "originalLanguage", "language", "languageName",
          "original_language_code", "original_language",
          "language_code", "lang"
        ) || "Telugu"
      );
      setLanguages((prev) => ensureInList(prev, mappedLang));

      const secs = Number(getField("durationSeconds", "duration_seconds") || 0)
        || Number(getField("durationMinutes", "duration_minutes") || 0) * 60;
      const durStr = secs
        ? [Math.floor(secs / 3600), Math.floor((secs % 3600) / 60), secs % 60]
            .map((n) => String(n).padStart(2, "0"))
            .join(":")
        : "";

      const streamUrl = String(
        getField(
          "masterPlaylistUrl", "master_playlist_url",
          "streamUrl", "stream_url",
          "hlsUrl", "hls_url",
          "videoUrl", "video_url",
          "video_asset_id", "videoAssetId",
          "video4kUrl", "video_4k_url",
          "video1080Url", "video_1080_url",
          "video720Url", "video_720_url"
        ) || ""
      );

      const relDate = String(
        getField("releaseDate", "release_date", "releaseDate", "release_year") || ""
      );
      let formattedRelDate = "";
      if (relDate) {
        if (/^\d{4}-\d{2}-\d{2}$/.test(relDate)) {
          formattedRelDate = relDate;
        } else if (/^\d{4}$/.test(relDate)) {
          formattedRelDate = relDate + "-01-01";
        } else if (relDate.includes("T")) {
          formattedRelDate = relDate.split("T")[0];
        } else {
          const dt = new Date(relDate);
          if (!isNaN(dt.getTime())) {
            formattedRelDate = dt.toISOString().split("T")[0];
          }
        }
      }

      const normRating = String(
        getField(
          "maturityRating", "maturity_rating",
          "ageRating", "age_rating",
          "rating"
        ) || "UA_13+"
      );

      // Normalize cast - extract names from objects or use strings directly
      const rawCast = getField("cast", "cast_members", "castList", "actors", "castMembers") ?? [];
      const safeCast: string[] = Array.isArray(rawCast)
        ? rawCast.map((c: any) => {
            if (typeof c === "string") return c.trim();
            if (c && typeof c === "object") {
              return c?.name || c?.actor_name || c?.full_name || c?.title || c?.character || "";
            }
            return String(c).trim();
          }).filter(Boolean)
        : rawCast
        ? [String(rawCast).trim()].filter(Boolean)
        : [];

      // Ensure dropdown lists contain the movie's values so Selects can display them
      setCategories((prev) => ensureInList(prev, ...safeCategory));
      setGenres((prev) => ensureInList(prev, ...safeGenres));
      setProducers((prev) => ensureInList(prev, prodName));
      // Add movie's cast members to castList so they display in the Select
      setCastList((prev) => {
        const names = safeCast.map((c) => ({ name: c }));
        return [...prev, ...names.filter((n) => !prev.some((p: any) => (p.name || p) === n.name))];
      });

      form.setFieldsValue({
        title: String(getField("title") || ""),
        contentType: normContentType || undefined,
        category: safeCategory,
        genres: safeGenres,
        originalLanguage: mappedLang || "Telugu",
        cast: safeCast,
        producer: prodName ? [prodName] : [],
        producerEmail: String(getField("producerEmail", "producer_email") || ""),
        producerContactPhone: String(getField("producerContactPhone", "producer_contact_phone") || ""),
        productionName: String(getField("productionName", "production_name") || ""),
        agreementUrl: String(getField("agreementUrl", "agreement_url") || ""),
        agreementStatus: String(getField("agreementStatus", "agreement_status") || ""),
        releaseDate: formattedRelDate,
        durationTime: durStr,
        maturityRating: normRating,
        masterPlaylistUrl: streamUrl,
        trailerType: String(getField("trailerType", "trailer_type") || "Server Video"),
        trailerUrl: String(getField("trailerUrl", "trailer_url") || ""),
        subtitles: Array.isArray(getField("subtitles")) && getField("subtitles").length > 0
          ? getField("subtitles")
          : [{ languageName: "English", fileUrl: "" }],
        audioTracks: Array.isArray(getField("audioTracks")) ? getField("audioTracks") : [],
        description: String(getField("description", "synopsis") || ""),
        posterUrl: String(getField("posterUrl", "poster_url", "thumbnailUrl") || ""),
        bannerUrl: String(getField("bannerUrl", "banner_url", "landscapeImageUrl", "landscape_image_url", "landscapeUrl", "backdropUrl", "bannerImageUrl", "banner_image_url") || ""),
        logoImageUrl: String(getField("logoImageUrl", "logo_image_url", "logoUrl", "logo_url") || ""),
        contentWarnings: Array.isArray(getField("contentWarnings")) ? getField("contentWarnings") : [],
        qualityBadges: Array.isArray(getField("qualityBadges")) ? getField("qualityBadges") : [],
        monetization: String(getField("monetization", "accessType") || "SVOD"),
        rentPrice: Number(getField("rentPrice", "rent_price") || 99),
        validityHours: Number(getField("validityHours", "validity_hours") || 48),
        drmSystem: String(getField("drmSystem", "drm_system") || "NONE"),
        geoRestrictions: Array.isArray(getField("geoRestrictions", "geo_restrictions"))
          ? getField("geoRestrictions")
          : ["GLOBAL"],
        skipIntroStart: String(getField("skipIntroStart", "skip_intro_start") || ""),
        skipIntroEnd: String(getField("skipIntroEnd", "skip_intro_end") || ""),
        skipOutroStart: String(getField("skipOutroStart", "skip_outro_start") || ""),
        seoKeywords: String(getField("seoKeywords", "seo_keywords") || ""),
        status: String(getField("status") || "PUBLISHED"),
        scheduledPublishAt: String(getField("scheduledPublishAt", "scheduled_publish_at") || "").slice(0, 16),
        expiresAt: String(getField("expiresAt", "expires_at") || "").slice(0, 16),
      });


      // Reload saved subtitles & multi-language audio tracks
      const rawSubs = Array.isArray(rec.subtitles)
        ? rec.subtitles
        : (() => { try { return JSON.parse(rec.subtitlesJson || "[]"); } catch { return []; } })();
      if (Array.isArray(rawSubs) && rawSubs.length > 0) {
        form.setFieldsValue({
          subtitles: rawSubs.map((s: any) => ({
            languageName: s.label || s.languageName || s.language || "English",
            fileUrl: s.fileUrl || s.src || s.url || "",
          })),
        });
      }

      const rawAudio = Array.isArray(rec.audioTracks)
        ? rec.audioTracks
        : (() => { try { return JSON.parse(rec.audioTracksJson || "[]"); } catch { return []; } })();
      if (Array.isArray(rawAudio) && rawAudio.length > 0) {
        form.setFieldsValue({
          audioTracks: rawAudio.map((a: any) => ({
            languageName: a.label || a.languageName || a.language || "Hindi",
            url: a.url || a.streamUrl || "",
          })),
        });
      }

      setLoadedId(movieId);
    } catch (error) {
      if (!signal.aborted) setLoadError(error instanceof Error ? error.message : "Failed to load content details.");
    } finally {
      if (!signal.aborted) setLoading(false);
    }
  };

  useEffect(() => {
    const controller = new AbortController();
    form.resetFields();
    if (id) {
      void loadMovie(id, controller.signal);
    } else {
      setLoading(false);
      setLoadError("");
      form.setFieldsValue({
        originalLanguage: "Telugu",
        maturityRating: "UA_13+",
        trailerType: "Server Video",
        monetization: "SVOD",
        rentPrice: 99,
        validityHours: 48,
        drmSystem: "NONE",
        geoRestrictions: ["GLOBAL"],
        status: "PUBLISHED",
        subtitles: [{ languageName: "English", fileUrl: "" }],
        audioTracks: [],
      });
    }
    return () => controller.abort();
  }, [id, loadAttempt]);

  useEffect(() => {
    const controller = new AbortController();
    void loadMasterData(controller.signal);
    return () => controller.abort();
  }, []);

  const scrollToSection = (secId: string, step: number) => {
    setActiveStep(step);
    document.getElementById(secId)?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  const triggerAiAutoFill = () => {
    const title = form.getFieldValue("title") || "Untitled Blockbuster";
    const lang = form.getFieldValue("originalLanguage") || "Telugu";
    const type = form.getFieldValue("contentType") || "content";
    form.setFieldsValue({
      description: `${title} is an acclaimed ${lang} ${type.toLowerCase()} delivering gripping storytelling, cinematic visuals, and unforgettable performances on MaxxPixels OTT.`,
      seoKeywords: `${title.toLowerCase()}, ${lang.toLowerCase()} ${type.toLowerCase()}, watch online, maxxpixels ott`,
      qualityBadges: ["4K UHD", "Dolby Atmos"],
      maturityRating: form.getFieldValue("maturityRating") || "UA_13+",
    });
    message.success("AI metadata & SEO tags generated");
  };

  const handleQuickAddTaxonomy = async () => {
    if (!quickAdd.kind || !quickAdd.value.trim()) return;
    try {
      const endpointMap = {
        category: "/admin/categories",
        genre: "/admin/genres",
        language: "/admin/languages",
        "content-type": "/admin/content-types",
      };
      const payload =
        quickAdd.kind === "language"
          ? { name: quickAdd.value.trim(), code: quickAdd.code.trim() || quickAdd.value.trim().slice(0, 2).toLowerCase() }
          : { name: quickAdd.value.trim(), slug: quickAdd.value.trim().toLowerCase().replace(/\s+/g, "-") };
      await apiPost(endpointMap[quickAdd.kind], payload);
      message.success(`Added "${quickAdd.value.trim()}"`);
      setQuickAdd({ open: false, value: "", code: "" });
      await loadMasterData();
    } catch (e: any) {
      message.error(e.message || "Failed to add item");
    }
  };

  const saveNewCastPerson = async () => {
    if (!newCastName.trim()) {
      message.warning("Enter cast person name");
      return;
    }
    try {
      await apiPost("/admin/cast", {
        name: newCastName.trim(),
        role: newCastRole.trim() || "Actor",
        bio: newCastBio.trim(),
        photoUrl: newCastPhoto,
      });
      message.success(`Added ${newCastName.trim()} to Cast`);
      const current = form.getFieldValue("cast") || [];
      form.setFieldValue("cast", [...current, newCastName.trim()]);
      setNewCastName("");
      setNewCastBio("");
      setNewCastPhoto("");
      setShowAddCast(false);
      await loadMasterData();
    } catch (e: any) {
      message.error(e.message || "Failed to save cast person");
    }
  };

  const connectGoogleDrive = async () => {
    try {
      await openGoogleDriveSignIn();
      message.info("Complete Google sign-in in the popup, then click Browse.");
    } catch (err) {
      message.error(err instanceof Error ? err.message : "Could not start Google Drive sign-in.");
    }
  };

  const loadGdriveVideos = async (scope: "shared" | "my") => {
    setGdriveScope(scope);
    setShowGdriveBrowser(true);
    setGdriveLoading(true);
    try {
      const qs = new URLSearchParams({ scope, media: "video" });
      if (gdriveSearch.trim()) qs.set("q", gdriveSearch.trim());
      const res = await fetch(`/api/gdrive/files?${qs.toString()}`, { headers: authHeaders() });
      const json = await res.json();
      setGdriveConnected(res.ok && json?.connected !== false && !json?.error);
      setGdriveFiles(Array.isArray(json?.files) ? json.files : []);
    } catch (e: any) {
      message.error(e.message || "Failed to browse Google Drive");
    } finally {
      setGdriveLoading(false);
    }
  };

  const streamFromGDrive = async (urlOrId: string, overrideTitle?: string) => {
    if (!urlOrId.trim()) {
      message.warning("Paste a Google Drive video link first");
      return;
    }
    setGdriveStreaming(true);
    setGdriveProgress(5);
    setGdriveStatus("Starting zero-disk stream to Bunny Stream...");
    try {
      const res = await fetch("/api/stream-gdrive", {
        method: "POST",
        headers: authHeaders({ "Content-Type": "application/json" }),
        body: JSON.stringify({
          gdrive_url: urlOrId.trim(),
          title: overrideTitle || form.getFieldValue("title") || "MaxxPixels Video",
        }),
      });
      const json = await res.json();
      if (!res.ok) throw new Error(json?.error || "Failed to start GDrive stream");
      const jobId = json?.job_id || json?.jobId;
      if (json?.hls_url || json?.hlsUrl) {
        form.setFieldValue("masterPlaylistUrl", json.hls_url || json.hlsUrl);
        setGdriveProgress(100);
        setGdriveStreaming(false);
        message.success("Stream ready on Bunny CDN!");
        return;
      }
      if (jobId) {
        const poll = setInterval(async () => {
          try {
            const jRes = await fetch(`/api/jobs/${encodeURIComponent(jobId)}`, { headers: authHeaders() });
            const jData = await jRes.json();
            if (typeof jData?.progress === "number") setGdriveProgress(jData.progress);
            if (jData?.status) setGdriveStatus(jData.message || jData.status);
            if (jData?.hls_url || jData?.hlsUrl || jData?.status === "completed") {
              clearInterval(poll);
              if (jData.hls_url || jData.hlsUrl) {
                form.setFieldValue("masterPlaylistUrl", jData.hls_url || jData.hlsUrl);
              }
              setGdriveProgress(100);
              setGdriveStreaming(false);
              message.success("Video streamed to Bunny CDN!");
            } else if (jData?.status === "failed" || jData?.error) {
              clearInterval(poll);
              setGdriveStreaming(false);
              message.error(jData.error || "Google Drive stream failed");
            }
          } catch {
            clearInterval(poll);
            setGdriveStreaming(false);
          }
        }, 2500);
      }
    } catch (e: any) {
      setGdriveStreaming(false);
      message.error(e.message || "Google Drive stream error");
    }
  };

  const handleDirectBunnyUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setBunnyUploading(true);
    try {
      const res = await apiUpload("/storage/upload-video", file);
      const url = res?.hlsUrl || res?.streamUrl || res?.url || res?.fileUrl;
      if (url) {
        form.setFieldValue("masterPlaylistUrl", url);
        message.success("Video uploaded and linked!");
      }
    } catch (err: any) {
      message.error(err.message || "Video upload failed");
    } finally {
      setBunnyUploading(false);
      e.target.value = "";
    }
  };

  const submitWithStatus = async (status: "DRAFT" | "SCHEDULED" | "PUBLISHED") => {
    if (loading || editPending || saving) return;
    form.setFieldValue("status", status);
    try {
      const values = await form.validateFields();
      if (status === "SCHEDULED" && !values.scheduledPublishAt) {
        message.warning("Pick a Schedule Auto-Publish Date & Time in Section 01");
        scrollToSection("sec-1", 1);
        return;
      }
      const sched = values.scheduledPublishAt ? new Date(values.scheduledPublishAt) : null;
      const expires = values.expiresAt ? new Date(values.expiresAt) : null;
      if (sched && isNaN(sched.getTime())) {
        message.error("Invalid Schedule Publish Date & Time");
        scrollToSection("sec-1", 1);
        return;
      }
      if (status === "SCHEDULED" && sched && sched.getTime() <= Date.now()) {
        message.error("Schedule Publish Date & Time must be in the future");
        scrollToSection("sec-1", 1);
        return;
      }
      if (expires && isNaN(expires.getTime())) {
        message.error("Invalid Auto-Expire / License End date");
        scrollToSection("sec-1", 1);
        return;
      }
      if (expires && sched && expires.getTime() <= sched.getTime()) {
        message.error("Auto-Expire / License End must be after Publish Date & Time");
        scrollToSection("sec-1", 1);
        return;
      }
      setSaving(true);
      const durationSeconds = parseDurationToSeconds(values.durationTime || "");
      const payload = {
        ...values,
        status,
        language: values.originalLanguage,
        durationSeconds: durationSeconds || undefined,
        durationMinutes: durationSeconds ? Math.round(durationSeconds / 60) : undefined,
        streamUrl: values.masterPlaylistUrl,
        hlsUrl: values.masterPlaylistUrl,
        videoUrl: values.masterPlaylistUrl,
        backdropUrl: values.bannerUrl,
        thumbnailUrl: values.posterUrl,
        accessType: values.monetization,
        isPremium: values.monetization !== "AVOD",
      };
      if (isEdit && id) {
        await apiPut(`/admin/movies/${id}`, payload);
        message.success(`Updated (${status})`);
      } else {
        await apiPost("/admin/movies", payload);
        message.success(`Created & saved as ${status}`);
      }
      navigate("/admin/movies");
    } catch (e: any) {
      if (e?.errorFields) {
        message.error("Please fill all required fields (Title & Original Language)");
        return;
      }
      message.error(e.message || "Failed to save content");
    } finally {
      setSaving(false);
    }
  };

  const isPodcast = watchedType === "PODCAST";
  const isStageDrama = watchedType === "STAGE_DRAMA";
  const isDocumentary = watchedType === "DOCUMENTARY";

  return (
    <div style={{ maxWidth: 1080, margin: "0 auto", paddingBottom: 80 }}>
      {/* 0. STICKY QUICK NAVIGATION BAR */}
      <Card
        size="small"
        style={{
          position: "sticky",
          top: 8,
          zIndex: 50,
          marginBottom: 16,
          background: "rgba(22, 22, 34, 0.96)",
          borderColor: "#28283a",
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 8 }}>
          <Space wrap size={6}>
            {[
              { id: "sec-1", step: 1, label: "01 Metadata" },
              { id: "sec-2", step: 2, label: "02 Video Sources" },
              { id: "sec-3", step: 3, label: "03 Subtitles" },
              { id: "sec-4", step: 4, label: "04 Monetization" },
              { id: "sec-5", step: 5, label: "05 DRM & Geo" },
              { id: "sec-6", step: 6, label: "06 SEO & Chapters" },
            ].map((p) => (
              <Button
                key={p.id}
                size="small"
                type={activeStep === p.step ? "primary" : "default"}
                danger={activeStep === p.step}
                onClick={() => scrollToSection(p.id, p.step)}
              >
                {p.label}
              </Button>
            ))}
          </Space>
          <Space wrap size={6}>
            <Button size="small" icon={<ThunderboltOutlined />} onClick={triggerAiAutoFill}>
              AI Auto-Fill
            </Button>
            <Button size="small" icon={<ArrowLeftOutlined />} onClick={() => navigate("/admin/movies")}>
              Catalog
            </Button>
            <Button size="small" icon={<FileTextOutlined />} loading={saving} disabled={loading || editPending} onClick={() => submitWithStatus("DRAFT")}>
              Save Draft
            </Button>
            <Button size="small" icon={<ClockCircleOutlined />} loading={saving} disabled={loading || editPending} onClick={() => submitWithStatus("SCHEDULED")}>
              Schedule
            </Button>
            <Button
              size="small"
              type="primary"
              danger
              icon={isEdit ? <SaveOutlined /> : <CloudUploadOutlined />}
              loading={saving}
              disabled={loading || editPending}
              onClick={() => submitWithStatus("PUBLISHED")}
            >
              {isEdit ? "Update & Publish" : "Publish Now"}
            </Button>
          </Space>
        </div>
      </Card>

      {loadError ? (
        <Alert type="error" showIcon title={loadError} style={{ marginBottom: 16 }}
          action={<Button onClick={() => setLoadAttempt((attempt) => attempt + 1)}>Retry</Button>} />
      ) : (loading || editPending) && (
        <Alert type="info" showIcon title="Loading content details…" style={{ marginBottom: 16 }} />
      )}
      <Form form={form} layout="vertical" disabled={loading || editPending}>
        <Card style={{ marginBottom: 16 }}>
          <Tag color="red" style={{ marginBottom: 8 }}>CONTENT STUDIO · {watchedType}</Tag>
          <Title level={3} style={{ margin: "0 0 4px" }}>
            {isEdit ? "Edit Catalog Title" : "Create & Publish New Content"}
          </Title>
          <Text type="secondary">
            Configure metadata, Bunny Stream / Google Drive video feeds, subtitles, artwork, monetization, DRM, and SEO.
          </Text>
        </Card>

        {/* 01. GENERAL METADATA */}
        <Card
          id="sec-1"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">01</Tag><span>General Metadata</span></Space>}
          extra={<Button size="small" icon={<ThunderboltOutlined />} onClick={triggerAiAutoFill}>AI Auto-Fill</Button>}
        >
          {watchedStatus === "SCHEDULED" && (
            <Card size="small" style={{ marginBottom: 16, borderColor: "#38bdf8" }} title="Schedule Auto-Publish Date & Time">
              <Row gutter={16}>
                <Col xs={24} md={12}>
                  <Form.Item name="scheduledPublishAt" label="Publish Date & Time *">
                    <CalendarDateTimePicker placeholder="Pick publish date & time" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="expiresAt" label="Auto-Expire / License End (Optional)">
                    <CalendarDateTimePicker placeholder="Pick expiry date & time" />
                  </Form.Item>
                </Col>
              </Row>
            </Card>
          )}

          <Form.Item name="title" label="Content Title" rules={[{ required: true, message: "Title is required" }]}>
            <Input size="large" placeholder="e.g. Kalki 2898 AD" />
          </Form.Item>

          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item
                name="contentType"
                label={
                  <Space>
                    <span>Main Type</span>
                    <Button type="link" size="small" onClick={() => navigate("/admin/series/new")}>Create web series instead</Button>
                    <Button type="link" size="small" icon={<PlusOutlined />} onClick={() => setQuickAdd({ open: true, kind: "content-type", value: "", code: "" })}>
                      Add New
                    </Button>
                  </Space>
                }
                rules={[{ required: true }]}
              >
                <Select
                  options={mainTypes.filter(t => !isSeriesType(t.value))}
                  placeholder="Select main type (from Content Types)"
                  notFoundContent="No content types yet — click + Add New"
                  showSearch
                  optionFilterProp="label"
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                name="category"
                label={
                  <Space>
                    <span>Category (Sub Type)</span>
                    <Button type="link" size="small" icon={<PlusOutlined />} onClick={() => setQuickAdd({ open: true, kind: "category", value: "", code: "" })}>
                      Add New
                    </Button>
                  </Space>
                }
              >
                <Select mode="tags" options={categories.map((c) => ({ value: c, label: c }))} placeholder="Select or type categories" />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                name="genres"
                label={
                  <Space>
                    <span>Genres / Sub-Types</span>
                    <Button type="link" size="small" icon={<PlusOutlined />} onClick={() => setQuickAdd({ open: true, kind: "genre", value: "", code: "" })}>
                      Add New
                    </Button>
                  </Space>
                }
              >
                <Select mode="tags" options={genres.map((g) => ({ value: g, label: g }))} placeholder="Action, Sci-Fi, Thriller..." />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item
                name="originalLanguage"
                label={
                  <Space>
                    <span>Original Language</span>
                    <Button type="link" size="small" icon={<PlusOutlined />} onClick={() => setQuickAdd({ open: true, kind: "language", value: "", code: "" })}>
                      Add New
                    </Button>
                  </Space>
                }
                rules={[{ required: true }]}
              >
                <Select showSearch options={languages.map((l) => ({ value: l, label: l }))} />
              </Form.Item>
            </Col>
          </Row>

          {/* Specialized boxes for Podcast / Stage Drama / Documentary */}
          {isPodcast && (
            <Card size="small" style={{ marginBottom: 16 }} title="YouTube Sync & Podcast Feed Options">
              <Row gutter={16}>
                <Col xs={24} md={12}><Form.Item name="youtubeOption" label="YouTube Channel / Episode Name"><Input /></Form.Item></Col>
                <Col xs={24} md={12}><Form.Item name="podcastHost" label="Podcast Host Name"><Input /></Form.Item></Col>
                <Col xs={24} md={12}><Form.Item name="podcastGuest" label="Guest Speaker(s)"><Input /></Form.Item></Col>
                <Col xs={24} md={12}><Form.Item name="podcastAudioUrl" label="Master Audio URL (.mp3 / RSS)"><Input /></Form.Item></Col>
              </Row>
            </Card>
          )}
          {isStageDrama && (
            <Card size="small" style={{ marginBottom: 16 }} title="Traditional Stage Drama Details">
              <Row gutter={16}>
                <Col xs={24} md={12}><Form.Item name="dramaTroupe" label="Drama Troupe / Theater Company"><Input /></Form.Item></Col>
                <Col xs={24} md={12}><Form.Item name="playwright" label="Playwright / Script Writer"><Input /></Form.Item></Col>
              </Row>
            </Card>
          )}
          {isDocumentary && (
            <Card size="small" style={{ marginBottom: 16 }} title="Documentary Details">
              <Row gutter={16}>
                <Col xs={24} md={12}><Form.Item name="docTopic" label="Subject / Historical Theme"><Input /></Form.Item></Col>
                <Col xs={24} md={12}><Form.Item name="docNarrator" label="Narrator / Voiceover Artist"><Input /></Form.Item></Col>
              </Row>
            </Card>
          )}

          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item
                name="cast"
                label={
                  <Space>
                    <span>Cast Members</span>
                    <Button type="link" size="small" icon={<UserAddOutlined />} onClick={() => setShowAddCast(!showAddCast)}>
                      {showAddCast ? "Close" : "Add Cast Person"}
                    </Button>
                  </Space>
                }
              >
                <Select
                  mode="tags"
                  options={castList.map((c: any) => ({
                    value: c.name || c,
                    label: `${c.name || c}${c.role ? ` (${c.role})` : ""}`,
                  }))}
                  placeholder="Select cast members"
                />
              </Form.Item>
              {showAddCast && (
                <Card size="small" style={{ marginBottom: 16 }} title="Add New Cast Person">
                  <Row gutter={8}>
                    <Col span={12}><Input placeholder="Person Name *" value={newCastName} onChange={(e) => setNewCastName(e.target.value)} style={{ marginBottom: 8 }} /></Col>
                    <Col span={12}><Input placeholder="Role (Actor, Director)" value={newCastRole} onChange={(e) => setNewCastRole(e.target.value)} style={{ marginBottom: 8 }} /></Col>
                  </Row>
                  <Input placeholder="Short Bio (optional)" value={newCastBio} onChange={(e) => setNewCastBio(e.target.value)} style={{ marginBottom: 8 }} />
                  <MediaUpload type="image" folder="avatars" value={newCastPhoto} onChange={setNewCastPhoto} />
                  <Button type="primary" size="small" style={{ marginTop: 8 }} onClick={saveNewCastPerson}>Save Cast Person</Button>
                </Card>
              )}
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="producer" label="Producer / Production House">
                <Select mode="tags" allowClear showSearch options={producers.map((p) => ({ value: p, label: p }))} placeholder="Select producer" />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="releaseDate" label="Release Date">
                <CalendarDatePicker placeholder="Select release date" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item
                name="durationTime"
                label="Run Time / Duration"
                extra={<Text type="secondary">Parsed: <strong>{formatDurationSummary(watchedDuration)}</strong></Text>}
              >
                <TimerPicker placeholder="Select duration (HH:MM:SS)" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="maturityRating" label="Maturity Age Rating">
                <Select
                  options={[
                    { value: "U", label: "U (Universal - All Ages)" },
                    { value: "UA_7+", label: "U/A 7+ (Parental Guidance 7+)" },
                    { value: "UA_13+", label: "U/A 13+ (Parental Guidance 13+)" },
                    { value: "UA_16+", label: "U/A 16+ (Parental Guidance 16+)" },
                    { value: "A", label: "A 18+ (Adults Only)" },
                    { value: "PG-13", label: "PG-13 (International)" },
                    { value: "TV-MA", label: "TV-MA (Mature Audience)" },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
        </Card>

        {/* 02. MULTI-RESOLUTION VIDEO FEEDS & BUNNY STREAM / GOOGLE DRIVE PIPELINE */}
        <Card
          id="sec-2"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">02</Tag><span>Bunny.net Stream HLS &amp; Google Drive Pipeline</span></Space>}
          extra={
            <Button size="small" icon={<PlayCircleOutlined />} onClick={() => setShowInspector(!showInspector)}>
              {showInspector ? "Close Inspector" : "Inspect Stream"}
            </Button>
          }
        >
          {showInspector && (
            <Card size="small" style={{ marginBottom: 16, background: "#0b0d14" }} title={`Stream Playback Inspector — ${watchedStreamUrl || "No Stream Loaded"}`}>
              {watchedStreamUrl ? (
                <video src={watchedStreamUrl} controls style={{ width: "100%", maxHeight: 360, borderRadius: 8 }} />
              ) : (
                <Text type="secondary">Enter a video HLS URL or stream from Google Drive below to preview.</Text>
              )}
            </Card>
          )}

          <Space wrap style={{ marginBottom: 12 }}>
            <label>
              <input type="file" accept="video/*" style={{ display: "none" }} onChange={handleDirectBunnyUpload} />
              <Button icon={<CloudUploadOutlined />} loading={bunnyUploading} onClick={(e) => (e.currentTarget.previousSibling as HTMLInputElement)?.click()}>
                Upload Video Directly
              </Button>
            </label>
            <Button icon={<KeyOutlined />} onClick={connectGoogleDrive}>
              {gdriveConnected ? "Reconnect Google Drive (Connected)" : "Login Google Drive (Private Files)"}
            </Button>
            <Button icon={<FolderOpenOutlined />} onClick={() => loadGdriveVideos("shared")}>
              Browse Shared with Me
            </Button>
            <Button icon={<FolderOpenOutlined />} onClick={() => loadGdriveVideos("my")}>
              Browse My Drive
            </Button>
          </Space>

          {showGdriveBrowser && (
            <Card
              size="small"
              style={{ marginBottom: 14 }}
              title={`Google Drive Videos (${gdriveScope === "shared" ? "Shared with me" : "My Drive"})`}
              extra={<Button size="small" onClick={() => setShowGdriveBrowser(false)}>Close</Button>}
            >
              <Space style={{ marginBottom: 10, width: "100%" }}>
                <Input
                  size="small"
                  placeholder="Filter by filename..."
                  value={gdriveSearch}
                  onChange={(e) => setGdriveSearch(e.target.value)}
                  onPressEnter={() => loadGdriveVideos(gdriveScope)}
                />
                <Button size="small" onClick={() => loadGdriveVideos(gdriveScope)}>Search</Button>
              </Space>
              {gdriveLoading ? (
                <Text type="secondary">Loading videos from Google Drive...</Text>
              ) : gdriveFiles.length === 0 ? (
                <Text type="secondary">No video files found. Click "Login Google Drive" first if not connected.</Text>
              ) : (
                <div style={{ maxHeight: 220, overflowY: "auto" }}>
                  {gdriveFiles.map((vf: any) => (
                    <div
                      key={vf.id}
                      style={{
                        display: "flex",
                        justifyContent: "space-between",
                        alignItems: "center",
                        padding: "6px 8px",
                        borderBottom: "1px solid #1e2230",
                      }}
                    >
                      <Text ellipsis style={{ maxWidth: "75%" }}>{vf.name}</Text>
                      <Button
                        size="small"
                        type="primary"
                        icon={<CloudSyncOutlined />}
                        disabled={gdriveStreaming}
                        onClick={() => {
                          const link = `https://drive.google.com/file/d/${vf.id}/view`;
                          setGdriveLink(link);
                          streamFromGDrive(link, vf.name);
                        }}
                      >
                        Stream
                      </Button>
                    </div>
                  ))}
                </div>
              )}
            </Card>
          )}

          <Row gutter={8} style={{ marginBottom: 12 }}>
            <Col flex="1">
              <Input
                value={gdriveLink}
                onChange={(e) => setGdriveLink(e.target.value)}
                placeholder="Paste Google Drive Video Link (1 GB - 100+ GB Zero-Disk Stream)"
                disabled={gdriveStreaming}
              />
            </Col>
            <Col>
              <Button
                type="primary"
                icon={<CloudSyncOutlined />}
                loading={gdriveStreaming}
                onClick={() => streamFromGDrive(gdriveLink)}
              >
                Stream from GDrive
              </Button>
            </Col>
          </Row>

          {gdriveStreaming && (
            <div style={{ marginBottom: 12 }}>
              <Text type="secondary">{gdriveStatus}</Text>
              <Progress percent={gdriveProgress} status="active" />
            </div>
          )}

          <Form.Item name="masterPlaylistUrl" label="Bunny Stream HLS URL / Master Playlist (.m3u8) or Video GUID">
            <Input
              placeholder="https://vz-xxxx.b-cdn.net/<video-guid>/playlist.m3u8"
              addonAfter={
                watchedStreamUrl ? (
                  <Space size={4}>
                    <CheckCircleOutlined style={{ color: "#52c41a" }} />
                    <a onClick={() => setShowInspector(true)}>Inspect</a>
                  </Space>
                ) : null
              }
            />
          </Form.Item>
        </Card>

        {/* 03. TRAILERS, SUBTITLES & DUBBED AUDIO TRACKS */}
        <Card
          id="sec-3"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">03</Tag><span>Trailers, Subtitles &amp; Dubbed Audio Tracks</span></Space>}
        >
          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="trailerType" label="Trailer Format">
                <Select
                  options={[
                    { value: "Server Video", label: "Server Video File" },
                    { value: "Youtube Embed", label: "YouTube / Vimeo Embed" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={16}>
              <Form.Item name="trailerUrl" label="Trailer Video (Upload, GDrive, or URL)">
                <MediaUpload type="video" folder="trailers" />
              </Form.Item>
            </Col>
          </Row>

          <Divider plain>Multi-Language Subtitle Tracks (.vtt / .srt)</Divider>
          <Form.List name="subtitles">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <Row gutter={8} key={key} align="middle" style={{ marginBottom: 8 }}>
                    <Col xs={24} md={7}>
                      <Form.Item {...rest} name={[name, "languageName"]} style={{ marginBottom: 0 }}>
                        <Input placeholder="Language (e.g. English, Telugu)" />
                      </Form.Item>
                    </Col>
                    <Col xs={20} md={15}>
                      <Form.Item {...rest} name={[name, "fileUrl"]} style={{ marginBottom: 0 }}>
                        <MediaUpload type="file" folder="subtitles" accept=".vtt,.srt,text/vtt,application/x-subrip,text/plain" placeholder="Upload .vtt/.srt or paste URL" />
                      </Form.Item>
                    </Col>
                    <Col xs={4} md={2}>
                      <Button danger icon={<DeleteOutlined />} onClick={() => remove(name)} />
                    </Col>
                  </Row>
                ))}
                <Button type="dashed" icon={<PlusOutlined />} onClick={() => add({ languageName: "", fileUrl: "" })}>
                  Add Subtitle Language
                </Button>
              </>
            )}
          </Form.List>

          <Divider plain>Multi-Language Audio / Dubbed Video Tracks</Divider>
          <Form.List name="audioTracks">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <Row gutter={8} key={key} align="middle" style={{ marginBottom: 8 }}>
                    <Col xs={24} md={7}>
                      <Form.Item {...rest} name={[name, "languageName"]} style={{ marginBottom: 0 }}>
                        <Input placeholder="Audio Language (e.g. Hindi, Tamil)" />
                      </Form.Item>
                    </Col>
                    <Col xs={20} md={15}>
                      <Form.Item {...rest} name={[name, "url"]} style={{ marginBottom: 0 }}>
                        <MediaUpload type="file" folder="audio-tracks" accept="audio/*,video/*,.m3u8,.mp3,.aac,.m4a,.wav,.mp4" placeholder="Upload dubbed audio/video or paste URL" />
                      </Form.Item>
                    </Col>
                    <Col xs={4} md={2}>
                      <Button danger icon={<DeleteOutlined />} onClick={() => remove(name)} />
                    </Col>
                  </Row>
                ))}
                <Button type="dashed" icon={<PlusOutlined />} onClick={() => add({ languageName: "", url: "" })}>
                  Add Dubbed Language Track
                </Button>
              </>
            )}
          </Form.List>
        </Card>

        {/* 04. ARTWORK & MONETIZATION */}
        <Card
          id="sec-4"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">04</Tag><span>Artwork &amp; Monetization</span></Space>}
        >
          <Form.Item name="description" label="Synopsis / Description">
            <Input.TextArea rows={4} placeholder="Enter storyline description..." />
          </Form.Item>

          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="posterUrl" label="Poster Image (3:4 Ratio)">
                <MediaUpload type="image" folder="posters" />
              </Form.Item>
              {watchedPoster && (
                <img src={watchedPoster} alt="Poster" style={{ height: 140, borderRadius: 8, objectFit: "cover", marginBottom: 12 }} />
              )}
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="bannerUrl" label="Landscape Banner (16:9 Ratio)">
                <MediaUpload type="image" folder="banners" />
              </Form.Item>
              {watchedBanner && (
                <img src={watchedBanner} alt="Banner" style={{ height: 140, width: "100%", borderRadius: 8, objectFit: "cover", marginBottom: 12 }} />
              )}
            </Col>
          </Row>

          <Form.Item name="logoImageUrl" label="Transparent Title Logo (PNG — Optional for Hero Banner)">
            <MediaUpload type="image" folder="branding" />
          </Form.Item>
          {watchedLogo && (
            <div style={{ marginBottom: 14, padding: 10, background: "#000", display: "inline-block", borderRadius: 8 }}>
              <img src={watchedLogo} alt="Title Logo" style={{ maxHeight: 52 }} />
            </div>
          )}

          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="contentWarnings" label="Content Advisory Descriptors (IT Rules)">
                <Select mode="multiple" options={CONTENT_WARNINGS.map((w) => ({ value: w, label: w }))} />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="qualityBadges" label="Quality & Audio Badges">
                <Select mode="multiple" options={QUALITY_BADGES.map((b) => ({ value: b, label: b }))} />
              </Form.Item>
            </Col>
          </Row>

          {watchedStatus !== "SCHEDULED" && (
            <Form.Item name="expiresAt" label="License Expiry Date & Time (Optional)">
              <CalendarDateTimePicker placeholder="Pick expiry date & time" style={{ maxWidth: 320 }} />
            </Form.Item>
          )}

          <Divider plain>Monetization Model *</Divider>
          <Form.Item name="monetization">
            <Radio.Group optionType="button" buttonStyle="solid">
              <Radio.Button value="AVOD">AVOD (Ad-Supported Free)</Radio.Button>
              <Radio.Button value="TVOD">TVOD / Rent (Pay-Per-View)</Radio.Button>
              <Radio.Button value="SVOD">SVOD (Subscription)</Radio.Button>
            </Radio.Group>
          </Form.Item>

          {watchedMonetization === "TVOD" && (
            <Card size="small" title="Transactional Video On Demand (Rental) Settings">
              <Row gutter={16}>
                <Col xs={24} md={12}>
                  <Form.Item name="rentPrice" label="Rental Price (INR ₹)">
                    <InputNumber min={0} prefix="₹" style={{ width: "100%" }} />
                  </Form.Item>
                  <Space wrap size={4}>
                    {[49, 99, 149, 199].map((p) => (
                      <Button key={p} size="small" type={watchedRentPrice === p ? "primary" : "default"} onClick={() => form.setFieldValue("rentPrice", p)}>
                        ₹{p}
                      </Button>
                    ))}
                  </Space>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="validityHours" label="Rental Validity (Hours)">
                    <InputNumber min={1} suffix="Hours" style={{ width: "100%" }} />
                  </Form.Item>
                  <Space wrap size={4}>
                    {[
                      { h: 24, label: "24h" },
                      { h: 48, label: "48h" },
                      { h: 72, label: "72h" },
                      { h: 168, label: "7 Days" },
                    ].map((v) => (
                      <Button key={v.h} size="small" type={watchedValidity === v.h ? "primary" : "default"} onClick={() => form.setFieldValue("validityHours", v.h)}>
                        {v.label}
                      </Button>
                    ))}
                  </Space>
                </Col>
              </Row>
            </Card>
          )}
        </Card>

        {/* 05. DRM & REGIONAL RESTRICTIONS */}
        <Card
          id="sec-5"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">05</Tag><span>DRM &amp; Regional Restrictions</span></Space>}
        >
          <Row gutter={16}>
            <Col xs={24} md={12}>
              <Form.Item name="drmSystem" label="DRM Protection System">
                <Select
                  options={[
                    { value: "NONE", label: "None (Standard HLS)" },
                    { value: "WIDEVINE", label: "Google Widevine Modular L1/L3" },
                    { value: "FAIRPLAY", label: "Apple FairPlay Streaming (FPS)" },
                    { value: "MULTI_DRM", label: "Multi-DRM (Widevine + FairPlay + PlayReady)" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="geoRestrictions" label="Geo-Restriction Fencing">
                <Select
                  mode="multiple"
                  options={[
                    { value: "GLOBAL", label: "Global (All Countries Allowed)" },
                    { value: "IN", label: "India (IN)" },
                    { value: "US", label: "North America (US / CA)" },
                    { value: "EU", label: "European Union (EU)" },
                    { value: "APAC", label: "Asia-Pacific (APAC)" },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
        </Card>

        {/* 06. SEO & SKIP CHAPTER TIMESTAMPS */}
        <Card
          id="sec-6"
          style={{ marginBottom: 16 }}
          title={<Space><Tag color="red">06</Tag><span>SEO &amp; Skip Chapter Timestamps</span></Space>}
        >
          <Row gutter={16}>
            <Col xs={24} md={8}>
              <Form.Item name="skipIntroStart" label="Skip Intro Start (HH:MM:SS)">
                <TimerPicker placeholder="00:01:15" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="skipIntroEnd" label="Skip Intro End (HH:MM:SS)">
                <TimerPicker placeholder="00:02:40" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item name="skipOutroStart" label="Skip Outro / Credits Start (HH:MM:SS)">
                <TimerPicker placeholder="02:35:10" />
              </Form.Item>
            </Col>
            <Col span={24}>
              <Form.Item name="seoKeywords" label="SEO Keywords (Comma Separated)">
                <Input placeholder="action, sci-fi, telugu movie 2026" />
              </Form.Item>
            </Col>
          </Row>
        </Card>

        {/* STICKY BOTTOM SUBMIT FOOTER */}
        <Card
          size="small"
          style={{
            position: "sticky",
            bottom: 8,
            zIndex: 50,
            background: "rgba(22, 22, 34, 0.96)",
            borderColor: "#28283a",
          }}
        >
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10 }}>
            <Space>
              <Tag color={watchedStatus === "PUBLISHED" ? "green" : watchedStatus === "SCHEDULED" ? "blue" : "orange"}>
                Status: {watchedStatus}
              </Tag>
              <Form.Item name="status" hidden><Input /></Form.Item>
            </Space>
            <Space wrap>
              <Button onClick={() => navigate("/admin/movies")}>Cancel</Button>
              <Button icon={<FileTextOutlined />} loading={saving} disabled={loading || editPending} onClick={() => submitWithStatus("DRAFT")}>
                Save Draft
              </Button>
              <Button icon={<ClockCircleOutlined />} loading={saving} disabled={loading || editPending} onClick={() => submitWithStatus("SCHEDULED")}>
                Schedule Publish
              </Button>
              <Button
                type="primary"
                danger
                icon={isEdit ? <SaveOutlined /> : <CloudUploadOutlined />}
                loading={saving}
                disabled={loading || editPending}
                onClick={() => submitWithStatus("PUBLISHED")}
              >
                {isEdit ? "Update & Publish" : "Publish Now"}
              </Button>
            </Space>
          </div>
        </Card>
      </Form>

      <Modal
        title={`Add New ${quickAdd.kind || ""}`}
        open={quickAdd.open}
        onOk={handleQuickAddTaxonomy}
        onCancel={() => setQuickAdd({ open: false, value: "", code: "" })}
      >
        <Input
          placeholder="Name"
          value={quickAdd.value}
          onChange={(e) => setQuickAdd({ ...quickAdd, value: e.target.value })}
          style={{ marginBottom: 10 }}
        />
        {quickAdd.kind === "language" && (
          <Input
            placeholder="Language Code (e.g. te, hi, ta)"
            value={quickAdd.code}
            onChange={(e) => setQuickAdd({ ...quickAdd, code: e.target.value })}
          />
        )}
      </Modal>
    </div>
  );
};

export default MovieFormPage;
