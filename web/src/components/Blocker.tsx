import { useEffect, useState } from 'react';
import { fetchBlockedSites, addBlockedSite, removeBlockedSite, toggleBlockedSite, type BlockedSite } from '../api';
import { Shield, Trash2, Plus, Clock, Calendar } from 'lucide-react';
import { clsx } from 'clsx';
import toast from 'react-hot-toast';
import { AxiosError } from 'axios';

type ApiErrorPayload = {
  error?: string;
  hint?: string;
};

type BlockerActionPayload = {
  warning?: string;
};

export default function Blocker() {
  const [sites, setSites] = useState<BlockedSite[]>([]);
  const [newDomain, setNewDomain] = useState('');
  const [scheduleType, setScheduleType] = useState('always');
  const [startTime, setStartTime] = useState('09:00');
  const [endTime, setEndTime] = useState('17:00');
  const [loading, setLoading] = useState(true);

  const loadSites = () => {
    fetchBlockedSites()
      .then(setSites)
      .catch(console.error)
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    loadSites();
  }, []);

  const apiErrorText = (err: unknown, fallback: string) => {
    const axiosErr = err as AxiosError<ApiErrorPayload>;
    const payload = axiosErr.response?.data;
    const parts = [payload?.error, payload?.hint].filter(Boolean);
    if (parts.length > 0) {
      return parts.join(' - ');
    }
    return axiosErr.message || fallback;
  };

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newDomain) return;

    let scheduleData: Record<string, unknown> | undefined;
    if (scheduleType === 'scheduled') {
      scheduleData = {
        days: [0, 1, 2, 3, 4, 5, 6],
        start_time: startTime,
        end_time: endTime
      };
    }

    const loadingToast = toast.loading('Site engelleniyor...');
    
    try {
      const response = await addBlockedSite(newDomain, scheduleType, scheduleData);
      console.log('Site added:', response);
      setNewDomain('');
      setScheduleType('always');
      toast.success(`${newDomain} başarıyla engellendi!`, { id: loadingToast });
      const warning = (response as BlockerActionPayload)?.warning;
      if (warning) {
        toast.error(warning);
      }
      setTimeout(() => loadSites(), 500);
    } catch (err: unknown) {
      console.error('Add site error:', err);
      toast.error(apiErrorText(err, 'Site eklenemedi'), { id: loadingToast });
    }
  };

  const handleRemove = async (id: string) => {
    if (!confirm('Bu siteyi engellemeden çıkarmak istediğinize emin misiniz?')) return;
    
    const loadingToast = toast.loading('Site kaldırılıyor...');
    
    try {
      const response = await removeBlockedSite(id);
      console.log('Site removed:', id);
      toast.success('Site başarıyla kaldırıldı!', { id: loadingToast });
      if (response?.warning) {
        toast.error(response.warning);
      }
      setTimeout(() => loadSites(), 500);
    } catch (err: unknown) {
      console.error('Remove error:', err);
      toast.error(`Hata: ${apiErrorText(err, 'Site kaldirilamadi')}`, { id: loadingToast });
    }
  };

  const handleToggle = async (site: BlockedSite) => {
    const loadingToast = toast.loading(site.is_active ? 'Engel kaldırılıyor...' : 'Engel aktifleştiriliyor...');
    
    try {
      const response = await toggleBlockedSite(site.id);
      
      console.log('Site toggled:', site.domain);
      toast.success(site.is_active ? 'Engel kaldırıldı!' : 'Engel aktifleştirildi!', { id: loadingToast });
      if (response?.warning) {
        toast.error(response.warning);
      }
      setTimeout(() => loadSites(), 500);
    } catch (err: unknown) {
      console.error('Toggle error:', err);
      toast.error(`Hata: ${apiErrorText(err, 'Site durumu degistirilemedi')}`, { id: loadingToast });
    }
  };

  if (loading) return <div className="text-white">Yükleniyor...</div>;

  return (
    <div className="space-y-6 animate-slideUp">
      <h2 className="text-2xl font-bold text-white flex items-center gap-2">
        <div className="p-2 bg-gradient-to-br from-blue-500 to-cyan-500 rounded-lg shadow-lg shadow-blue-500/30">
          <Shield className="w-6 h-6" />
        </div>
        Site Engelleyici
      </h2>
      <div className="text-sm text-amber-300/90 bg-amber-500/10 border border-amber-500/30 rounded-xl px-4 py-3">
        Not: Site engelleme degisikliklerinin uygulanmasi icin daemon'i <code>make up-root</code> ile calistir.
      </div>

      {/* Add Site Form */}
      <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl border border-gray-700/50 shadow-2xl hover:shadow-blue-500/10 transition-all duration-300">
        <form onSubmit={handleAdd} className="flex flex-col gap-4">
          <div className="flex gap-4">
            <input
              type="text"
              value={newDomain}
              onChange={(e) => setNewDomain(e.target.value)}
              placeholder="ornek.com"
              className="flex-1 bg-gray-800/50 text-white px-4 py-3 rounded-xl border border-gray-700 focus:outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 transition-all"
            />
            <select
              value={scheduleType}
              onChange={(e) => setScheduleType(e.target.value)}
              className="bg-gray-800/50 text-white px-4 py-3 rounded-xl border border-gray-700 focus:outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 transition-all"
            >
              <option value="always">Her Zaman Engelle</option>
              <option value="scheduled">Zamanlanmış</option>
            </select>
          </div>

          {scheduleType === 'scheduled' && (
            <div className="flex items-center gap-4 text-sm text-gray-300 bg-gray-800/50 p-3 rounded-lg">
              <Clock className="w-4 h-4 text-blue-400" />
              <span>Engelleme saati:</span>
              <input
                type="time"
                value={startTime}
                onChange={(e) => setStartTime(e.target.value)}
                className="bg-gray-700 text-white px-2 py-1 rounded border border-gray-600 focus:border-blue-500 outline-none"
              />
              <span>-</span>
              <input
                type="time"
                value={endTime}
                onChange={(e) => setEndTime(e.target.value)}
                className="bg-gray-700 text-white px-2 py-1 rounded border border-gray-600 focus:border-blue-500 outline-none"
              />
            </div>
          )}

          <button
            type="submit"
            className="self-end bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-500 hover:to-blue-600 text-white px-6 py-3 rounded-xl flex items-center gap-2 font-medium transition-all duration-300 shadow-lg shadow-blue-500/30 hover:shadow-blue-500/50 hover:scale-105"
          >
            <Plus className="w-4 h-4" />
            Siteyi Engelle
          </button>
        </form>
      </div>

      {/* Sites List */}
      <div className="bg-gradient-to-br from-gray-800 to-gray-900 rounded-2xl shadow-2xl border border-gray-700/50 overflow-hidden hover:shadow-blue-500/10 transition-all duration-300">
        {sites.length === 0 ? (
          <div className="p-12 text-center">
            <div className="inline-block p-4 bg-gray-700/30 rounded-full mb-4">
              <Shield className="w-12 h-12 text-gray-500" />
            </div>
            <p className="text-gray-400 text-lg">Henüz engellenmiş site yok</p>
            <p className="text-gray-500 text-sm mt-2">Yukarıdaki formdan site ekleyebilirsiniz</p>
          </div>
        ) : (
          <table className="w-full text-left">
            <thead className="bg-gray-900/50 text-gray-400 text-sm">
              <tr>
                <th className="px-6 py-3 text-left">Domain</th>
                <th className="px-6 py-3 text-left">Durum</th>
                <th className="px-6 py-3 text-left">Zamanlama</th>
                <th className="px-6 py-3 text-right">İşlemler</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-700/50">
              {sites.map((site, index) => (
                <tr 
                  key={site.id} 
                  className="hover:bg-gray-700/30 transition-all duration-200 animate-fadeIn"
                  style={{ animationDelay: `${index * 50}ms` }}
                >
                  <td className="px-6 py-4 font-medium">{site.domain}</td>
                  <td className="px-6 py-4">
                    <div className="flex items-center gap-2">
                      {site.is_active ? (
                        <>
                          <div className="w-2 h-2 rounded-full bg-red-500 animate-pulse"></div>
                          <span className="text-red-400 font-medium">Engellendi</span>
                        </>
                      ) : (
                        <>
                          <div className="w-2 h-2 rounded-full bg-gray-500"></div>
                          <span className="text-gray-400">Devre Dışı</span>
                        </>
                      )}
                    </div>
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-400">
                    {site.schedule_type === 'always' ? (
                      <span className="text-gray-500">Her Zaman</span>
                    ) : (
                      <div className="flex items-center gap-1">
                        <Calendar className="w-3 h-3" />
                        {site.schedule_data ? (() => {
                          try {
                            const data = JSON.parse(site.schedule_data);
                            return `${data.start_time} - ${data.end_time}`;
                          } catch { return 'Geçersiz'; }
                        })() : 'Zamanlanmış'}
                      </div>
                    )}
                  </td>
                  <td className="px-6 py-4 text-right">
                    <div className="flex justify-end gap-2">
                      <button
                        onClick={() => handleToggle(site)}
                        className={clsx(
                          "px-3 py-1.5 rounded-lg transition-colors font-medium text-sm",
                          site.is_active 
                            ? "bg-yellow-500/20 text-yellow-400 hover:bg-yellow-500/30" 
                            : "bg-green-500/20 text-green-400 hover:bg-green-500/30"
                        )}
                        title={site.is_active ? "Engeli kaldır" : "Engeli aktifleştir"}
                      >
                        {site.is_active ? 'Devre Dışı' : 'Aktifleştir'}
                      </button>
                      <button
                        onClick={() => handleRemove(site.id)}
                        className="p-2 hover:bg-red-500/20 text-red-400 rounded-lg transition-colors"
                        title="Sil"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
