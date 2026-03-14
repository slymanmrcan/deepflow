import { useEffect, useState } from 'react';
import { AlertTriangle, Database, RotateCcw, SlidersHorizontal } from 'lucide-react';
import toast from 'react-hot-toast';
import { fetchAppSettings, updateAppSettings, resetActivityData, fetchCurrentActivity, purgeOldActivityData, vacuumDatabase } from '../api';

export default function Settings() {
  const [intervalSeconds, setIntervalSeconds] = useState(10);
  const [retentionDays, setRetentionDays] = useState(365);
  const [saving, setSaving] = useState(false);
  const [urlStatus, setURLStatus] = useState<'unknown' | 'ok' | 'missing'>('unknown');
  const [urlReason, setURLReason] = useState('');

  useEffect(() => {
    fetchAppSettings()
      .then((data) => {
        setIntervalSeconds(data.tracker_interval_seconds || 10);
        setRetentionDays(data.retention_days || 365);
      })
      .catch(() => toast.error('Ayarlar yüklenemedi'));

    fetchCurrentActivity()
      .then((data) => {
        setURLStatus(data.url && data.url.trim() !== '' ? 'ok' : 'missing');
        setURLReason(data.url_capture_reason || '');
      })
      .catch(() => setURLStatus('unknown'));
  }, []);

  const handleSave = async () => {
    setSaving(true);
    try {
      await updateAppSettings({ tracker_interval_seconds: intervalSeconds, retention_days: retentionDays });
      toast.success('Ayarlar güncellendi');
    } catch {
      toast.error('Ayar kaydedilemedi');
    } finally {
      setSaving(false);
    }
  };

  const handleReset = async () => {
    if (!confirm('Tüm aktivite verileri silinecek. Devam edilsin mi?')) return;
    try {
      await resetActivityData();
      toast.success('Aktivite verileri sıfırlandı');
    } catch {
      toast.error('Veri sıfırlama başarısız');
    }
  };

  const handlePurge = async () => {
    if (!confirm(`${retentionDays} günden eski aktivite kayıtları silinsin mi?`)) return;
    try {
      const result = await purgeOldActivityData(retentionDays);
      toast.success(`Temizlendi: ${result.deleted_activities ?? 0} aktivite`);
    } catch {
      toast.error('Eski veri temizleme başarısız');
    }
  };

  const handleVacuum = async () => {
    try {
      await vacuumDatabase();
      toast.success('DB optimize edildi (VACUUM)');
    } catch {
      toast.error('VACUUM başarısız');
    }
  };

  return (
    <div className="space-y-6 animate-fadeIn">
      <h2 className="text-2xl font-bold text-white flex items-center gap-2">
        <div className="p-2 bg-gradient-to-br from-sky-500 to-cyan-500 rounded-lg shadow-lg shadow-sky-500/30">
          <SlidersHorizontal className="w-6 h-6" />
        </div>
        Ayarlar
      </h2>

      <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl border border-gray-700/50">
        <h3 className="text-lg font-semibold text-gray-200 mb-3">Takip Sıklığı</h3>
        <p className="text-sm text-gray-400 mb-4">
          Kaç saniyede bir aktivite snapshot alınacağını belirler.
        </p>
        <div className="flex items-center gap-3">
          <select
            value={intervalSeconds}
            onChange={(e) => setIntervalSeconds(Number(e.target.value))}
            className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-sky-500"
          >
            <option value={5}>5 saniye</option>
            <option value={10}>10 saniye</option>
            <option value={20}>20 saniye</option>
            <option value={30}>30 saniye</option>
            <option value={60}>60 saniye</option>
          </select>
          <button
            onClick={handleSave}
            disabled={saving}
            className="px-4 py-2 rounded-lg bg-sky-600 hover:bg-sky-500 disabled:opacity-60 text-white text-sm"
          >
            Kaydet
          </button>
        </div>
        <div className="mt-5">
          <h4 className="text-sm font-medium text-gray-300 mb-2">Veri Saklama Süresi</h4>
          <div className="flex items-center gap-3">
            <select
              value={retentionDays}
              onChange={(e) => setRetentionDays(Number(e.target.value))}
              className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-sky-500"
            >
              <option value={30}>30 gün</option>
              <option value={90}>90 gün</option>
              <option value={180}>180 gün</option>
              <option value={365}>365 gün</option>
              <option value={730}>730 gün</option>
            </select>
            <button
              onClick={handlePurge}
              className="px-4 py-2 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-sm"
            >
              Eski Veriyi Temizle
            </button>
            <button
              onClick={handleVacuum}
              className="px-4 py-2 rounded-lg bg-gray-700 hover:bg-gray-600 text-white text-sm inline-flex items-center gap-2"
            >
              <Database className="w-4 h-4" />
              VACUUM
            </button>
          </div>
        </div>
      </div>

      <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl border border-gray-700/50">
        <h3 className="text-lg font-semibold text-gray-200 mb-3">URL Yakalama Durumu</h3>
        <p className="text-sm text-gray-400">
          {urlStatus === 'ok' && 'Tarayıcı URL bilgisi alınıyor.'}
          {urlStatus === 'missing' && 'URL bilgisi alınamıyor. macOS Automation/Accessibility izinlerini kontrol et.'}
          {urlStatus === 'unknown' && 'Durum şu an doğrulanamadı.'}
        </p>
        {urlReason && urlReason !== 'empty' && (
          <p className="text-xs text-amber-300 mt-2 break-all">Son hata: {urlReason}</p>
        )}
      </div>

      <div className="bg-gradient-to-br from-[#2b1d1d] to-[#231616] p-6 rounded-2xl border border-red-700/40">
        <h3 className="text-lg font-semibold text-red-300 mb-3 flex items-center gap-2">
          <AlertTriangle className="w-5 h-5" />
          Tehlikeli İşlem
        </h3>
        <p className="text-sm text-red-200/80 mb-4">
          Tüm aktivite geçmişi ve günlük istatistikler silinir.
        </p>
        <button
          onClick={handleReset}
          className="px-4 py-2 rounded-lg bg-red-600 hover:bg-red-500 text-white text-sm inline-flex items-center gap-2"
        >
          <RotateCcw className="w-4 h-4" />
          Aktivite Verisini Sıfırla
        </button>
      </div>
    </div>
  );
}
