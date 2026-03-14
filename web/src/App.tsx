import { useState } from 'react';
import { BarChart3, Shield, Timer, Activity as ActivityIcon, SlidersHorizontal } from 'lucide-react';
import { clsx } from 'clsx';
import { Toaster } from 'react-hot-toast';
import Overview from './components/Overview';
import Dashboard from './components/Dashboard';
import ActivityTimeline from './components/ActivityTimeline';
import Focus from './components/Focus';
import Settings from './components/Settings';

type TabType = 'overview' | 'blocker' | 'activity' | 'focus' | 'settings';

function App() {
  const [activeTab, setActiveTab] = useState<TabType>('overview');

  return (
    <>
      <Toaster 
        position="top-right"
        toastOptions={{
          duration: 3000,
          style: {
            background: '#1f2937',
            color: '#fff',
            border: '1px solid #374151',
          },
          success: {
            iconTheme: {
              primary: '#10b981',
              secondary: '#fff',
            },
          },
          error: {
            iconTheme: {
              primary: '#ef4444',
              secondary: '#fff',
            },
          },
        }}
      />
      <div className="min-h-screen bg-gradient-to-br from-[#0f172a] via-[#111827] to-[#1e293b] text-gray-100">
        {/* Header */}
        <header className="bg-[#1f2937]/80 backdrop-blur-xl border-b border-gray-700/50 sticky top-0 z-50">
          <div className="max-w-7xl mx-auto px-6 py-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="relative">
                  <BarChart3 className="w-8 h-8 text-blue-500 animate-pulse" />
                  <div className="absolute inset-0 w-8 h-8 bg-blue-500/20 rounded-full blur-xl"></div>
                </div>
                <div>
                  <h1 className="text-2xl font-bold bg-gradient-to-r from-blue-400 via-cyan-400 to-emerald-400 bg-clip-text text-transparent">
                    DeepFlow
                  </h1>
                  <span className="text-xs text-gray-500 font-medium">Odaklanma Asistanı</span>
                </div>
              </div>

              <nav className="flex gap-2">
                <button
                  onClick={() => setActiveTab('overview')}
                  className={clsx(
                    "flex items-center gap-2 px-5 py-2.5 rounded-xl transition-all font-medium relative overflow-hidden group",
                    activeTab === 'overview' 
                      ? "bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30" 
                      : "text-gray-400 hover:bg-gray-800/50 hover:text-white"
                  )}
                >
                  <BarChart3 className="w-5 h-5 relative z-10" />
                  <span className="relative z-10">Ana Sayfa</span>
                </button>

                <button
                  onClick={() => setActiveTab('blocker')}
                  className={clsx(
                    "flex items-center gap-2 px-5 py-2.5 rounded-xl transition-all font-medium relative overflow-hidden group",
                    activeTab === 'blocker' 
                      ? "bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30" 
                      : "text-gray-400 hover:bg-gray-800/50 hover:text-white"
                  )}
                >
                  <Shield className="w-5 h-5 relative z-10" />
                  <span className="relative z-10">Site Engelleyici</span>
                </button>

                <button
                  onClick={() => setActiveTab('activity')}
                  className={clsx(
                    "flex items-center gap-2 px-5 py-2.5 rounded-xl transition-all font-medium relative overflow-hidden group",
                    activeTab === 'activity' 
                      ? "bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30" 
                      : "text-gray-400 hover:bg-gray-800/50 hover:text-white"
                  )}
                >
                  <ActivityIcon className="w-5 h-5 relative z-10" />
                  <span className="relative z-10">Eylem Takibi</span>
                </button>

                <button
                  onClick={() => setActiveTab('focus')}
                  className={clsx(
                    "flex items-center gap-2 px-5 py-2.5 rounded-xl transition-all font-medium relative overflow-hidden group",
                    activeTab === 'focus' 
                      ? "bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30" 
                      : "text-gray-400 hover:bg-gray-800/50 hover:text-white"
                  )}
                >
                  <Timer className="w-5 h-5 relative z-10" />
                  <span className="relative z-10">Odaklanma</span>
                </button>

                <button
                  onClick={() => setActiveTab('settings')}
                  className={clsx(
                    "flex items-center gap-2 px-5 py-2.5 rounded-xl transition-all font-medium relative overflow-hidden group",
                    activeTab === 'settings'
                      ? "bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30"
                      : "text-gray-400 hover:bg-gray-800/50 hover:text-white"
                  )}
                >
                  <SlidersHorizontal className="w-5 h-5 relative z-10" />
                  <span className="relative z-10">Ayarlar</span>
                </button>
              </nav>
            </div>
          </div>
        </header>

        {/* Main Content */}
        <main className="max-w-7xl mx-auto px-6 py-8">
          <div className="animate-fadeIn">
            {activeTab === 'overview' && <Overview />}
            {activeTab === 'blocker' && <Dashboard />}
            {activeTab === 'activity' && <ActivityTimeline />}
            {activeTab === 'focus' && <Focus />}
            {activeTab === 'settings' && <Settings />}
          </div>
        </main>
      </div>
    </>
  );
}

export default App;
