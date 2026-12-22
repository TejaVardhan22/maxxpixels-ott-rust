import React, { useState } from 'react';
import { Key, UserPlus, Shield, Building2 } from 'lucide-react';
import { mockTeamMembers, mockApiKeys } from '../data/mockData';
import { Modal } from '../components/common/Modal';
import { useNotification } from '../context/NotificationContext';

export const Settings: React.FC = () => {
  const [activeTab, setActiveTab] = useState<'profile' | 'team' | 'apikeys'>('profile');
  const [teamMembers, setTeamMembers] = useState(mockTeamMembers);
  const [apiKeys, setApiKeys] = useState(mockApiKeys);
  const [inviteModalOpen, setInviteModalOpen] = useState(false);
  const [keyModalOpen, setKeyModalOpen] = useState(false);
  const [inviteEmail, setInviteEmail] = useState('');
  const [keyName, setKeyName] = useState('');
  const { showToast } = useNotification();

  const handleInvite = (e: React.FormEvent) => {
    e.preventDefault();
    if (!inviteEmail.trim()) return;

    setTeamMembers([
      ...teamMembers,
      {
        id: 'mem_' + Date.now(),
        name: inviteEmail.split('@')[0],
        email: inviteEmail,
        role: 'Media Buyer',
        status: 'Pending',
        lastActive: 'Just invited'
      }
    ]);
    showToast('Invitation Sent', `Sent organization invite to ${inviteEmail}`, 'success');
    setInviteModalOpen(false);
    setInviteEmail('');
  };

  const handleCreateApiKey = (e: React.FormEvent) => {
    e.preventDefault();
    if (!keyName.trim()) return;

    setApiKeys([
      ...apiKeys,
      {
        id: 'key_' + Date.now(),
        name: keyName,
        keyPrefix: 'adops_live_pk_' + Math.random().toString(36).substring(2, 6) + '...',
        createdAt: new Date().toISOString().split('T')[0],
        lastUsed: 'Never'
      }
    ]);
    showToast('API Key Generated', `Created key '${keyName}'`, 'success');
    setKeyModalOpen(false);
    setKeyName('');
  };

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline-variant pb-6">
        <div>
          <h1 className="text-2xl font-bold text-on-surface">Organization Settings & Security</h1>
          <p className="text-xs text-secondary mt-1">Manage tenant profile, team members, roles & permissions, API keys, and webhooks.</p>
        </div>
        <button
          onClick={() => setKeyModalOpen(true)}
          className="bg-primary text-white text-xs font-bold px-5 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm flex items-center gap-2"
        >
          <Key className="w-4 h-4" /> Generate New API Key
        </button>
      </div>

      {/* Tabs */}
      <div className="flex items-center gap-2 border-b border-slate-200 text-xs font-semibold text-secondary">
        <button
          onClick={() => setActiveTab('profile')}
          className={`px-4 py-2.5 border-b-2 transition-colors flex items-center gap-1.5 ${
            activeTab === 'profile' ? 'border-primary text-primary font-bold' : 'border-transparent hover:text-on-surface'
          }`}
        >
          <Building2 className="w-4 h-4" /> Profile Details
        </button>
        <button
          onClick={() => setActiveTab('team')}
          className={`px-4 py-2.5 border-b-2 transition-colors flex items-center gap-1.5 ${
            activeTab === 'team' ? 'border-primary text-primary font-bold' : 'border-transparent hover:text-on-surface'
          }`}
        >
          <UserPlus className="w-4 h-4" /> Team Members ({teamMembers.length})
        </button>
        <button
          onClick={() => setActiveTab('apikeys')}
          className={`px-4 py-2.5 border-b-2 transition-colors flex items-center gap-1.5 ${
            activeTab === 'apikeys' ? 'border-primary text-primary font-bold' : 'border-transparent hover:text-on-surface'
          }`}
        >
          <Key className="w-4 h-4" /> API Keys ({apiKeys.length})
        </button>
      </div>

      {/* Profile Tab */}
      {activeTab === 'profile' && (
        <div className="bg-white p-6 rounded-2xl border border-outline-variant space-y-6 max-w-3xl shadow-sm">
          <div className="space-y-4">
            <h3 className="text-sm font-bold text-on-surface">Tenant Profile Information</h3>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-bold text-secondary uppercase mb-1">Company Name</label>
                <input
                  type="text"
                  defaultValue="Nike Global Enterprise"
                  className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-2.5 text-xs outline-none font-medium"
                />
              </div>
              <div>
                <label className="block text-xs font-bold text-secondary uppercase mb-1">Tenant ID</label>
                <input
                  type="text"
                  value="tnt_nike_9841"
                  readOnly
                  className="w-full bg-slate-100 border border-slate-200 rounded-xl px-4 py-2.5 text-xs font-mono text-slate-600 outline-none"
                />
              </div>
            </div>
            <div>
              <label className="block text-xs font-bold text-secondary uppercase mb-1">Primary Admin Email</label>
              <input
                type="email"
                defaultValue="nike.admin@adopspro.com"
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl px-4 py-2.5 text-xs outline-none font-medium"
              />
            </div>
          </div>
          <div className="pt-4 border-t border-slate-100 flex justify-end">
            <button
              onClick={() => showToast('Saved', 'Organization profile updated.', 'success')}
              className="bg-primary text-white text-xs font-bold px-6 py-2.5 rounded-xl hover:bg-primary-container transition-all shadow-sm"
            >
              Save Organization Settings
            </button>
          </div>
        </div>
      )}

      {/* Team Tab */}
      {activeTab === 'team' && (
        <div className="bg-white rounded-2xl border border-outline-variant shadow-sm overflow-hidden space-y-4 p-6">
          <div className="flex items-center justify-between">
            <h3 className="font-bold text-sm text-on-surface">Authorized Team Members</h3>
            <button
              onClick={() => setInviteModalOpen(true)}
              className="bg-primary text-white text-xs font-bold px-4 py-2 rounded-xl hover:bg-primary-container transition-all flex items-center gap-1.5"
            >
              <UserPlus className="w-4 h-4" /> Invite Member
            </button>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-surface-container-low text-secondary uppercase font-semibold text-[11px]">
                <tr>
                  <th className="py-3 px-4">Member Name</th>
                  <th className="py-3 px-4">Email</th>
                  <th className="py-3 px-4">Role</th>
                  <th className="py-3 px-4">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {teamMembers.map((m) => (
                  <tr key={m.id} className="hover:bg-slate-50">
                    <td className="py-3.5 px-4 font-bold text-on-surface">{m.name}</td>
                    <td className="py-3.5 px-4 font-mono text-secondary">{m.email}</td>
                    <td className="py-3.5 px-4 text-on-surface">{m.role}</td>
                    <td className="py-3.5 px-4">
                      <span
                        className={`px-2 py-0.5 rounded-full text-[10px] font-bold ${
                          m.status === 'Active' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'
                        }`}
                      >
                        {m.status}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* API Keys Tab */}
      {activeTab === 'apikeys' && (
        <div className="bg-white rounded-2xl border border-outline-variant shadow-sm overflow-hidden p-6 space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="font-bold text-sm text-on-surface">Active API Integration Keys</h3>
            <button
              onClick={() => setKeyModalOpen(true)}
              className="bg-primary text-white text-xs font-bold px-4 py-2 rounded-xl hover:bg-primary-container transition-all flex items-center gap-1.5"
            >
              <Key className="w-4 h-4" /> Generate Key
            </button>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-surface-container-low text-secondary uppercase font-semibold text-[11px]">
                <tr>
                  <th className="py-3 px-4">Key Identifier</th>
                  <th className="py-3 px-4">Token Prefix</th>
                  <th className="py-3 px-4">Created Date</th>
                  <th className="py-3 px-4">Last Active</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 font-mono">
                {apiKeys.map((k) => (
                  <tr key={k.id} className="hover:bg-slate-50">
                    <td className="py-3.5 px-4 font-sans font-bold text-on-surface">{k.name}</td>
                    <td className="py-3.5 px-4 font-bold text-primary">{k.keyPrefix}</td>
                    <td className="py-3.5 px-4 text-secondary">{k.createdAt}</td>
                    <td className="py-3.5 px-4 text-emerald-600 font-bold">{k.lastUsed}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Invite Member Modal */}
      <Modal isOpen={inviteModalOpen} onClose={() => setInviteModalOpen(false)} title="Invite Team Member">
        <form onSubmit={handleInvite} className="space-y-4">
          <div>
            <label className="block text-xs font-bold text-secondary uppercase mb-1">Work Email</label>
            <input
              type="email"
              required
              value={inviteEmail}
              onChange={(e) => setInviteEmail(e.target.value)}
              placeholder="e.g. colleague@nike.com"
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs outline-none focus:ring-2 focus:ring-primary/20"
            />
          </div>
          <button type="submit" className="w-full bg-primary text-white font-bold text-xs py-3 rounded-xl hover:bg-primary-container shadow-md">
            Send Invitation Link
          </button>
        </form>
      </Modal>

      {/* Generate Key Modal */}
      <Modal isOpen={keyModalOpen} onClose={() => setKeyModalOpen(false)} title="Generate New API Key">
        <form onSubmit={handleCreateApiKey} className="space-y-4">
          <div>
            <label className="block text-xs font-bold text-secondary uppercase mb-1">Key Description / Service Name</label>
            <input
              type="text"
              required
              value={keyName}
              onChange={(e) => setKeyName(e.target.value)}
              placeholder="e.g. Production Data Pipeline Node"
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-4 py-2.5 text-xs outline-none focus:ring-2 focus:ring-primary/20"
            />
          </div>
          <button type="submit" className="w-full bg-primary text-white font-bold text-xs py-3 rounded-xl hover:bg-primary-container shadow-md flex items-center justify-center gap-2">
            <Shield className="w-4 h-4" /> Create Live API Token
          </button>
        </form>
      </Modal>
    </div>
  );
};
