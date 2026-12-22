import React, { useState, useEffect, useRef } from 'react';
import {
  Upload,
  CheckCircle2,
  Video,
  Image as ImageIcon,
  Search,
  Maximize2,
  Edit2,
  Trash2,
  Sparkles,
  Layers,
  TrendingUp,
  Download
} from 'lucide-react';
import { AdCreative, ScheduleType, ApprovalStatus } from '../types';
import { creativeService } from '../services/creativeService';
import { Modal } from '../components/common/Modal';
import { useNotification } from '../context/NotificationContext';

export const CreativeLibrary: React.FC = () => {
  const [creatives, setCreatives] = useState<AdCreative[]>([]);
  const [activeTab, setActiveTab] = useState<string>('All');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [searchQuery, setSearchQuery] = useState<string>('');

  // Modals state
  const [uploadModalOpen, setUploadModalOpen] = useState(false);
  const [editModalOpen, setEditModalOpen] = useState(false);
  const [previewModalOpen, setPreviewModalOpen] = useState(false);
  const [selectedCreative, setSelectedCreative] = useState<AdCreative | null>(null);

  // Upload Form state
  const [assetName, setAssetName] = useState('');
  const [assetFormat, setAssetFormat] = useState<AdCreative['format']>('Display Banner');
  const [assetDimensions, setAssetDimensions] = useState('1200x628');
  const [scheduleType, setScheduleType] = useState<ScheduleType>('DAILY_RUN');
  const [dailyRunHours, setDailyRunHours] = useState('08:00 - 22:00');
  const [startDate, setStartDate] = useState(new Date().toISOString().split('T')[0]);
  const [endDate, setEndDate] = useState('2026-08-31');
  const [dailyBudget, setDailyBudget] = useState(1500);
  const [advertiserName, setAdvertiserName] = useState('Nike Global Media');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string>('');

  // Edit Form state
  const [editName, setEditName] = useState('');
  const [editFormat, setEditFormat] = useState<AdCreative['format']>('Display Banner');
  const [editDimensions, setEditDimensions] = useState('1200x628');
  const [editStatus, setEditStatus] = useState<ApprovalStatus>('APPROVED');

  const fileInputRef = useRef<HTMLInputElement>(null);
  const { showToast } = useNotification();

  useEffect(() => {
    creativeService.getCreatives().then(setCreatives);
  }, []);

  const handleFileChange = (file: File) => {
    setSelectedFile(file);
    const objectUrl = URL.createObjectURL(file);
    setPreviewUrl(objectUrl);

    if (!assetName) {
      const nameWithoutExt = file.name.substring(0, file.name.lastIndexOf('.')) || file.name;
      setAssetName(nameWithoutExt);
    }

    if (file.type.startsWith('video/') || file.name.endsWith('.mp4') || file.name.endsWith('.webm')) {
      setAssetFormat('Video Pre-roll');
      setAssetDimensions('16:9 HD Video');
    } else if (file.name.endsWith('.zip')) {
      setAssetFormat('HTML5 Rich Media');
      setAssetDimensions('Responsive 3D');
    } else {
      setAssetFormat('Display Banner');
      setAssetDimensions('1200x628');
    }
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      handleFileChange(e.dataTransfer.files[0]);
    }
  };

  const handleUploadSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!assetName.trim()) return;

    try {
      const finalUrl = previewUrl || undefined;
      const newAsset = await creativeService.uploadCreative(
        assetName,
        assetFormat,
        assetDimensions,
        finalUrl,
        {
          scheduleType,
          dailyRunHours,
          startDate,
          endDate,
          dailyBudget,
          advertiserName
        }
      );
      setCreatives((prev) => [newAsset, ...prev]);
      showToast(
        'Submitted for Admin Approval',
        `Ad '${assetName}' submitted with status PENDING for Admin Review.`,
        'info'
      );
      
      setUploadModalOpen(false);
      setAssetName('');
      setSelectedFile(null);
      setPreviewUrl('');
    } catch {
      showToast('Upload Error', 'Failed to upload creative asset.', 'error');
    }
  };

  const handleOpenEditModal = (creative: AdCreative) => {
    setSelectedCreative(creative);
    setEditName(creative.name);
    setEditFormat(creative.format);
    setEditDimensions(creative.dimensions);
    setEditStatus(creative.status);
    setEditModalOpen(true);
  };

  const handleEditSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedCreative) return;

    try {
      const updated = await creativeService.updateCreative(selectedCreative.id, {
        name: editName,
        format: editFormat,
        dimensions: editDimensions,
        status: editStatus
      });
      setCreatives(creatives.map((c) => (c.id === updated.id ? updated : c)));
      showToast('Creative Updated', `Saved changes for '${editName}'.`, 'success');
      setEditModalOpen(false);
    } catch {
      showToast('Update Error', 'Failed to update creative asset.', 'error');
    }
  };

  const handleDeleteCreative = async (id: string, name: string) => {
    if (!window.confirm(`Are you sure you want to delete '${name}'?`)) return;

    try {
      await creativeService.deleteCreative(id);
      setCreatives(creatives.filter((c) => c.id !== id));
      showToast('Creative Deleted', `Removed '${name}' from library.`, 'info');
    } catch {
      showToast('Delete Error', 'Failed to delete creative asset.', 'error');
    }
  };

  const handleOpenPreviewModal = (creative: AdCreative) => {
    setSelectedCreative(creative);
    setPreviewModalOpen(true);
  };

  const filteredCreatives = creatives.filter((c) => {
    const matchesTab =
      activeTab === 'All' ||
      (activeTab === 'Display' && c.format.includes('Banner')) ||
      (activeTab === 'Video' && c.format.includes('Video')) ||
      (activeTab === 'HTML5' && c.format.includes('HTML5')) ||
      (activeTab === 'Native' && c.format.includes('Native'));

    const matchesStatus = statusFilter === 'ALL' || c.status === statusFilter;

    const matchesSearch =
      c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.id.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.format.toLowerCase().includes(searchQuery.toLowerCase());

    return matchesTab && matchesStatus && matchesSearch;
  });

  const totalAssets = creatives.length;
  const approvedAssets = creatives.filter((c) => c.status === 'APPROVED').length;
  const avgCtr = (
    creatives.reduce((acc, curr) => acc + curr.ctr, 0) / (creatives.length || 1)
  ).toFixed(2);
  const avgCpm = (
    creatives.reduce((acc, curr) => acc + curr.cpm, 0) / (creatives.length || 1)
  ).toFixed(2);

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      {/* Header Bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface flex items-center gap-2">
            <ImageIcon className="w-6 h-6 text-primary" /> Ad Creative Asset Library
          </h1>
          <p className="text-xs text-secondary mt-1">Manage, preview, inspect, edit, and upload video pre-rolls, banners, and HTML5 assets.</p>
        </div>
        <button
          onClick={() => setUploadModalOpen(true)}
          className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm flex items-center gap-2 cursor-pointer"
        >
          <Upload className="w-4 h-4" /> Upload New Asset
        </button>
      </div>

      {/* KPI Stats Summary Bar */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-white p-4 rounded-xl border border-outline-variant space-y-1">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Total Creatives</span>
            <Layers className="w-4 h-4 text-primary" />
          </div>
          <p className="text-2xl font-extrabold font-mono text-on-surface">{totalAssets}</p>
          <p className="text-[10px] text-outline">Across all format categories</p>
        </div>

        <div className="bg-white p-4 rounded-xl border border-outline-variant space-y-1">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Approved Assets</span>
            <CheckCircle2 className="w-4 h-4 text-emerald-600" />
          </div>
          <p className="text-2xl font-extrabold font-mono text-on-surface">{approvedAssets}</p>
          <p className="text-[10px] text-emerald-600 font-bold">100% Ready for RTB Bidding</p>
        </div>

        <div className="bg-white p-4 rounded-xl border border-outline-variant space-y-1">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Average CTR</span>
            <TrendingUp className="w-4 h-4 text-blue-600" />
          </div>
          <p className="text-2xl font-extrabold font-mono text-on-surface">{avgCtr}%</p>
          <p className="text-[10px] text-outline">Industry benchmark: 2.10%</p>
        </div>

        <div className="bg-white p-4 rounded-xl border border-outline-variant space-y-1">
          <div className="flex items-center justify-between text-xs text-secondary">
            <span className="font-bold uppercase tracking-wider">Average CPM</span>
            <Sparkles className="w-4 h-4 text-amber-500" />
          </div>
          <p className="text-2xl font-extrabold font-mono text-on-surface">${avgCpm}</p>
          <p className="text-[10px] text-outline">Optimized auction clears</p>
        </div>
      </div>

      {/* Toolbar: Category Tabs, Search Bar, and Status Filter */}
      <div className="bg-white rounded-2xl border border-outline-variant p-4 space-y-4 shadow-sm">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          {/* Format Tabs */}
          <div className="flex items-center gap-1.5 overflow-x-auto text-xs font-semibold text-secondary">
            {['All', 'Display', 'Video', 'HTML5', 'Native'].map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`px-3.5 py-1.5 rounded-xl transition-all ${
                  activeTab === tab
                    ? 'bg-primary text-white font-bold shadow-sm'
                    : 'bg-slate-50 border border-slate-200 text-secondary hover:bg-slate-100'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>

          <div className="flex items-center gap-3">
            {/* Status Filter Dropdown */}
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs font-semibold text-secondary outline-none"
            >
              <option value="ALL">All Statuses</option>
              <option value="APPROVED">Approved Only</option>
              <option value="PENDING">Pending Approval</option>
              <option value="REJECTED">Rejected</option>
            </select>

            {/* Live Search Input */}
            <div className="relative w-48 sm:w-64">
              <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Search creatives..."
                className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/20"
              />
            </div>
          </div>
        </div>
      </div>

      {/* Grid of Creative Cards */}
      {filteredCreatives.length === 0 ? (
        <div className="py-16 text-center text-xs text-secondary space-y-2 bg-white rounded-2xl border border-slate-200">
          <ImageIcon className="w-8 h-8 text-outline mx-auto" />
          <p className="font-bold text-on-surface">No creative assets found</p>
          <p className="text-[11px]">Try adjusting your search criteria or upload a new asset.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
          {filteredCreatives.map((c) => {
            const isVideo =
              c.format === 'Video Pre-roll' ||
              c.imageUrl.includes('video') ||
              (c.imageUrl.startsWith('blob:') && selectedFile?.type.startsWith('video'));

            return (
              <div
                key={c.id}
                className="bg-white p-4 rounded-2xl border border-outline-variant hover:border-primary transition-all space-y-3 shadow-sm group flex flex-col justify-between"
              >
                <div className="space-y-3">
                  {/* Media Frame */}
                  <div className="aspect-video bg-slate-100 rounded-xl overflow-hidden relative group/media">
                    {isVideo ? (
                      <video src={c.imageUrl} controls className="w-full h-full object-cover" />
                    ) : (
                      <img
                        src={c.imageUrl}
                        alt={c.name}
                        className="w-full h-full object-cover group-hover:scale-105 transition-transform"
                      />
                    )}
                    <span className="absolute top-2 right-2 bg-black/70 text-white text-[10px] px-2 py-0.5 rounded font-mono">
                      {c.dimensions}
                    </span>
                    <button
                      onClick={() => handleOpenPreviewModal(c)}
                      className="absolute inset-0 bg-black/40 opacity-0 group-hover/media:opacity-100 transition-opacity flex items-center justify-center text-white text-xs font-bold gap-1 cursor-pointer"
                    >
                      <Maximize2 className="w-4 h-4" /> Fullscreen Preview
                    </button>
                  </div>

                  {/* Details Header */}
                  <div className="flex items-start justify-between">
                    <div>
                      <h4 className="font-bold text-sm text-on-surface truncate max-w-[180px]">{c.name}</h4>
                      <p className="text-[10px] text-secondary font-mono mt-0.5">ID: {c.id}</p>
                    </div>
                    <span
                      className={`px-2 py-0.5 rounded-full text-[10px] font-bold border shrink-0 ${
                        c.status === 'APPROVED'
                          ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                          : c.status === 'PENDING'
                          ? 'bg-amber-50 text-amber-700 border-amber-200'
                          : 'bg-rose-50 text-rose-700 border-rose-200'
                      }`}
                    >
                      {c.status}
                    </span>
                  </div>

                  {/* Format & Performance Bar */}
                  <div className="pt-2 border-t border-slate-100 flex items-center justify-between text-xs text-secondary font-mono">
                    <span className="flex items-center gap-1 font-sans text-on-surface">
                      {c.format === 'Video Pre-roll' ? <Video className="w-3.5 h-3.5 text-rose-500" /> : <ImageIcon className="w-3.5 h-3.5 text-primary" />}
                      {c.format}
                    </span>
                    <span>CTR: <strong className="text-on-surface">{c.ctr}%</strong></span>
                    <span>CPM: <strong className="text-on-surface">${c.cpm.toFixed(2)}</strong></span>
                  </div>
                </div>

                {/* Card Action Controls */}
                <div className="pt-3 border-t border-slate-100 flex items-center justify-between text-xs">
                  <div className="flex items-center gap-2">
                    <button
                      onClick={() => handleOpenEditModal(c)}
                      className="p-1.5 rounded-lg text-secondary hover:text-primary hover:bg-slate-100 transition-colors"
                      title="Edit Creative Asset"
                    >
                      <Edit2 className="w-4 h-4" />
                    </button>
                    <button
                      onClick={() => handleDeleteCreative(c.id, c.name)}
                      className="p-1.5 rounded-lg text-secondary hover:text-rose-600 hover:bg-rose-50 transition-colors"
                      title="Delete Asset"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                  <a
                    href={c.imageUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="text-[11px] font-bold text-primary hover:underline flex items-center gap-1"
                  >
                    <Download className="w-3.5 h-3.5" /> Download
                  </a>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Upload Modal */}
      <Modal isOpen={uploadModalOpen} onClose={() => setUploadModalOpen(false)} title="Upload Creative Image / Video Asset">
        <form onSubmit={handleUploadSubmit} className="space-y-4">
          <div
            onDragOver={(e) => e.preventDefault()}
            onDrop={handleDrop}
            onClick={() => fileInputRef.current?.click()}
            className="border-2 border-dashed border-primary/30 p-6 text-center rounded-2xl bg-blue-50/40 hover:bg-blue-50/70 transition-colors cursor-pointer space-y-2 relative overflow-hidden"
          >
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*,video/*,.zip"
              className="hidden"
              onChange={(e) => {
                if (e.target.files && e.target.files[0]) {
                  handleFileChange(e.target.files[0]);
                }
              }}
            />

            {previewUrl ? (
              <div className="space-y-2">
                {selectedFile?.type.startsWith('video/') ? (
                  <video src={previewUrl} controls className="max-h-40 mx-auto rounded-xl shadow-md" />
                ) : (
                  <img src={previewUrl} alt="Preview" className="max-h-40 mx-auto rounded-xl object-contain shadow-md" />
                )}
                <p className="text-xs font-bold text-primary font-mono">{selectedFile?.name}</p>
                <p className="text-[10px] text-secondary">Click or drop a different file to replace</p>
              </div>
            ) : (
              <>
                <div className="w-12 h-12 bg-primary/10 text-primary rounded-2xl flex items-center justify-center mx-auto">
                  <Upload className="w-6 h-6" />
                </div>
                <div>
                  <p className="text-xs font-bold text-on-surface">Click to browse or drop Image / Video file here</p>
                  <p className="text-[10px] text-secondary mt-1">Supports PNG, JPG, WebP, MP4, WebM, Zip up to 100MB</p>
                </div>
              </>
            )}
          </div>

          <div>
            <label className="block text-xs font-bold text-secondary uppercase mb-1">Asset Name</label>
            <input
              type="text"
              required
              value={assetName}
              onChange={(e) => setAssetName(e.target.value)}
              placeholder="e.g. Summer Air Max Side Banner"
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-bold text-secondary uppercase mb-1">Advertiser Org</label>
              <input
                type="text"
                required
                value={advertiserName}
                onChange={(e) => setAdvertiserName(e.target.value)}
                placeholder="e.g. Nike Global"
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs font-semibold outline-none"
              />
            </div>
            <div>
              <label className="block text-xs font-bold text-secondary uppercase mb-1">Daily Spend Limit (₹)</label>
              <input
                type="number"
                value={dailyBudget}
                onChange={(e) => setDailyBudget(Number(e.target.value))}
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2 text-xs font-mono outline-none"
              />
            </div>
          </div>

          <div className="space-y-2 p-3 bg-blue-50/50 rounded-xl border border-blue-100">
            <label className="block text-[11px] font-bold text-blue-900 uppercase">Ad Run Schedule Mode</label>
            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => setScheduleType('DAILY_RUN')}
                className={`py-2 px-3 rounded-lg text-xs font-bold transition-colors cursor-pointer border ${
                  scheduleType === 'DAILY_RUN'
                    ? 'bg-blue-600 text-white border-blue-600'
                    : 'bg-white text-secondary border-slate-200'
                }`}
              >
                ⚡ Daily Run
              </button>
              <button
                type="button"
                onClick={() => setScheduleType('SPECIFIC_PERIOD')}
                className={`py-2 px-3 rounded-lg text-xs font-bold transition-colors cursor-pointer border ${
                  scheduleType === 'SPECIFIC_PERIOD'
                    ? 'bg-indigo-600 text-white border-indigo-600'
                    : 'bg-white text-secondary border-slate-200'
                }`}
              >
                📅 Specific Period
              </button>
            </div>

            {scheduleType === 'DAILY_RUN' ? (
              <div className="pt-2">
                <label className="block text-[10px] font-bold text-secondary uppercase mb-1">Active Hours</label>
                <select
                  value={dailyRunHours}
                  onChange={(e) => setDailyRunHours(e.target.value)}
                  className="w-full bg-white border border-slate-200 rounded-lg px-3 py-1.5 text-xs font-semibold"
                >
                  <option value="24/7 Continuous">24/7 Continuous (All Day)</option>
                  <option value="08:00 - 22:00">08:00 - 22:00 (Peak Daytime)</option>
                  <option value="09:00 - 21:00">09:00 - 21:00 (Business Hours)</option>
                  <option value="18:00 - 24:00">18:00 - 24:00 (Evening Prime)</option>
                </select>
              </div>
            ) : (
              <div className="grid grid-cols-2 gap-2 pt-2">
                <div>
                  <label className="block text-[10px] font-bold text-secondary uppercase mb-1">Start Date</label>
                  <input
                    type="date"
                    value={startDate}
                    onChange={(e) => setStartDate(e.target.value)}
                    className="w-full bg-white border border-slate-200 rounded-lg px-2 py-1 text-xs font-mono"
                  />
                </div>
                <div>
                  <label className="block text-[10px] font-bold text-secondary uppercase mb-1">End Date</label>
                  <input
                    type="date"
                    value={endDate}
                    onChange={(e) => setEndDate(e.target.value)}
                    className="w-full bg-white border border-slate-200 rounded-lg px-2 py-1 text-xs font-mono"
                  />
                </div>
              </div>
            )}
          </div>

          <button
            type="submit"
            className="w-full bg-primary text-white font-bold text-xs py-3 rounded-xl hover:bg-primary-container transition-colors shadow-md cursor-pointer mt-2"
          >
            Submit Ad Creative for Admin Approval
          </button>
        </form>
      </Modal>

      {/* Edit Modal */}
      <Modal isOpen={editModalOpen} onClose={() => setEditModalOpen(false)} title="Edit Creative Asset Details">
        <form onSubmit={handleEditSubmit} className="space-y-4">
          <div>
            <label className="block text-xs font-bold text-secondary uppercase mb-1">Asset Name</label>
            <input
              type="text"
              required
              value={editName}
              onChange={(e) => setEditName(e.target.value)}
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-bold text-secondary uppercase mb-1">Format Category</label>
              <select
                value={editFormat}
                onChange={(e) => setEditFormat(e.target.value as AdCreative['format'])}
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              >
                <option value="Display Banner">Display Banner</option>
                <option value="Video Pre-roll">Video Pre-roll</option>
                <option value="HTML5 Rich Media">HTML5 Rich Media</option>
                <option value="Native Card">Native Card</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-bold text-secondary uppercase mb-1">Dimensions</label>
              <input
                type="text"
                value={editDimensions}
                onChange={(e) => setEditDimensions(e.target.value)}
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono outline-none focus:ring-2 focus:ring-primary/20"
              />
            </div>
          </div>

          <div>
            <label className="block text-xs font-bold text-secondary uppercase mb-1">Approval Status</label>
            <select
              value={editStatus}
              onChange={(e) => setEditStatus(e.target.value as 'APPROVED' | 'PENDING' | 'REJECTED')}
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-medium outline-none"
            >
              <option value="APPROVED">APPROVED (Active for RTB)</option>
              <option value="PENDING">PENDING (In Review)</option>
              <option value="REJECTED">REJECTED</option>
            </select>
          </div>

          <button
            type="submit"
            className="w-full bg-primary text-white font-bold text-xs py-3 rounded-xl hover:bg-primary-container transition-colors shadow-md cursor-pointer mt-2"
          >
            Save Changes
          </button>
        </form>
      </Modal>

      {/* Fullscreen Preview Modal */}
      <Modal isOpen={previewModalOpen} onClose={() => setPreviewModalOpen(false)} title={`Creative Preview: ${selectedCreative?.name}`}>
        {selectedCreative && (
          <div className="space-y-4">
            <div className="bg-slate-900 rounded-2xl overflow-hidden flex items-center justify-center p-2 min-h-[260px]">
              {selectedCreative.format === 'Video Pre-roll' || selectedCreative.imageUrl.includes('video') ? (
                <video src={selectedCreative.imageUrl} controls autoPlay className="max-h-96 w-full rounded-xl" />
              ) : (
                <img src={selectedCreative.imageUrl} alt={selectedCreative.name} className="max-h-96 object-contain rounded-xl" />
              )}
            </div>

            <div className="grid grid-cols-3 gap-2 text-xs font-mono bg-slate-50 p-3 rounded-xl border border-slate-200">
              <div><span className="text-secondary text-[10px] block">SPEC DIMENSIONS</span><strong>{selectedCreative.dimensions}</strong></div>
              <div><span className="text-secondary text-[10px] block">FORMAT</span><strong>{selectedCreative.format}</strong></div>
              <div><span className="text-secondary text-[10px] block">STATUS</span><strong className="text-emerald-700">{selectedCreative.status}</strong></div>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
};
