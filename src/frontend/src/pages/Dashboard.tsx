import { useEffect, useState } from 'react';
import { getProgress } from '../api/client';
import type { Progress } from '../types';

export default function Dashboard() {
  const [progress, setProgress] = useState<Progress | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getProgress()
      .then(setProgress)
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p className="p-6 text-gray-400">Loading...</p>;
  if (!progress) return <p className="p-6 text-gray-400">Failed to load progress</p>;

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Dashboard</h1>

      <div className="grid grid-cols-3 gap-4 mb-8">
        <StatCard label="Solved" value={progress.solved} color="text-green-400" />
        <StatCard label="Attempted" value={progress.attempted} color="text-yellow-400" />
        <StatCard
          label="Solve Rate"
          value={progress.attempted > 0 ? `${Math.round((progress.solved / progress.attempted) * 100)}%` : '0%'}
          color="text-violet-400"
        />
      </div>

      <h2 className="text-lg font-semibold text-white mb-4">Activity</h2>
      <div className="bg-gray-900 rounded-lg p-4 border border-gray-800">
        {progress.activity && progress.activity.length > 0 ? (
          <Heatmap activity={progress.activity} />
        ) : (
          <p className="text-gray-500 text-sm">No activity yet. Start solving problems!</p>
        )}
      </div>
    </div>
  );
}

function StatCard({ label, value, color }: { label: string; value: string | number; color: string }) {
  return (
    <div className="bg-gray-900 rounded-lg p-6 border border-gray-800 text-center">
      <p className={`text-3xl font-bold ${color}`}>{value}</p>
      <p className="text-gray-400 text-sm mt-1">{label}</p>
    </div>
  );
}

function Heatmap({ activity }: { activity: { day: string; count: number }[] }) {
  const maxCount = Math.max(...activity.map((a) => a.count), 1);

  return (
    <div className="flex flex-wrap gap-1">
      {activity.map((a) => {
        const intensity = Math.ceil((a.count / maxCount) * 4);
        const bg =
          intensity === 0 ? 'bg-gray-800' :
          intensity === 1 ? 'bg-violet-900' :
          intensity === 2 ? 'bg-violet-700' :
          intensity === 3 ? 'bg-violet-500' :
          'bg-violet-400';
        return (
          <div
            key={a.day}
            className={`w-3 h-3 rounded-sm ${bg}`}
            title={`${a.day}: ${a.count} submissions`}
          />
        );
      })}
    </div>
  );
}
