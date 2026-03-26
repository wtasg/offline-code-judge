import { useEffect, useState } from 'react';
import {
  LineChart, Line, XAxis, YAxis, Tooltip, ResponsiveContainer,
  PieChart, Pie, Cell, BarChart, Bar, CartesianGrid, Legend,
} from 'recharts';
import {
  getAnalyticsOverview, getAnalyticsActivity,
  getAnalyticsLanguages, getAnalyticsDifficulty,
} from '../api/client';
import type {
  AnalyticsOverview, DailyActivity, LanguageStat, DifficultyStat,
} from '../types';

const COLORS = ['#8b5cf6', '#06b6d4', '#f59e0b', '#ef4444', '#10b981', '#ec4899'];
const RANGES = ['7d', '30d', '90d', '1y', 'all'] as const;

export default function AnalyticsPage() {
  const [overview, setOverview] = useState<AnalyticsOverview | null>(null);
  const [activity, setActivity] = useState<DailyActivity[]>([]);
  const [languages, setLanguages] = useState<LanguageStat[]>([]);
  const [difficulty, setDifficulty] = useState<DifficultyStat[]>([]);
  const [range, setRange] = useState<string>('30d');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      getAnalyticsOverview(),
      getAnalyticsActivity(range),
      getAnalyticsLanguages(),
      getAnalyticsDifficulty(),
    ]).then(([o, a, l, d]) => {
      setOverview(o);
      setActivity(a);
      setLanguages(l);
      setDifficulty(d);
    }).finally(() => setLoading(false));
  }, [range]);

  if (loading) return <p className="p-6 text-gray-400">Loading analytics...</p>;

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Analytics</h1>

      {/* Overview cards */}
      {overview && (
        <div className="grid grid-cols-4 gap-4 mb-8">
          <Card label="Problems Solved" value={overview.solved} color="text-green-400" />
          <Card label="Total Submissions" value={overview.total_submissions} color="text-violet-400" />
          <Card label="Current Streak" value={`${overview.streak_days}d`} color="text-yellow-400" />
          <Card label="Avg Solve Time" value={overview.avg_time_ms ? `${Math.round(overview.avg_time_ms / 1000)}s` : '-'} color="text-cyan-400" />
        </div>
      )}

      {/* Range selector */}
      <div className="flex gap-2 mb-6">
        {RANGES.map(r => (
          <button
            key={r}
            onClick={() => { setLoading(true); setRange(r); }}
            className={`px-3 py-1 rounded text-sm cursor-pointer border-0 ${
              range === r ? 'bg-violet-600 text-white' : 'bg-gray-800 text-gray-400 hover:text-white'
            }`}
          >
            {r}
          </button>
        ))}
      </div>

      {/* Activity chart */}
      <div className="bg-gray-900 rounded-lg p-4 border border-gray-800 mb-8">
        <h2 className="text-lg font-semibold text-white mb-4">Submissions Over Time</h2>
        {activity.length > 0 ? (
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={activity}>
              <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
              <XAxis dataKey="date" stroke="#9ca3af" tick={{ fontSize: 12 }} />
              <YAxis stroke="#9ca3af" tick={{ fontSize: 12 }} />
              <Tooltip contentStyle={{ background: '#1f2937', border: '1px solid #374151', borderRadius: 8 }} />
              <Line type="monotone" dataKey="count" stroke="#8b5cf6" strokeWidth={2} dot={false} />
            </LineChart>
          </ResponsiveContainer>
        ) : (
          <p className="text-gray-500 text-sm">No activity data for this range</p>
        )}
      </div>

      <div className="grid grid-cols-2 gap-8">
        {/* Language distribution */}
        <div className="bg-gray-900 rounded-lg p-4 border border-gray-800">
          <h2 className="text-lg font-semibold text-white mb-4">Languages</h2>
          {languages.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <PieChart>
                <Pie data={languages} dataKey="count" nameKey="language" cx="50%" cy="50%" outerRadius={90} label={({ name, value }) => `${name} (${value})`}>
                  {languages.map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                </Pie>
                <Tooltip contentStyle={{ background: '#1f2937', border: '1px solid #374151', borderRadius: 8 }} />
              </PieChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-gray-500 text-sm">No language data yet</p>
          )}
        </div>

        {/* Difficulty breakdown */}
        <div className="bg-gray-900 rounded-lg p-4 border border-gray-800">
          <h2 className="text-lg font-semibold text-white mb-4">Difficulty Progress</h2>
          {difficulty.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <BarChart data={difficulty}>
                <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                <XAxis dataKey="difficulty" stroke="#9ca3af" />
                <YAxis stroke="#9ca3af" />
                <Tooltip contentStyle={{ background: '#1f2937', border: '1px solid #374151', borderRadius: 8 }} />
                <Legend />
                <Bar dataKey="solved" fill="#10b981" name="Solved" />
                <Bar dataKey="attempted" fill="#f59e0b" name="Attempted" />
                <Bar dataKey="total" fill="#6b7280" name="Total" />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-gray-500 text-sm">No difficulty data yet</p>
          )}
        </div>
      </div>
    </div>
  );
}

function Card({ label, value, color }: { label: string; value: string | number; color: string }) {
  return (
    <div className="bg-gray-900 rounded-lg p-6 border border-gray-800 text-center">
      <p className={`text-3xl font-bold ${color}`}>{value}</p>
      <p className="text-gray-400 text-sm mt-1">{label}</p>
    </div>
  );
}
