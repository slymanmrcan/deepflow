import { useCallback, useEffect, useState } from 'react';
import { Clock, Globe, Code, MessageCircle, FileText, Zap, Download, Bug } from 'lucide-react';
import { clsx } from 'clsx';
import toast from 'react-hot-toast';
import { exportActivities, fetchActivities, fetchCurrentActivity, type Activity, type CurrentActivity } from '../api';

const getCategoryColor = (category: string) => {
  switch (category) {
    case 'productive': return 'text-emerald-400 bg-emerald-500/20';
    case 'distracted': return 'text-red-400 bg-red-500/20';
    default: return 'text-gray-400 bg-gray-500/20';
  }
};

const getCategoryLabel = (category: string) => {
  switch (category) {
    case 'productive': return 'Üretken';
    case 'distracted': return 'Dağınık';
    default: return 'Nötr';
  }
};

const getAppIcon = (appName: string, windowTitle: string) => {
  const name = appName.toLowerCase();
  const title = windowTitle.toLowerCase();
  
  if (name.includes('code') || name.includes('xcode') || name.includes('terminal') || 
      name.includes('iterm') || name.includes('warp') || title.includes('kiro') || 
      title.includes('antigravity') || title.includes('trae')) {
    return <Code className="w-5 h-5" />;
  }
  if (name.includes('browser') || name.includes('safari') || name.includes('chrome') || name.includes('firefox')) {
    return <Globe className="w-5 h-5" />;
  }
  if (name.includes('slack') || name.includes('discord') || name.includes('teams')) {
    return <MessageCircle className="w-5 h-5" />;
  }
  if (name.includes('notion') || name.includes('obsidian') || name.includes('notes')) {
    return <FileText className="w-5 h-5" />;
  }
  return <Zap className="w-5 h-5" />;
};

const formatDuration = (seconds: number) => {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  
  if (h > 0) return `${h}sa ${m}dk`;
  if (m > 0) return `${m}dk ${s}sn`;
  return `${s}sn`;
};

const formatTime = (dateStr: string) => {
  const date = new Date(dateStr);
  return date.toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' });
};

export default function ActivityTimeline() {
  const [activities, setActivities] = useState<Activity[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedDate, setSelectedDate] = useState(new Date().toISOString().split('T')[0]);
  const [lastUpdate, setLastUpdate] = useState<Date>(new Date());
  const [showDebug, setShowDebug] = useState(true);
  const [currentActivity, setCurrentActivity] = useState<CurrentActivity | null>(null);
  const [search, setSearch] = useState('');
  const [sortMode, setSortMode] = useState<'recent' | 'duration'>('recent');
  const [categoryFilter, setCategoryFilter] = useState<'all' | 'productive' | 'distracted' | 'neutral'>('all');
  const [page, setPage] = useState(1);
  const [pageSize] = useState(6);
  const [total, setTotal] = useState(0);
  const [totalPages, setTotalPages] = useState(1);

  const longSessions = Object.values(
    activities.reduce<Record<string, { label: string; app: string; total: number }>>((acc, activity) => {
      const label = activity.window_title && activity.window_title.trim() !== '' ? activity.window_title : activity.app_name;
      const key = `${activity.app_name}|||${label}`;
      const existing = acc[key];
      if (existing) {
        existing.total += activity.duration_seconds;
      } else {
        acc[key] = { label, app: activity.app_name, total: activity.duration_seconds };
      }
      return acc;
    }, {}),
  )
    .filter((item) => item.total >= 30 * 60)
    .sort((a, b) => b.total - a.total)
    .slice(0, 8);

  const visibleActivities = activities;

  const productiveCount = activities.filter((a) => a.category === 'productive').length;
  const distractedCount = activities.filter((a) => a.category === 'distracted').length;

  const loadActivities = useCallback(async () => {
    try {
      const data = await fetchActivities(selectedDate, {
        page,
        pageSize,
        q: search,
        category: categoryFilter,
        sort: sortMode,
      });
      setActivities(data.activities || []);
      setTotal(data.total || 0);
      setTotalPages(data.total_pages || 1);
      setPage(data.page || 1);
      setLastUpdate(new Date());
    } catch (err) {
      console.error('Failed to load activities:', err);
    } finally {
      setLoading(false);
    }
  }, [selectedDate, page, pageSize, search, categoryFilter, sortMode]);

  useEffect(() => {
    loadActivities();
    const interval = setInterval(loadActivities, 30000); // Refresh every 30s
    return () => clearInterval(interval);
  }, [loadActivities]);

  useEffect(() => {
    setPage(1);
  }, [selectedDate, search, categoryFilter, sortMode]);

  const handleRefresh = () => {
    setLoading(true);
    loadActivities();
  };

  const handleExport = async () => {
    try {
      const data = await exportActivities(selectedDate);
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `deepflow-${selectedDate}.json`;
      a.click();
      URL.revokeObjectURL(url);
      toast.success('JSON dosyası indirildi!');
    } catch (err) {
      console.error('Export failed:', err);
      toast.error('Export başarısız oldu');
    }
  };

  const loadCurrentActivity = async () => {
    try {
      const data = await fetchCurrentActivity();
      setCurrentActivity(data);
    } catch (err) {
      console.error('Failed to load current activity:', err);
    }
  };

  useEffect(() => {
    if (showDebug) {
      loadCurrentActivity();
      const interval = setInterval(loadCurrentActivity, 5000);
      return () => clearInterval(interval);
    }
  }, [showDebug]);

  if (loading && activities.length === 0) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6 animate-fadeIn">
      <div className="flex items-center justify-between flex-wrap gap-4">
        <h2 className="text-2xl font-bold flex items-center gap-2">
          <div className="p-2 bg-gradient-to-br from-purple-500 to-pink-500 rounded-lg shadow-lg shadow-purple-500/30">
            <Clock className="w-6 h-6" />
          </div>
          Aktivite Geçmişi
        </h2>
      </div>

      <div className="bg-gray-900/20 border border-gray-700/40 rounded-xl p-3">
        <div className="flex items-center gap-2 flex-wrap">
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Ara: uygulama veya başlık"
            className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-purple-500 text-sm min-w-[240px]"
          />
          <select
            value={sortMode}
            onChange={(e) => setSortMode(e.target.value as 'recent' | 'duration')}
            className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-purple-500 text-sm"
          >
            <option value="recent">Sırala: En Yeni</option>
            <option value="duration">Sırala: Süre (Uzun-Kısa)</option>
          </select>
          <select
            value={categoryFilter}
            onChange={(e) => setCategoryFilter(e.target.value as 'all' | 'productive' | 'distracted' | 'neutral')}
            className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-purple-500 text-sm"
          >
            <option value="all">Kategori: Tümü</option>
            <option value="productive">Kategori: Üretken</option>
            <option value="distracted">Kategori: Dağınık</option>
            <option value="neutral">Kategori: Nötr</option>
          </select>
          <button
            onClick={() => setShowDebug(!showDebug)}
            className="px-3 py-2 bg-gray-800/40 hover:bg-gray-700/50 text-gray-300 rounded-lg transition-all border border-gray-700 text-sm"
          >
            <Bug className="w-4 h-4 inline mr-1" />
            {showDebug ? 'Debug Açık' : 'Debug Kapalı'}
          </button>
          <button
            onClick={handleExport}
            className="px-3 py-2 bg-gray-800/40 hover:bg-gray-700/50 text-gray-200 rounded-lg transition-all border border-gray-700 text-sm"
          >
            <Download className="w-4 h-4 inline mr-1" />
            JSON İndir
          </button>
          <button
            onClick={handleRefresh}
            disabled={loading}
            className="px-3 py-2 bg-gray-800/40 hover:bg-gray-700/50 text-gray-200 rounded-lg transition-all border border-gray-700 disabled:opacity-50 text-sm"
          >
            {loading ? '⟳' : '↻'} Yenile
          </button>
          <input
            type="date"
            value={selectedDate}
            onChange={(e) => setSelectedDate(e.target.value)}
            className="bg-gray-800/50 text-white px-3 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-purple-500 transition-all text-sm"
          />
          <div className="ml-auto text-xs text-gray-400">
            Son güncelleme: {lastUpdate.toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
          </div>
        </div>
      </div>

      {/* Debug Panel */}
      {showDebug && currentActivity && (
        <div className="bg-purple-900/15 border border-purple-500/25 rounded-xl px-4 py-3 animate-slideUp">
          <div className="flex items-center flex-wrap gap-3 text-sm">
            <span className="inline-flex items-center gap-1 text-purple-300 font-medium">
              <Bug className="w-4 h-4" />
              Debug
            </span>
            <span className="text-gray-300">App: <span className="text-white">{currentActivity.app_name || '(boş)'}</span></span>
            <span className="text-gray-300">Title: <span className="text-white">{currentActivity.window_title || '(boş)'}</span></span>
            {currentActivity.url && (
              <span className="text-gray-300">URL: <span className="text-cyan-300">{currentActivity.url}</span></span>
            )}
            <span className="text-gray-500 text-xs">[{currentActivity.bundle_id || '(boş)'}]</span>
            <span className="ml-auto text-xs text-gray-400">
              {currentActivity.timestamp ? new Date(currentActivity.timestamp).toLocaleTimeString('tr-TR') : '-'}
            </span>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div className="bg-gray-800/35 border border-gray-700/50 rounded-lg px-4 py-3 text-sm">
          Toplam Kayıt: <span className="text-white font-semibold">{total}</span>
        </div>
        <div className="bg-gray-800/35 border border-gray-700/50 rounded-lg px-4 py-3 text-sm">
          Üretken (sayfa): <span className="text-emerald-300 font-semibold">{productiveCount}</span>
        </div>
        <div className="bg-gray-800/35 border border-gray-700/50 rounded-lg px-4 py-3 text-sm">
          Dağınık (sayfa): <span className="text-red-300 font-semibold">{distractedCount}</span>
        </div>
      </div>

      {longSessions.length > 0 && (
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-5 rounded-2xl border border-gray-700/50">
          <h3 className="text-lg font-semibold text-gray-200 mb-3">30 Dakika+ Toplam Aktivite</h3>
          <div className="flex flex-wrap gap-2">
            {longSessions.map((item) => (
              <div key={`${item.app}-${item.label}`} className="px-3 py-2 rounded-lg bg-gray-800/60 border border-gray-700/60">
                <div className="text-sm text-white truncate max-w-[380px]">{item.label}</div>
                <div className="text-xs text-gray-400">{item.app} · {formatDuration(item.total)}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      {visibleActivities.length === 0 ? (
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-12 rounded-2xl border border-gray-700/50 text-center">
          <div className="inline-block p-4 bg-gray-700/30 rounded-full mb-4">
            <Clock className="w-12 h-12 text-gray-500" />
          </div>
          <p className="text-gray-400 text-lg">Bu tarihte aktivite kaydı yok</p>
          <p className="text-gray-500 text-sm mt-2">Daemon çalışırken aktiviteler otomatik kaydedilir</p>
        </div>
      ) : (
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] rounded-2xl border border-gray-700/50 shadow-2xl overflow-hidden">
          <div className="px-5 py-3 border-b border-gray-700/40 flex items-center justify-between bg-gray-900/20">
            <div className="text-sm text-gray-300">
              Sayfa {page}/{totalPages} · Bu sayfada {visibleActivities.length} kayıt
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page <= 1 || loading}
                className="px-3 py-1.5 rounded-lg border border-gray-700 text-sm text-gray-200 disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-800/50"
              >
                Önceki
              </button>
              <button
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                disabled={page >= totalPages || loading}
                className="px-3 py-1.5 rounded-lg border border-gray-700 text-sm text-gray-200 disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-800/50"
              >
                Sonraki
              </button>
            </div>
          </div>
          <div className="p-4 space-y-2">
              {visibleActivities.map((activity, index) => (
                <div
                  key={activity.id}
                  className="flex items-start gap-3 p-3 bg-gray-800/45 rounded-xl hover:bg-gray-800/65 transition-all duration-200 animate-slideUp border border-gray-700/30 hover:border-gray-600/50"
                  style={{ animationDelay: `${index * 30}ms` }}
                >
                  {/* Icon */}
                  <div className={clsx(
                    "p-2.5 rounded-lg shrink-0",
                    getCategoryColor(activity.category)
                  )}>
                    {getAppIcon(activity.app_name, activity.window_title)}
                  </div>

                  {/* Content */}
                  <div className="flex-1 min-w-0">
                    <div className="flex items-start justify-between gap-2">
                      <div className="flex-1 min-w-0">
                        <h3 className="font-semibold text-white truncate leading-tight">
                          {activity.window_title && activity.window_title.trim() !== '' 
                            ? activity.window_title 
                            : activity.app_name}
                        </h3>
                        {activity.window_title && activity.window_title.trim() !== '' && (
                          <p className="text-sm text-gray-500 truncate mt-0.5 leading-tight">
                            {activity.app_name}
                          </p>
                        )}
                      </div>
                      
                      <div className="text-right shrink-0">
                        <div className="text-sm font-medium text-gray-300 tabular-nums">
                          {formatDuration(activity.duration_seconds)}
                        </div>
                        <div className="text-xs text-gray-500 mt-0.5">
                          {formatTime(activity.started_at)}
                        </div>
                      </div>
                    </div>

                    {/* Category Badge */}
                    <div className="mt-1.5">
                      <span className={clsx(
                        "inline-flex items-center gap-1 px-2 py-1 rounded-md text-xs font-medium",
                        getCategoryColor(activity.category)
                      )}>
                        <div className="w-1.5 h-1.5 rounded-full bg-current"></div>
                        {getCategoryLabel(activity.category)}
                      </span>
                    </div>
                  </div>
                </div>
              ))}
          </div>
        </div>
      )}
    </div>
  );
}
