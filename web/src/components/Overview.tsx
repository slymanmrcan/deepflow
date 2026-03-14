import { useEffect, useState } from 'react';
import { fetchStats, type StatSummary } from '../api';
import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer, BarChart, Bar, XAxis, YAxis } from 'recharts';
import { Clock, CheckCircle, AlertCircle, TrendingUp } from 'lucide-react';

const COLORS = {
  productive: '#10b981',
  distracted: '#ef4444',
  neutral: '#6b7280',
};

const truncateLabel = (text: string, max = 34) => {
  if (text.length <= max) return text;
  return `${text.slice(0, max - 1)}…`;
};

const normalizeTitleClient = (title: string) => {
  const cleaned = title.trim().replace(/^\(\d+\)\s*/, '');
  const lower = cleaned.toLowerCase();

  if (
    lower.includes('x.com') ||
    lower.includes('twitter.com') ||
    lower.includes(' / x') ||
    lower.includes(' - x') ||
    lower.includes("x'te ") ||
    lower.includes("x’te ")
  ) {
    return 'X (Twitter)';
  }
  if (
    lower.includes('youtube.com') ||
    lower.includes('youtu.be') ||
    lower.includes(' - youtube') ||
    lower.includes(' / youtube')
  ) {
    return 'YouTube';
  }
  if (
    lower.includes('chatgpt') ||
    lower.includes('chatgpt.com') ||
    lower.includes('chat.openai.com')
  ) {
    return 'ChatGPT';
  }
  return cleaned;
};

export default function Overview() {
  const [stats, setStats] = useState<StatSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [period, setPeriod] = useState<'day' | 'week'>('day');

  useEffect(() => {
    fetchStats(period)
      .then(setStats)
      .catch(console.error)
      .finally(() => setLoading(false));
  }, [period]);

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
      </div>
    );
  }

  if (!stats) {
    return (
      <div className="text-center text-gray-400 py-12">
        <p className="text-lg">Veri bulunamadı</p>
      </div>
    );
  }

  const pieData = [
    { name: 'Üretken', value: stats.summary.productive, color: COLORS.productive },
    { name: 'Dağınık', value: stats.summary.distracted, color: COLORS.distracted },
    { name: 'Nötr', value: stats.summary.neutral, color: COLORS.neutral },
  ].filter(d => d.value > 0);

  const formatDuration = (seconds: number | string | undefined) => {
    const val = Number(seconds) || 0;
    if (val < 60) return `${val}sn`;
    const h = Math.floor(val / 3600);
    const m = Math.floor((val % 3600) / 60);
    const s = Math.floor(val % 60);
    if (h === 0) return `${m}dk ${s}sn`;
    return `${h}sa ${m}dk`;
  };

  const topApps = Object.entries(stats.app_usage)
    .map(([name, value]) => ({ name, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 5);

  const topTitlesRaw = Object.entries(stats.title_usage ?? {})
    .map(([name, value]) => ({ name, value: Number(value) || 0 }))
    .filter((item) => item.value > 0);

  // Fallback: if backend title summary is empty, derive from raw activities.
  const derivedTitles = (() => {
    const items = stats.activities ?? [];
    const acc: Record<string, number> = {};
    for (const a of items) {
      const name = normalizeTitleClient(a.window_title && a.window_title.trim() !== '' ? a.window_title : a.app_name);
      acc[name] = (acc[name] || 0) + (a.duration_seconds || 0);
    }
    return Object.entries(acc)
      .map(([name, value]) => ({ name, value }))
      .filter((item) => item.value > 0);
  })();

  const topTitles = (topTitlesRaw.length > 0 ? topTitlesRaw : derivedTitles)
    .sort((a, b) => b.value - a.value)
    .slice(0, 6)
    .map((item) => ({ ...item, shortName: truncateLabel(item.name) }));

  const productivePercentage = stats.summary.total > 0 
    ? Math.round((stats.summary.productive / stats.summary.total) * 100)
    : 0;

  return (
    <div className="space-y-8 animate-fadeIn">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-3xl font-bold text-white flex items-center gap-3">
            <div className="p-2 bg-gradient-to-br from-blue-500 to-cyan-500 rounded-lg shadow-lg shadow-blue-500/30">
              <TrendingUp className="w-7 h-7" />
            </div>
            Günlük Özet
          </h2>
          <p className="text-gray-400 mt-2">
            {period === 'day' ? 'Günlük verimlilik analizi' : 'Haftalık verimlilik analizi'}
          </p>
        </div>
        
        <div className="text-right flex flex-col items-end gap-2">
          <div className="inline-flex rounded-lg border border-gray-700 overflow-hidden">
            <button
              onClick={() => setPeriod('day')}
              className={`px-3 py-1.5 text-sm ${period === 'day' ? 'bg-blue-600 text-white' : 'bg-gray-800/40 text-gray-300'}`}
            >
              Günlük
            </button>
            <button
              onClick={() => setPeriod('week')}
              className={`px-3 py-1.5 text-sm ${period === 'week' ? 'bg-blue-600 text-white' : 'bg-gray-800/40 text-gray-300'}`}
            >
              Haftalık
            </button>
          </div>
          <div className="text-sm text-gray-400">Verimlilik Skoru</div>
          <div className="text-4xl font-bold bg-gradient-to-r from-emerald-400 to-cyan-400 bg-clip-text text-transparent">
            {productivePercentage}%
          </div>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50 flex items-center justify-between hover:shadow-blue-500/20 transition-all duration-300 hover:scale-105 animate-slideUp">
          <div>
            <p className="text-gray-400 text-sm">Toplam Süre</p>
            <p className="text-3xl font-bold text-white">{formatDuration(stats.summary.total)}</p>
          </div>
          <div className="p-3 bg-blue-500/20 rounded-xl">
            <Clock className="w-10 h-10 text-blue-400" />
          </div>
        </div>

        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50 flex items-center justify-between hover:shadow-emerald-500/20 transition-all duration-300 hover:scale-105 animate-slideUp" style={{ animationDelay: '100ms' }}>
          <div>
            <p className="text-gray-400 text-sm">Üretken Süre</p>
            <p className="text-3xl font-bold text-emerald-400">{formatDuration(stats.summary.productive)}</p>
          </div>
          <div className="p-3 bg-emerald-500/20 rounded-xl">
            <CheckCircle className="w-10 h-10 text-emerald-400" />
          </div>
        </div>

        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50 flex items-center justify-between hover:shadow-red-500/20 transition-all duration-300 hover:scale-105 animate-slideUp" style={{ animationDelay: '200ms' }}>
          <div>
            <p className="text-gray-400 text-sm">Dağınık Süre</p>
            <p className="text-3xl font-bold text-red-400">{formatDuration(stats.summary.distracted)}</p>
          </div>
          <div className="p-3 bg-red-500/20 rounded-xl">
            <AlertCircle className="w-10 h-10 text-red-400" />
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Pie Chart */}
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50 hover:shadow-blue-500/10 transition-all duration-300 animate-scaleIn">
          <h3 className="text-lg font-semibold text-gray-200 mb-4">Verimlilik Dağılımı</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={pieData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={80}
                  paddingAngle={5}
                  dataKey="value"
                >
                  {pieData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip 
                  formatter={(value: number | undefined) => formatDuration(value)}
                  contentStyle={{ backgroundColor: '#1f2937', borderColor: '#374151', color: '#fff' }}
                  itemStyle={{ color: '#fff' }}
                />
              </PieChart>
            </ResponsiveContainer>
          </div>
          <div className="flex justify-center gap-4 mt-4">
            <div className="flex items-center gap-2">
              <div className="w-3 h-3 rounded-full bg-emerald-500"></div>
              <span className="text-sm text-gray-300">Üretken</span>
            </div>
            <div className="flex items-center gap-2">
              <div className="w-3 h-3 rounded-full bg-red-500"></div>
              <span className="text-sm text-gray-300">Dağınık</span>
            </div>
            <div className="flex items-center gap-2">
              <div className="w-3 h-3 rounded-full bg-gray-500"></div>
              <span className="text-sm text-gray-300">Nötr</span>
            </div>
          </div>
        </div>

        {/* Top Titles */}
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50 hover:shadow-blue-500/10 transition-all duration-300 animate-slideUp" style={{ animationDelay: '100ms' }}>
          <h3 className="text-lg font-semibold text-gray-200 mb-4">Başlığa Göre Toplam Süre</h3>
          {topTitles.length === 0 ? (
            <div className="h-64 flex items-center justify-center text-sm text-gray-500">
              Bu aralıkta başlık verisi henüz oluşmadı.
            </div>
          ) : (
            <div className="h-64">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={topTitles} layout="vertical" margin={{ left: 10, right: 8 }}>
                  <XAxis type="number" hide />
                  <YAxis
                    dataKey="shortName"
                    type="category"
                    width={180}
                    tick={{ fill: '#9ca3af', fontSize: 12 }}
                  />
                  <Tooltip
                    formatter={(value: number | undefined) => formatDuration(value)}
                    labelFormatter={(_, payload) => {
                      const item = payload?.[0]?.payload as { name?: string } | undefined;
                      return item?.name ?? '';
                    }}
                    cursor={{ fill: '#374151' }}
                    contentStyle={{ backgroundColor: '#1f2937', borderColor: '#374151', color: '#fff' }}
                  />
                  <Bar dataKey="value" fill="#60a5fa" radius={[0, 4, 4, 0]} barSize={16} minPointSize={4} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>
      </div>

      {topApps.length > 0 && (
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl shadow-2xl border border-gray-700/50">
          <h3 className="text-lg font-semibold text-gray-200 mb-4">En Çok Kullanılan Uygulamalar</h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {topApps.map((item) => (
              <div key={item.name} className="bg-gray-800/40 border border-gray-700/50 rounded-lg px-3 py-2">
                <div className="text-sm text-white truncate">{item.name}</div>
                <div className="text-xs text-gray-400">{formatDuration(item.value)}</div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
