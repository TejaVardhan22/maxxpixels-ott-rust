import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Eye,
  MousePointerClick,
  ShoppingCart,
  Smartphone,
  Check,
  Sparkles,
  MapPin,
  Laptop,
  Tv,
  ArrowRight,
  ArrowLeft,
  X,
  Plus,
  Hash
} from 'lucide-react';
import { campaignService } from '../services/campaignService';
import { creativeService } from '../services/creativeService';
import { AdCreative } from '../types';
import { useNotification } from '../context/NotificationContext';

const campaignSchema = z.object({
  name: z.string().min(3, 'Campaign name must be at least 3 characters long'),
  advertiserName: z.string().min(2, 'Advertiser name is required'),
  advertiserEmail: z.string().email('Please enter a valid advertiser contact email'),
  objective: z.enum(['Brand Awareness', 'Traffic & Clicks', 'Conversions', 'App Installs']),
  category: z.string().min(2, 'Category is required'),

  // Step 2 Demographics & Targeting
  ageMin: z.number().min(13).max(65),
  ageMax: z.number().min(18).max(65),
  gender: z.enum(['All Genders', 'Male Only', 'Female Only']),
  audienceSegment: z.string(),

  // Step 3 Creatives
  headline: z.string().min(3, 'Ad headline is required'),
  destinationUrl: z.string().url('Please enter a valid landing page URL'),

  // Step 4 Run Schedule, Ad Plan & Bidding
  scheduleType: z.enum(['DAILY_RUN', 'SPECIFIC_PERIOD']),
  dailyRunHours: z.string().optional(),
  biddingStrategy: z.enum(['Target CPA', 'Maximum Conversions', 'Target ROAS', 'Manual CPM Floor']),
  targetCpa: z.number().min(0.50),
  dailyBudget: z.number().min(500, 'Minimum daily budget is ₹500'),
  totalBudget: z.number().optional(),
  adQuantity: z.number().min(100, 'Minimum 100 ads quantity required'),
  planName: z.string(),
  startDate: z.string().min(1, 'Start date is required'),
  endDate: z.string().optional(),
});

type CampaignFormData = z.infer<typeof campaignSchema>;

export const CampaignCreator: React.FC = () => {
  const [step, setStep] = useState(1);
  const [locations, setLocations] = useState<string[]>(['India', 'United States', 'United Kingdom']);
  const [pinCodes, setPinCodes] = useState<string[]>(['110001', '400001', '560001']);
  const [newLocation, setNewLocation] = useState('');
  const [newPinInput, setNewPinInput] = useState('');
  const [devices, setDevices] = useState<string[]>(['Desktop', 'Mobile iOS', 'Mobile Android']);
  const [availableCreatives, setAvailableCreatives] = useState<AdCreative[]>([]);
  const [selectedCreativeId, setSelectedCreativeId] = useState<string>('');

  const navigate = useNavigate();
  const { showToast } = useNotification();

  useEffect(() => {
    creativeService.getCreatives().then((creatives) => {
      setAvailableCreatives(creatives);
      if (creatives.length > 0) {
        setSelectedCreativeId(creatives[0].id);
      }
    });
  }, []);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    trigger,
    formState: { errors, isSubmitting }
  } = useForm<CampaignFormData>({
    resolver: zodResolver(campaignSchema),
    defaultValues: {
      name: 'Summer Air Max Global Tour 2026',
      advertiserName: 'Nike Global Media',
      advertiserEmail: 'ads@nike.com',
      objective: 'Conversions',
      category: 'E-Commerce Retail',
      ageMin: 18,
      ageMax: 44,
      gender: 'All Genders',
      audienceSegment: 'High-Intent Athletic Buyers',
      headline: 'Unleash Maximum Speed & Cushioning with Nike Air Max',
      destinationUrl: 'https://www.nike.com/air-max-2026',
      scheduleType: 'DAILY_RUN',
      dailyRunHours: '08:00 - 23:00',
      biddingStrategy: 'Target CPA',
      targetCpa: 250,
      dailyBudget: 5000,
      totalBudget: 50000,
      adQuantity: 10000,
      planName: '10,000 Ads Plan',
      startDate: new Date().toISOString().split('T')[0],
      endDate: '2026-08-31'
    }
  });

  const selectedObjective = watch('objective');
  const dailyBudget = watch('dailyBudget');
  const scheduleType = watch('scheduleType');
  const adQuantity = watch('adQuantity');
  const planName = watch('planName');
  const dailyRunHours = watch('dailyRunHours');
  const advertiserName = watch('advertiserName');

  const estimatedReach = Math.floor(dailyBudget * 240);
  const estimatedClicks = Math.floor(estimatedReach * 0.034);

  const handleAddLocation = (e: React.KeyboardEvent | React.MouseEvent) => {
    if (('key' in e && e.key !== 'Enter') || !newLocation.trim()) return;
    e.preventDefault();
    if (!locations.includes(newLocation.trim())) {
      setLocations([...locations, newLocation.trim()]);
    }
    setNewLocation('');
  };

  const handleRemoveLocation = (loc: string) => {
    setLocations(locations.filter((l) => l !== loc));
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

  const handleRemovePinCode = (pin: string) => {
    setPinCodes(pinCodes.filter((p) => p !== pin));
  };

  const toggleDevice = (dev: string) => {
    if (devices.includes(dev)) {
      if (devices.length > 1) {
        setDevices(devices.filter((d) => d !== dev));
      }
    } else {
      setDevices([...devices, dev]);
    }
  };

  const handleNextStep = async () => {
    let isValid = false;
    if (step === 1) {
      isValid = await trigger(['name', 'advertiserName', 'advertiserEmail', 'category', 'objective']);
    } else if (step === 2) {
      isValid = await trigger(['ageMin', 'ageMax', 'gender', 'audienceSegment']);
    } else if (step === 3) {
      isValid = await trigger(['headline', 'destinationUrl']);
    }

    if (isValid || step === 4) {
      setStep((s) => Math.min(4, s + 1));
    } else {
      showToast('Validation Error', 'Please complete required fields on this step.', 'warning');
    }
  };

  const onSubmit = async (data: CampaignFormData) => {
    try {
      await campaignService.createCampaign({
        name: data.name,
        advertiserName: data.advertiserName,
        advertiserEmail: data.advertiserEmail,
        objective: data.objective,
        dailyBudget: data.dailyBudget,
        totalBudget: data.totalBudget,
        scheduleType: data.scheduleType,
        dailyRunHours: data.dailyRunHours,
        startDate: data.startDate,
        endDate: data.endDate
      });
      showToast(
        'Submitted to Admin for Approval!',
        `Campaign '${data.name}' submitted to Admin Queue with status PENDING.`,
        'info'
      );
      navigate('/ad-approvals');
    } catch {
      showToast('Submission Error', 'Failed to submit campaign for approval.', 'error');
    }
  };

  return (
    <div className="max-w-5xl mx-auto space-y-6">
      {/* Header Bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface">Guided Campaign Creator</h1>
          <p className="text-xs text-secondary mt-1">Configure objectives, targeting parameters, creative assets, and daily budgets.</p>
        </div>
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={() => {
              showToast('Draft Saved', 'Campaign draft saved to local memory.');
            }}
            className="px-4 py-2 bg-slate-100 text-secondary text-xs font-semibold rounded-xl hover:bg-slate-200 transition-all cursor-pointer"
          >
            Save Draft
          </button>
          <button
            type="button"
            onClick={handleSubmit(onSubmit)}
            disabled={isSubmitting}
            className="bg-primary text-white text-xs font-bold px-6 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center gap-2 cursor-pointer disabled:opacity-50"
          >
            {isSubmitting ? 'Publishing...' : 'Publish Campaign'}
          </button>
        </div>
      </div>

      {/* Step Indicators */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-3 text-center text-xs font-bold">
        {[
          { num: 1, label: '1. Objective & Setup' },
          { num: 2, label: '2. Target Audience' },
          { num: 3, label: '3. Creative Assets' },
          { num: 4, label: '4. Budget & Review' },
        ].map((st) => (
          <button
            key={st.num}
            type="button"
            onClick={() => setStep(st.num)}
            className={`p-3 rounded-xl flex items-center justify-center gap-2 transition-all cursor-pointer ${
              step === st.num
                ? 'bg-primary text-white shadow-sm font-bold'
                : 'bg-white border border-outline-variant text-secondary hover:bg-slate-50'
            }`}
          >
            <span className={`w-5 h-5 rounded-full flex items-center justify-center text-[10px] ${
              step === st.num ? 'bg-white/20 text-white' : 'bg-slate-100 text-secondary'
            }`}>
              {st.num}
            </span>
            {st.label}
          </button>
        ))}
      </div>

      {/* Form Body */}
      <form onSubmit={handleSubmit(onSubmit)} className="bg-white p-6 md:p-8 rounded-2xl border border-outline-variant space-y-6 shadow-sm">
        
        {/* STEP 1: OBJECTIVES & SETUP */}
        {step === 1 && (
          <div className="space-y-6 animate-in fade-in duration-200">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Campaign Name</label>
                <input
                  {...register('name')}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-primary/20 outline-none font-medium"
                />
                {errors.name && <p className="text-xs text-rose-600 font-semibold">{errors.name.message}</p>}
              </div>

              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Campaign Industry / Category</label>
                <select
                  {...register('category')}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-primary/20 outline-none font-medium"
                >
                  <option value="E-Commerce Retail">E-Commerce & Retail</option>
                  <option value="Mobile Application">Mobile Application Growth</option>
                  <option value="B2B Enterprise Services">B2B Enterprise Services</option>
                  <option value="Financial Technology">Financial Technology</option>
                </select>
              </div>
            </div>

            <div className="space-y-3">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider block">Campaign Objective</label>
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                {[
                  { title: 'Brand Awareness', desc: 'Maximize impressions and broad reach.', icon: Eye },
                  { title: 'Traffic & Clicks', desc: 'Drive qualified visitors to e-commerce store.', icon: MousePointerClick },
                  { title: 'Conversions', desc: 'Optimize bids for sales and high ROAS.', icon: ShoppingCart },
                  { title: 'App Installs', desc: 'Promote mobile application downloads.', icon: Smartphone },
                ].map((obj) => {
                  const Icon = obj.icon;
                  const isSelected = selectedObjective === obj.title;
                  return (
                    <div
                      key={obj.title}
                      onClick={() => setValue('objective', obj.title as CampaignFormData['objective'])}
                      className={`p-5 rounded-xl border-2 cursor-pointer transition-all space-y-2 ${
                        isSelected
                          ? 'border-primary bg-blue-50/50 shadow-sm'
                          : 'border-outline-variant bg-white hover:border-primary/50'
                      }`}
                    >
                      <Icon className={`w-6 h-6 ${isSelected ? 'text-primary' : 'text-secondary'}`} />
                      <h4 className="font-bold text-sm text-on-surface">{obj.title}</h4>
                      <p className="text-xs text-secondary leading-relaxed">{obj.desc}</p>
                      {isSelected && (
                        <span className="inline-flex items-center gap-1 text-[10px] font-bold text-primary">
                          <Check className="w-3.5 h-3.5" /> Selected
                        </span>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        )}

        {/* STEP 2: TARGET AUDIENCE & DEMOGRAPHICS */}
        {step === 2 && (
          <div className="space-y-6 animate-in fade-in duration-200">
            <div className="space-y-2">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider flex items-center gap-1.5">
                <MapPin className="w-4 h-4 text-primary" /> Target Geographical Countries / Cities
              </label>
              <div className="flex flex-wrap items-center gap-2 p-3 bg-surface-container-low border border-outline-variant rounded-xl min-h-[52px]">
                {locations.map((loc) => (
                  <span key={loc} className="bg-primary text-white text-xs px-3 py-1 rounded-full flex items-center gap-1.5 font-semibold">
                    {loc}
                    <X className="w-3 h-3 cursor-pointer hover:opacity-80" onClick={() => handleRemoveLocation(loc)} />
                  </span>
                ))}
                <div className="flex items-center gap-1">
                  <input
                    type="text"
                    value={newLocation}
                    onChange={(e) => setNewLocation(e.target.value)}
                    onKeyDown={handleAddLocation}
                    placeholder="+ Add Country or City..."
                    className="bg-transparent text-xs border-none outline-none focus:ring-0 text-on-surface px-2 py-1"
                  />
                  {newLocation.trim() && (
                    <button type="button" onClick={handleAddLocation} className="p-1 rounded-md bg-primary text-white cursor-pointer">
                      <Plus className="w-3 h-3" />
                    </button>
                  )}
                </div>
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider flex items-center gap-1.5">
                <Hash className="w-4 h-4 text-indigo-600" /> Target PIN / Postal / Zip Codes
              </label>
              <div className="flex flex-wrap items-center gap-2 p-3 bg-surface-container-low border border-outline-variant rounded-xl min-h-[52px]">
                {pinCodes.map((pin) => (
                  <span key={pin} className="bg-indigo-600 text-white text-xs px-3 py-1 rounded-full flex items-center gap-1.5 font-mono font-bold">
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
                    placeholder="+ Add PIN/Zip Code..."
                    className="bg-transparent text-xs font-mono border-none outline-none focus:ring-0 text-on-surface px-2 py-1"
                  />
                  {newPinInput.trim() && (
                    <button type="button" onClick={handleAddPinCode} className="p-1 rounded-md bg-indigo-600 text-white cursor-pointer">
                      <Plus className="w-3 h-3" />
                    </button>
                  )}
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div className="space-y-1">
                <label className="text-xs font-bold text-secondary uppercase">Min Age</label>
                <select
                  {...register('ageMin', { valueAsNumber: true })}
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-medium outline-none"
                >
                  <option value={18}>18 Years</option>
                  <option value={21}>21 Years</option>
                  <option value={25}>25 Years</option>
                </select>
              </div>
              <div className="space-y-1">
                <label className="text-xs font-bold text-secondary uppercase">Max Age</label>
                <select
                  {...register('ageMax', { valueAsNumber: true })}
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-medium outline-none"
                >
                  <option value={35}>35 Years</option>
                  <option value={44}>44 Years</option>
                  <option value={55}>55 Years</option>
                  <option value={65}>65+ Years</option>
                </select>
              </div>
              <div className="space-y-1">
                <label className="text-xs font-bold text-secondary uppercase">Gender Targeting</label>
                <select
                  {...register('gender')}
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-medium outline-none"
                >
                  <option value="All Genders">All Genders</option>
                  <option value="Male Only">Male Only</option>
                  <option value="Female Only">Female Only</option>
                </select>
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider block">Target Devices</label>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                {[
                  { name: 'Desktop', icon: Laptop },
                  { name: 'Mobile iOS', icon: Smartphone },
                  { name: 'Mobile Android', icon: Smartphone },
                  { name: 'Connected TV', icon: Tv },
                ].map((d) => {
                  const Icon = d.icon;
                  const isChecked = devices.includes(d.name);
                  return (
                    <button
                      key={d.name}
                      type="button"
                      onClick={() => toggleDevice(d.name)}
                      className={`p-3 rounded-xl border text-xs font-bold flex items-center justify-center gap-2 transition-all cursor-pointer ${
                        isChecked
                          ? 'bg-blue-50 border-primary text-primary shadow-sm'
                          : 'bg-slate-50 border-slate-200 text-secondary hover:bg-slate-100'
                      }`}
                    >
                      <Icon className="w-4 h-4" />
                      <span>{d.name}</span>
                    </button>
                  );
                })}
              </div>
            </div>
          </div>
        )}

        {/* STEP 3: CREATIVE ASSETS & PLACEMENTS */}
        {step === 3 && (
          <div className="space-y-6 animate-in fade-in duration-200">
            <div className="space-y-2">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Select Primary Asset from Creative Library</label>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                {availableCreatives.map((c) => {
                  const isSelected = selectedCreativeId === c.id;
                  return (
                    <div
                      key={c.id}
                      onClick={() => setSelectedCreativeId(c.id)}
                      className={`p-3 rounded-xl border-2 cursor-pointer transition-all space-y-2 ${
                        isSelected ? 'border-primary bg-blue-50/50 shadow-sm' : 'border-slate-200 bg-white hover:border-primary/40'
                      }`}
                    >
                      <div className="aspect-video bg-slate-100 rounded-lg overflow-hidden relative">
                        <img src={c.imageUrl} alt={c.name} className="w-full h-full object-cover" />
                        <span className="absolute top-1.5 right-1.5 bg-black/70 text-white text-[9px] px-1.5 py-0.5 rounded font-mono">
                          {c.dimensions}
                        </span>
                      </div>
                      <div className="flex justify-between items-center text-xs">
                        <span className="font-bold text-on-surface truncate">{c.name}</span>
                        {isSelected && <Check className="w-4 h-4 text-primary shrink-0" />}
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>

            <div className="space-y-4 pt-2 border-t border-slate-100">
              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Ad Headline Text</label>
                <input
                  {...register('headline')}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-primary/20 outline-none font-medium"
                />
                {errors.headline && <p className="text-xs text-rose-600 font-semibold">{errors.headline.message}</p>}
              </div>

              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Landing Page Destination URL</label>
                <input
                  {...register('destinationUrl')}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm font-mono focus:ring-2 focus:ring-primary/20 outline-none"
                />
                {errors.destinationUrl && <p className="text-xs text-rose-600 font-semibold">{errors.destinationUrl.message}</p>}
              </div>
            </div>
          </div>
        )}

        {/* STEP 4: RUN SCHEDULE, BUDGET, BIDDING & FINAL REVIEW */}
        {step === 4 && (
          <div className="space-y-6 animate-in fade-in duration-200">
            {/* Advertiser Info Header */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 p-4 bg-slate-50 border border-slate-200 rounded-2xl">
              <div className="space-y-1.5">
                <label className="text-[11px] font-bold text-on-surface uppercase tracking-wider">Advertiser / Client Organization</label>
                <input
                  {...register('advertiserName')}
                  placeholder="e.g. Nike Global Media"
                  className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-semibold outline-none focus:border-primary"
                />
                {errors.advertiserName && <p className="text-[11px] text-rose-600 font-semibold">{errors.advertiserName.message}</p>}
              </div>

              <div className="space-y-1.5">
                <label className="text-[11px] font-bold text-on-surface uppercase tracking-wider">Advertiser Contact Email</label>
                <input
                  {...register('advertiserEmail')}
                  placeholder="e.g. ads@nike.com"
                  className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-mono outline-none focus:border-primary"
                />
                {errors.advertiserEmail && <p className="text-[11px] text-rose-600 font-semibold">{errors.advertiserEmail.message}</p>}
              </div>
            </div>

            {/* AD IMPRESSION PACKAGE & QUANTITY SELECTION */}
            <div className="space-y-3 p-5 bg-gradient-to-br from-slate-900 to-slate-800 text-white rounded-2xl shadow-md border border-slate-700">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-slate-700 pb-3">
                <div>
                  <span className="px-2.5 py-0.5 bg-emerald-500/20 text-emerald-300 text-[10px] font-bold uppercase rounded-md border border-emerald-500/30">
                    AD VOLUME PACKAGES
                  </span>
                  <h4 className="text-base font-black tracking-tight mt-1">Select Target Ad Impression Quantity</h4>
                  <p className="text-xs text-slate-300">
                    Choose an ad package or enter a custom ad quantity for your campaign.
                  </p>
                </div>
                <div className="text-right">
                  <span className="text-[10px] text-slate-400 font-mono uppercase block">Selected Ad Quantity</span>
                  <strong className="text-xl font-black text-amber-400 font-mono">
                    {(adQuantity || 10000).toLocaleString()} Ads
                  </strong>
                </div>
              </div>

              {/* Package Cards Grid */}
              <div className="grid grid-cols-1 sm:grid-cols-4 gap-3 pt-2">
                {/* 1,000 Ads */}
                <div
                  onClick={() => {
                    setValue('adQuantity', 1000);
                    setValue('planName', '1,000 Ads Plan');
                    setValue('totalBudget', 500);
                  }}
                  className={`p-3.5 rounded-xl border-2 cursor-pointer transition-all space-y-1 text-left ${
                    adQuantity === 1000
                      ? 'border-emerald-400 bg-emerald-950/60 text-white shadow-sm'
                      : 'border-slate-700 bg-slate-800/80 hover:border-slate-500 text-slate-300'
                  }`}
                >
                  <span className="px-2 py-0.5 bg-slate-700 text-[9px] font-bold rounded uppercase">Starter</span>
                  <h5 className="font-extrabold text-sm text-white">1,000 Ads</h5>
                  <p className="text-xs font-mono font-bold text-emerald-400">₹500</p>
                  <p className="text-[10px] text-slate-400">Quick local test flight</p>
                </div>

                {/* 10,000 Ads */}
                <div
                  onClick={() => {
                    setValue('adQuantity', 10000);
                    setValue('planName', '10,000 Ads Plan');
                    setValue('totalBudget', 4500);
                  }}
                  className={`p-3.5 rounded-xl border-2 cursor-pointer transition-all space-y-1 text-left relative ${
                    adQuantity === 10000
                      ? 'border-amber-400 bg-amber-950/60 text-white shadow-sm'
                      : 'border-slate-700 bg-slate-800/80 hover:border-slate-500 text-slate-300'
                  }`}
                >
                  <span className="px-2 py-0.5 bg-amber-500 text-slate-950 text-[9px] font-extrabold rounded uppercase">
                    Popular (10% OFF)
                  </span>
                  <h5 className="font-extrabold text-sm text-white">10,000 Ads</h5>
                  <p className="text-xs font-mono font-bold text-amber-400">₹4,500</p>
                  <p className="text-[10px] text-slate-400">Regional brand awareness</p>
                </div>

                {/* 50,000 Ads */}
                <div
                  onClick={() => {
                    setValue('adQuantity', 50000);
                    setValue('planName', '50,000 Ads Plan');
                    setValue('totalBudget', 20000);
                  }}
                  className={`p-3.5 rounded-xl border-2 cursor-pointer transition-all space-y-1 text-left ${
                    adQuantity === 50000
                      ? 'border-indigo-400 bg-indigo-950/60 text-white shadow-sm'
                      : 'border-slate-700 bg-slate-800/80 hover:border-slate-500 text-slate-300'
                  }`}
                >
                  <span className="px-2 py-0.5 bg-indigo-500 text-white text-[9px] font-extrabold rounded uppercase">
                    Enterprise (20% OFF)
                  </span>
                  <h5 className="font-extrabold text-sm text-white">50,000 Ads</h5>
                  <p className="text-xs font-mono font-bold text-indigo-300">₹20,000</p>
                  <p className="text-[10px] text-slate-400">High-volume RTB campaign</p>
                </div>

                {/* Custom Quantity */}
                <div
                  onClick={() => {
                    if (adQuantity === 1000 || adQuantity === 10000 || adQuantity === 50000) {
                      setValue('adQuantity', 2500);
                      setValue('planName', 'Custom Quantity Plan');
                    }
                  }}
                  className={`p-3.5 rounded-xl border-2 cursor-pointer transition-all space-y-1 text-left ${
                    adQuantity !== 1000 && adQuantity !== 10000 && adQuantity !== 50000
                      ? 'border-cyan-400 bg-cyan-950/60 text-white shadow-sm'
                      : 'border-slate-700 bg-slate-800/80 hover:border-slate-500 text-slate-300'
                  }`}
                >
                  <span className="px-2 py-0.5 bg-cyan-500 text-slate-950 text-[9px] font-extrabold rounded uppercase">
                    Custom Quantity
                  </span>
                  <h5 className="font-extrabold text-sm text-white">Custom Ads</h5>
                  <p className="text-xs font-mono font-bold text-cyan-300">₹0.50 / ad</p>
                  <p className="text-[10px] text-slate-400">Flexible quantity input</p>
                </div>
              </div>

              {/* Custom Quantity Stepper & Input */}
              {adQuantity !== 1000 && adQuantity !== 10000 && adQuantity !== 50000 && (
                <div className="p-3 bg-slate-800/90 border border-slate-700 rounded-xl space-y-2 mt-2">
                  <label className="text-[11px] font-bold text-slate-300 uppercase tracking-wider block">
                    Enter Exact Number of Ads (Quantity)
                  </label>
                  <div className="flex items-center gap-3">
                    <button
                      type="button"
                      onClick={() => {
                        const newQty = Math.max(100, (adQuantity || 500) - 500);
                        setValue('adQuantity', newQty);
                        setValue('planName', `Custom ${newQty.toLocaleString()} Ads Plan`);
                        setValue('totalBudget', Math.round(newQty * 0.45));
                      }}
                      className="w-10 h-10 bg-slate-700 hover:bg-slate-600 rounded-xl text-lg font-bold flex items-center justify-center shrink-0 cursor-pointer"
                    >
                      -
                    </button>
                    <input
                      type="number"
                      step="100"
                      value={adQuantity || 1000}
                      onChange={(e) => {
                        const val = Number(e.target.value) || 100;
                        setValue('adQuantity', val);
                        setValue('planName', `Custom ${val.toLocaleString()} Ads Plan`);
                        setValue('totalBudget', Math.round(val * 0.45));
                      }}
                      className="w-full bg-slate-900 border border-slate-600 rounded-xl px-4 py-2 text-center text-lg font-mono font-bold text-amber-400 outline-none"
                    />
                    <button
                      type="button"
                      onClick={() => {
                        const newQty = (adQuantity || 500) + 500;
                        setValue('adQuantity', newQty);
                        setValue('planName', `Custom ${newQty.toLocaleString()} Ads Plan`);
                        setValue('totalBudget', Math.round(newQty * 0.45));
                      }}
                      className="w-10 h-10 bg-slate-700 hover:bg-slate-600 rounded-xl text-lg font-bold flex items-center justify-center shrink-0 cursor-pointer"
                    >
                      +
                    </button>
                  </div>
                </div>
              )}
            </div>

            {/* Run Schedule Mode Selection (Daily Run vs Specific Period) */}
            <div className="space-y-3">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider block">
                Ad Run Schedule Mode (Required)
              </label>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div
                  onClick={() => setValue('scheduleType', 'DAILY_RUN')}
                  className={`p-5 rounded-2xl border-2 cursor-pointer transition-all space-y-2 relative ${
                    scheduleType === 'DAILY_RUN'
                      ? 'border-blue-600 bg-blue-50/60 shadow-sm'
                      : 'border-outline-variant bg-white hover:border-blue-400'
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="px-2.5 py-1 bg-blue-600 text-white text-[10px] font-black rounded-lg">
                      MODE 1: DAILY RUN
                    </span>
                    {scheduleType === 'DAILY_RUN' && <Check className="w-5 h-5 text-blue-600" />}
                  </div>
                  <h4 className="font-bold text-sm text-on-surface">Continuous Daily Run</h4>
                  <p className="text-xs text-secondary leading-relaxed">
                    Ad runs every day continuously with daily spend caps and optional active daily hours (dayparting).
                  </p>
                </div>

                <div
                  onClick={() => setValue('scheduleType', 'SPECIFIC_PERIOD')}
                  className={`p-5 rounded-2xl border-2 cursor-pointer transition-all space-y-2 relative ${
                    scheduleType === 'SPECIFIC_PERIOD'
                      ? 'border-indigo-600 bg-indigo-50/60 shadow-sm'
                      : 'border-outline-variant bg-white hover:border-indigo-400'
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="px-2.5 py-1 bg-indigo-600 text-white text-[10px] font-black rounded-lg">
                      MODE 2: SPECIFIC PERIOD
                    </span>
                    {scheduleType === 'SPECIFIC_PERIOD' && <Check className="w-5 h-5 text-indigo-600" />}
                  </div>
                  <h4 className="font-bold text-sm text-on-surface">Fixed Date-Range Flight</h4>
                  <p className="text-xs text-secondary leading-relaxed">
                    Ad runs only between specific start and end dates with a total campaign budget allocation.
                  </p>
                </div>
              </div>
            </div>

            {/* Schedule Conditional Options */}
            {scheduleType === 'DAILY_RUN' ? (
              <div className="p-4 bg-blue-50/50 border border-blue-200 rounded-2xl space-y-3">
                <h5 className="text-xs font-bold text-blue-900 uppercase tracking-wider">
                  Daily Run Hours & Flight Settings
                </h5>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div className="space-y-1.5">
                    <label className="text-[11px] font-bold text-on-surface">Daily Active Hours (Dayparting)</label>
                    <select
                      {...register('dailyRunHours')}
                      className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-semibold outline-none"
                    >
                      <option value="24/7 Continuous">24/7 Continuous (All Day)</option>
                      <option value="08:00 - 23:00">08:00 - 23:00 (Peak Daytime)</option>
                      <option value="09:00 - 21:00">09:00 - 21:00 (Business Hours)</option>
                      <option value="18:00 - 24:00">18:00 - 24:00 (Evening Prime)</option>
                    </select>
                  </div>
                  <div className="space-y-1.5">
                    <label className="text-[11px] font-bold text-on-surface">Daily Start Date</label>
                    <input
                      type="date"
                      {...register('startDate')}
                      className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-mono outline-none"
                    />
                  </div>
                </div>
              </div>
            ) : (
              <div className="p-4 bg-indigo-50/50 border border-indigo-200 rounded-2xl space-y-3">
                <h5 className="text-xs font-bold text-indigo-900 uppercase tracking-wider">
                  Specific Period Flight Dates & Budget
                </h5>
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                  <div className="space-y-1.5">
                    <label className="text-[11px] font-bold text-on-surface">Flight Start Date</label>
                    <input
                      type="date"
                      {...register('startDate')}
                      className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-mono outline-none"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <label className="text-[11px] font-bold text-on-surface">Flight End Date</label>
                    <input
                      type="date"
                      {...register('endDate')}
                      className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-mono outline-none"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <label className="text-[11px] font-bold text-on-surface">Total Flight Budget (₹)</label>
                    <input
                      type="number"
                      step="1000"
                      {...register('totalBudget', { valueAsNumber: true })}
                      className="w-full bg-white border border-outline-variant rounded-xl px-3.5 py-2 text-xs font-mono outline-none"
                    />
                  </div>
                </div>
              </div>
            )}

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Bidding Optimization Strategy</label>
                <select
                  {...register('biddingStrategy')}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm font-medium outline-none"
                >
                  <option value="Target CPA">Target CPA (Cost Per Action)</option>
                  <option value="Maximum Conversions">Maximum Conversions (Auto Bid)</option>
                  <option value="Target ROAS">Target ROAS (Return On Ad Spend)</option>
                  <option value="Manual CPM Floor">Manual CPM Floor</option>
                </select>
              </div>

              <div className="space-y-2">
                <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Target CPA / Bid Cap (₹)</label>
                <input
                  type="number"
                  step="10"
                  {...register('targetCpa', { valueAsNumber: true })}
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-3 text-sm font-mono outline-none"
                />
              </div>
            </div>

            {/* Daily Budget Slider */}
            <div className="p-6 bg-slate-50 rounded-2xl border border-slate-200 space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <h4 className="text-xs font-bold text-on-surface uppercase tracking-wider">Daily Budget Limit Slider</h4>
                  <p className="text-xs text-secondary">Set daily spend limit for real-time impression calculations.</p>
                </div>
                <span className="text-2xl font-extrabold font-mono text-primary">₹{dailyBudget.toLocaleString()} / day</span>
              </div>
              <input
                type="range"
                min="500"
                max="50000"
                step="500"
                value={dailyBudget}
                onChange={(e) => setValue('dailyBudget', Number(e.target.value))}
                className="w-full h-2 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-primary"
              />
              <div className="flex justify-between items-center text-xs text-secondary font-mono">
                <span>Est. Impressions: <strong>{estimatedReach.toLocaleString()} / day</strong></span>
                <span>Est. Clicks: <strong className="text-emerald-700">{estimatedClicks.toLocaleString()} / day</strong></span>
              </div>
            </div>

            {/* Comprehensive Review Summary Box */}
            <div className="p-6 bg-blue-50/60 border border-primary/20 rounded-2xl space-y-3">
              <h4 className="text-xs font-bold text-primary uppercase tracking-wider flex items-center justify-between">
                <span className="flex items-center gap-1.5">
                  <Sparkles className="w-4 h-4" /> Campaign & Admin Approval Matrix Summary
                </span>
                <span className="px-2 py-0.5 bg-amber-500 text-white text-[10px] font-black rounded-md">
                  Requires Admin Approval
                </span>
              </h4>
              <div className="grid grid-cols-2 sm:grid-cols-5 gap-4 text-xs font-mono pt-2 border-t border-primary/10">
                <div>
                  <span className="text-secondary block text-[10px]">ADVERTISER</span>
                  <strong className="text-on-surface truncate block">{advertiserName || 'Nike Global'}</strong>
                </div>
                <div>
                  <span className="text-secondary block text-[10px]">AD PLAN & VOLUME</span>
                  <strong className="text-amber-700 font-bold">
                    {adQuantity?.toLocaleString()} Ads ({planName || '10,000 Ads Plan'})
                  </strong>
                </div>
                <div>
                  <span className="text-secondary block text-[10px]">SCHEDULE MODE</span>
                  <strong className="text-blue-700 font-bold">
                    {scheduleType === 'DAILY_RUN' ? `Daily Run (${dailyRunHours || '24/7'})` : 'Specific Period'}
                  </strong>
                </div>
                <div>
                  <span className="text-secondary block text-[10px]">DAILY BUDGET</span>
                  <strong className="text-emerald-700">₹{dailyBudget.toLocaleString()}/day</strong>
                </div>
                <div>
                  <span className="text-secondary block text-[10px]">STATUS</span>
                  <strong className="text-amber-600 font-bold">PENDING APPROVAL</strong>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Footer Navigation Buttons */}
        <div className="pt-4 border-t border-slate-100 flex justify-between">
          <button
            type="button"
            onClick={() => setStep((s) => Math.max(1, s - 1))}
            disabled={step === 1}
            className="px-4 py-2.5 border border-outline-variant text-secondary rounded-xl text-xs font-bold hover:bg-slate-50 transition-colors disabled:opacity-40 flex items-center gap-1 cursor-pointer"
          >
            <ArrowLeft className="w-4 h-4" /> Back
          </button>
          {step < 4 ? (
            <button
              type="button"
              onClick={handleNextStep}
              className="bg-primary text-white px-6 py-2.5 rounded-xl text-xs font-bold hover:bg-primary-container transition-all flex items-center gap-1 shadow-sm cursor-pointer"
            >
              Next Step <ArrowRight className="w-4 h-4" />
            </button>
          ) : (
            <button
              type="submit"
              disabled={isSubmitting}
              className="bg-primary text-white px-8 py-2.5 rounded-xl text-xs font-bold hover:bg-primary-container transition-all shadow-md flex items-center gap-2 cursor-pointer"
            >
              Confirm & Launch Campaign
            </button>
          )}
        </div>
      </form>
    </div>
  );
};
