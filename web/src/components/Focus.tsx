import { useEffect, useState, useCallback } from 'react';
import { fetchPomodoroStatus, startPomodoro, stopPomodoro, type PomodoroStatus } from '../api';
import { Square, Coffee, Brain, Timer } from 'lucide-react';
import { clsx } from 'clsx';

export default function Focus() {
  const [status, setStatus] = useState<PomodoroStatus | null>(null);

  const loadStatus = useCallback(async () => {
    try {
      const data = await fetchPomodoroStatus();
      setStatus(data);
    } catch (err) {
      console.error(err);
    }
  }, []);

  useEffect(() => {
    const timer = setTimeout(() => {
      loadStatus();
    }, 0);
    const interval = setInterval(loadStatus, 1000);
    return () => {
      clearTimeout(timer);
      clearInterval(interval);
    };
  }, [loadStatus]);

  const handleStart = async (state: string) => {
    await startPomodoro(state);
    loadStatus();
  };

  const handleStop = async () => {
    await stopPomodoro();
    loadStatus();
  };

  const formatTime = (ns: number) => {
    const seconds = Math.floor(ns / 1e9);
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
  };

  const getProgress = () => {
    if (!status || status.original === 0) return 0;
    return ((status.original - status.remaining) / status.original) * 100;
  };

  return (
    <div className="space-y-6 animate-fadeIn">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold flex items-center gap-2">
          <div className="p-2 bg-gradient-to-br from-blue-500 to-cyan-500 rounded-lg shadow-lg shadow-blue-500/30">
            <Timer className="w-6 h-6" />
          </div>
          Odaklanma Zamanlayıcı
        </h2>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Timer Display */}
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-8 rounded-2xl border border-gray-700/50 shadow-2xl flex flex-col items-center justify-center space-y-8 hover:shadow-blue-500/10 transition-all duration-300 animate-scaleIn">
          <div className="relative w-64 h-64 flex items-center justify-center">
            {/* Progress Circle Background */}
            <svg className="w-full h-full transform -rotate-90">
              <circle
                cx="128"
                cy="128"
                r="120"
                stroke="currentColor"
                strokeWidth="8"
                fill="transparent"
                className="text-gray-700"
              />
              <circle
                cx="128"
                cy="128"
                r="120"
                stroke="currentColor"
                strokeWidth="8"
                fill="transparent"
                strokeDasharray={2 * Math.PI * 120}
                strokeDashoffset={2 * Math.PI * 120 * (1 - getProgress() / 100)}
                className={clsx(
                  "transition-all duration-1000 ease-linear",
                  status?.state === 'work' ? "text-blue-500" : "text-emerald-500"
                )}
              />
            </svg>
            <div className="absolute inset-0 flex flex-col items-center justify-center">
              <span className="text-6xl font-mono font-bold tracking-tighter">
                {status ? formatTime(status.remaining) : "--:--"}
              </span>
              <span className="text-gray-400 mt-2 capitalize">
                {status?.state === 'idle' ? 'Hazır' : 
                 status?.state === 'work' ? 'Çalışma' :
                 status?.state === 'short_break' ? 'Kısa Mola' :
                 status?.state === 'long_break' ? 'Uzun Mola' : status?.state}
              </span>
              {status?.sessions_completed !== undefined && (
                <span className="text-sm text-gray-500 mt-1">
                  Oturum {status.sessions_completed % 4}/4
                </span>
              )}
            </div>
          </div>

          <div className="flex gap-4">
            {status?.state === 'idle' ? (
              <>
                <button
                  onClick={() => handleStart('work')}
                  className="flex items-center gap-2 px-6 py-3 bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-500 hover:to-blue-600 rounded-xl font-medium transition-all duration-300 shadow-lg shadow-blue-500/30 hover:shadow-blue-500/50 hover:scale-105"
                >
                  <Brain className="w-5 h-5" />
                  Odaklan
                </button>
                <button
                  onClick={() => handleStart('short_break')}
                  className="flex items-center gap-2 px-6 py-3 bg-gradient-to-r from-emerald-600 to-emerald-500 hover:from-emerald-500 hover:to-emerald-600 rounded-xl font-medium transition-all duration-300 shadow-lg shadow-emerald-500/30 hover:shadow-emerald-500/50 hover:scale-105"
                >
                  <Coffee className="w-5 h-5" />
                  Kısa Mola
                </button>
              </>
            ) : (
              <button
                onClick={handleStop}
                className="flex items-center gap-2 px-8 py-3 bg-gradient-to-r from-red-600 to-red-500 hover:from-red-500 hover:to-red-600 rounded-xl font-medium transition-all duration-300 shadow-lg shadow-red-500/30 hover:shadow-red-500/50 hover:scale-105"
              >
                <Square className="w-5 h-5" />
                Durdur
              </button>
            )}
          </div>
        </div>

        {/* Info / Settings */}
        <div className="bg-gradient-to-br from-[#1f2937] to-[#1a2332] p-6 rounded-2xl border border-gray-700/50 shadow-2xl hover:shadow-purple-500/10 transition-all duration-300 animate-slideUp" style={{ animationDelay: '100ms' }}>
          <h3 className="text-lg font-semibold mb-4 text-gray-200">Nasıl Çalışır?</h3>
          <ul className="space-y-4 text-gray-400">
            <li className="flex gap-3 hover:translate-x-1 transition-transform duration-200">
              <div className="w-8 h-8 rounded-full bg-blue-500/20 text-blue-400 flex items-center justify-center shrink-0 font-semibold">1</div>
              <p>25 dakika çalış. Tek bir göreve odaklan.</p>
            </li>
            <li className="flex gap-3 hover:translate-x-1 transition-transform duration-200">
              <div className="w-8 h-8 rounded-full bg-emerald-500/20 text-emerald-400 flex items-center justify-center shrink-0 font-semibold">2</div>
              <p>5 dakika mola ver. Ekrandan uzaklaş.</p>
            </li>
            <li className="flex gap-3 hover:translate-x-1 transition-transform duration-200">
              <div className="w-8 h-8 rounded-full bg-purple-500/20 text-purple-400 flex items-center justify-center shrink-0 font-semibold">3</div>
              <p>4 kez tekrarla, sonra 15 dakika uzun mola ver.</p>
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
}
