import axios from 'axios';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:9876/api',
});

const apiToken = import.meta.env.VITE_DEEPFLOW_API_TOKEN as string | undefined;
if (apiToken && apiToken.trim() !== '') {
  api.defaults.headers.common['X-DeepFlow-Token'] = apiToken.trim();
}

export interface StatSummary {
  date: string;
  period?: 'day' | 'week';
  start_date?: string;
  end_date?: string;
  summary: {
    total: number;
    productive: number;
    distracted: number;
    neutral: number;
  };
  app_usage: Record<string, number>;
  title_usage?: Record<string, number>;
  activities?: Activity[];
}

export interface BlockedSite {
  id: string;
  domain: string;
  is_active: boolean;
  bypass_until?: string;
  schedule_type?: string;
  schedule_data?: string;
}

export interface BlockerActionResponse {
  message?: string;
  warning?: string;
  error?: string;
  site?: BlockedSite;
  is_active?: boolean;
  bypass_until?: string;
}

export interface PomodoroStatus {
  state: 'idle' | 'work' | 'short_break' | 'long_break';
  remaining: number; // nanoseconds
  original: number;
  sessions_completed: number;
}

export interface Activity {
  id: string;
  app_name: string;
  app_bundle_id: string;
  window_title: string;
  category: 'productive' | 'distracted' | 'neutral';
  duration_seconds: number;
  started_at: string;
  ended_at?: string;
}

export interface ActivitiesResponse {
  date: string;
  activities: Activity[];
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
}

export interface CurrentActivity {
  app_name: string;
  bundle_id: string;
  window_title: string;
  url?: string;
  url_capture_status?: string;
  url_capture_reason?: string;
  timestamp: string;
}

export interface AppSettings {
  tracker_interval_seconds: number;
  retention_days: number;
}

export const fetchStats = async (period: 'day' | 'week' = 'day') => {
  const response = await api.get<StatSummary>('/stats', { params: { period } });
  return response.data;
};

export const fetchBlockedSites = async () => {
  const response = await api.get<BlockedSite[]>('/blocker');
  return response.data;
};

export const addBlockedSite = async (domain: string, scheduleType: string = 'always', scheduleData?: Record<string, unknown>) => {
  const payload: Record<string, unknown> = { domain, schedule_type: scheduleType };
  if (scheduleData) {
    payload.schedule_data = scheduleData; // backend expects json.RawMessage, which axios handles if object
  }
  const response = await api.post<BlockedSite | BlockerActionResponse>('/blocker', payload);
  return response.data;
};

export const removeBlockedSite = async (id: string) => {
  const response = await api.delete<BlockerActionResponse>(`/blocker/${id}`);
  return response.data;
};

export const toggleBlockedSite = async (id: string) => {
  const response = await api.post<BlockerActionResponse>(`/blocker/${id}/toggle`);
  return response.data;
};

export const bypassBlockedSite = async (id: string, durationMinutes: number) => {
  const response = await api.post<BlockerActionResponse>(`/blocker/${id}/bypass`, { duration_minutes: durationMinutes });
  return response.data;
};

export type ActivitiesQuery = {
  page?: number;
  pageSize?: number;
  q?: string;
  category?: 'all' | 'productive' | 'distracted' | 'neutral';
  sort?: 'recent' | 'duration';
};

export const fetchActivities = async (date: string, query: ActivitiesQuery = {}) => {
  const response = await api.get<ActivitiesResponse>('/stats/activities', {
    params: {
      date,
      page: query.page ?? 1,
      page_size: query.pageSize ?? 10,
      q: query.q ?? '',
      category: query.category === 'all' ? '' : (query.category ?? ''),
      sort: query.sort ?? 'recent',
    },
  });
  return response.data;
};

export const exportActivities = async (date: string) => {
  const response = await api.get('/stats/export', { params: { date } });
  return response.data;
};

export const fetchCurrentActivity = async () => {
  const response = await api.get<CurrentActivity>('/stats/current');
  return response.data;
};

export const fetchAppSettings = async () => {
  const response = await api.get<AppSettings>('/settings');
  return response.data;
};

export const updateAppSettings = async (payload: AppSettings) => {
  const response = await api.put<AppSettings>('/settings', payload);
  return response.data;
};

export const resetActivityData = async () => {
  const response = await api.post('/settings/reset-activities?confirm=yes');
  return response.data;
};

export const purgeOldActivityData = async (days: number) => {
  const response = await api.post(`/settings/purge-activities?confirm=yes&days=${days}`);
  return response.data;
};

export const vacuumDatabase = async () => {
  const response = await api.post('/settings/vacuum?confirm=yes');
  return response.data;
};

export const fetchPomodoroStatus = async () => {
  const response = await api.get<PomodoroStatus>('/pomodoro/status');
  return response.data;
};

export const startPomodoro = async (state: string) => {
  const response = await api.post('/pomodoro/start', { state });
  return response.data;
};

export const stopPomodoro = async () => {
  const response = await api.post('/pomodoro/stop');
  return response.data;
};

export default api;
