import React, { useState } from 'react';
import { Save, Plus, X, CheckCircle2, Hash, MapPin } from 'lucide-react';
import { useNotification } from '../context/NotificationContext';

export const AudienceBuilder: React.FC = () => {
  const [segmentName, setSegmentName] = useState('High-Intent Athletic Buyers - US & EU');
  const [tags, setTags] = useState<string[]>(['Marathon Runners', 'Athletic Apparel', 'Fitness Apps']);
  const [pinCodes, setPinCodes] = useState<string[]>(['90210', '10001', '94105', 'SW1A 1AA']);
  const [newTagInput, setNewTagInput] = useState('');
  const [newPinInput, setNewPinInput] = useState('');
  const { showToast } = useNotification();

  const handleAddTag = (e: React.KeyboardEvent | React.MouseEvent) => {
    if (('key' in e && e.key !== 'Enter') || !newTagInput.trim()) return;
    e.preventDefault();
    if (!tags.includes(newTagInput.trim())) {
      setTags([...tags, newTagInput.trim()]);
    }
    setNewTagInput('');
  };

  const handleRemoveTag = (tagToRemove: string) => {
    setTags(tags.filter((t) => t !== tagToRemove));
  };

  const handleAddPinCode = (e: React.KeyboardEvent | React.MouseEvent) => {
    if (('key' in e && e.key !== 'Enter') || !newPinInput.trim()) return;
    e.preventDefault();
    const pin = newPinInput.trim().toUpperCase();
    if (!pinCodes.includes(pin)) {
      setPinCodes([...pinCodes, pin]);
    }
    setNewPinInput('');
  };

  const handleRemovePinCode = (pinToRemove: string) => {
    setPinCodes(pinCodes.filter((p) => p !== pinToRemove));
  };

  const handleSave = () => {
    showToast('Audience Segment Saved', `Saved segment '${segmentName}' with ${tags.length} tags and ${pinCodes.length} PIN codes.`, 'success');
  };

  const calculatedReach = Math.max(800000, tags.length * 1200000 + pinCodes.length * 450000);

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface">Audience Segment Builder</h1>
          <p className="text-xs text-secondary mt-1">Demographic targeting, interest tags, hyper-local PIN/Postal code targeting, and real-time reach calculation.</p>
        </div>
        <button
          onClick={handleSave}
          className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm flex items-center gap-2 cursor-pointer"
        >
          <Save className="w-4 h-4" /> Save Audience Segment
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Form Inputs */}
        <div className="lg:col-span-2 bg-white p-6 rounded-2xl border border-outline-variant space-y-6 shadow-sm">
          <div className="space-y-2">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Segment Name</label>
            <input
              type="text"
              value={segmentName}
              onChange={(e) => setSegmentName(e.target.value)}
              className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-primary/20 outline-none font-medium"
            />
          </div>

          {/* Hyper-Local PIN / Postal Code Targeting Section */}
          <div className="space-y-2">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider flex items-center gap-1.5">
              <Hash className="w-4 h-4 text-primary" /> Target PIN Codes / Postal / Zip Codes
            </label>
            <p className="text-[11px] text-secondary">Enter specific 5-6 digit PIN codes or postal codes for hyper-local ad delivery.</p>
            <div className="flex flex-wrap items-center gap-2 p-3 bg-surface-container-low border border-outline-variant rounded-xl min-h-[56px]">
              {pinCodes.map((pin) => (
                <span
                  key={pin}
                  className="bg-indigo-600 text-white text-xs px-3 py-1 rounded-full flex items-center gap-1.5 font-mono font-bold animate-in zoom-in-95 duration-150"
                >
                  #{pin}
                  <X className="w-3 h-3 cursor-pointer hover:opacity-80" onClick={() => handleRemovePinCode(pin)} />
                </span>
              ))}
              <div className="flex items-center gap-1">
                <input
                  type="text"
                  value={newPinInput}
                  onChange={(e) => setNewPinInput(e.target.value)}
                  onKeyDown={handleAddPinCode}
                  placeholder="+ Add PIN / Zip code..."
                  className="bg-transparent text-xs font-mono border-none outline-none focus:ring-0 text-on-surface px-2 py-1"
                />
                {newPinInput.trim() && (
                  <button
                    type="button"
                    onClick={handleAddPinCode}
                    className="p-1 rounded-md bg-indigo-600 text-white hover:bg-indigo-700 cursor-pointer"
                  >
                    <Plus className="w-3 h-3" />
                  </button>
                )}
              </div>
            </div>
          </div>

          {/* Interest & Behavioral Tags Builder */}
          <div className="space-y-2">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider flex items-center gap-1.5">
              <MapPin className="w-4 h-4 text-primary" /> Interest & Behavioral Tags
            </label>
            <div className="flex flex-wrap items-center gap-2 p-3 bg-surface-container-low border border-outline-variant rounded-xl min-h-[56px]">
              {tags.map((tag) => (
                <span
                  key={tag}
                  className="bg-primary text-white text-xs px-3 py-1 rounded-full flex items-center gap-1.5 font-semibold animate-in zoom-in-95 duration-150"
                >
                  {tag}
                  <X className="w-3 h-3 cursor-pointer hover:opacity-80" onClick={() => handleRemoveTag(tag)} />
                </span>
              ))}
              <div className="flex items-center gap-1">
                <input
                  type="text"
                  value={newTagInput}
                  onChange={(e) => setNewTagInput(e.target.value)}
                  onKeyDown={handleAddTag}
                  placeholder="+ Add interest tag..."
                  className="bg-transparent text-xs border-none outline-none focus:ring-0 text-on-surface px-2 py-1"
                />
                {newTagInput.trim() && (
                  <button
                    type="button"
                    onClick={handleAddTag}
                    className="p-1 rounded-md bg-primary text-white hover:bg-primary-container cursor-pointer"
                  >
                    <Plus className="w-3 h-3" />
                  </button>
                )}
              </div>
            </div>
          </div>
        </div>

        {/* Live Audience Reach Gauge */}
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-4 shadow-sm">
          <h3 className="text-xs font-bold text-on-surface uppercase tracking-wider">Estimated Audience Reach</h3>
          <div className="text-4xl font-extrabold text-primary font-mono">{calculatedReach.toLocaleString()}</div>
          <p className="text-xs text-emerald-600 font-semibold flex items-center gap-1">
            <CheckCircle2 className="w-4 h-4" /> High Reach Accuracy Confidence
          </p>
          <div className="pt-4 border-t border-slate-100 space-y-2.5 text-xs text-secondary">
            <div className="flex justify-between"><span>Age Range:</span><strong className="text-on-surface">18 - 44</strong></div>
            <div className="flex justify-between"><span>Gender:</span><strong className="text-on-surface">All Genders</strong></div>
            <div className="flex justify-between"><span>Target PINs:</span><strong className="text-indigo-600 font-mono">{pinCodes.length} PIN Codes</strong></div>
            <div className="flex justify-between"><span>Geography:</span><strong className="text-on-surface">US, UK, DE, FR</strong></div>
          </div>
        </div>
      </div>
    </div>
  );
};
