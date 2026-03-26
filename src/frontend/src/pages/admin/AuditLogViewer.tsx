import { useEffect, useState, useCallback } from 'react';
import {
  BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer, CartesianGrid,
} from 'recharts';
import { getAuditLogs, getAuditStats } from '../../api/client';
import type { AuditLog, AuditFilter, AuditActionStat } from '../../types';

const QUICK_FILTERS: { label: string; filter: Partial<AuditFilter> }[] = [
  { label: 'All', filter: {} },
  { label: 'Submissions', filter: { action: 'submit_code' } },
  { label: 'Admin', filter: { action: 'create_problem' } },
  { label: 'Errors', filter: { action: 'error' } },
];

export default function AuditLogViewer() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [total, setTotal] = useState(0);
  const [stats, setStats] = useState<AuditActionStat[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(0);
  const [filter, setFilter] = useState<AuditFilter>({ limit: 50, offset: 0 });
  const [expanded, setExpanded] = useState<number | null>(null);
  const pageSize = 50;

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [logData, statData] = await Promise.all([
        getAuditLogs({ ...filter, limit: pageSize, offset: page * pageSize }),
        getAuditStats(),
      ]);
      setLogs(logData.logs);
      setTotal(logData.total);
      setStats(statData);
    } finally {
      setLoading(false);
    }
  }, [filter, page]);

  useEffect(() => { load(); }, [load]);

  const applyQuickFilter = (qf: Partial<AuditFilter>) => {
    setPage(0);
    setFilter({ ...filter, ...qf, offset: 0 });
  };

  const totalPages = Math.ceil(total / pageSize);

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Audit Log</h1>

      {/* Stats chart */}
      {stats.length > 0 && (
        <div className="bg-gray-900 rounded-lg p-4 border border-gray-800 mb-6">
          <h2 className="text-lg font-semibold text-white mb-3">Action Frequency</h2>
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={stats.slice(0, 15)}>
              <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
              <XAxis dataKey="action" stroke="#9ca3af" tick={{ fontSize: 10 }} angle={-45} textAnchor="end" height={80} />
              <YAxis stroke="#9ca3af" tick={{ fontSize: 12 }} />
              <Tooltip contentStyle={{ background: '#1f2937', border: '1px solid #374151', borderRadius: 8 }} />
              <Bar dataKey="count" fill="#8b5cf6" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}

      {/* Quick filters */}
      <div className="flex gap-2 mb-4">
        {QUICK_FILTERS.map(qf => (
          <button
            key={qf.label}
            onClick={() => applyQuickFilter(qf.filter)}
            className="px-3 py-1 rounded text-sm cursor-pointer border-0 bg-gray-800 text-gray-400 hover:text-white"
          >
            {qf.label}
          </button>
        ))}
        <span className="text-gray-500 text-sm self-center ml-auto">{total} total events</span>
      </div>

      {/* Log table */}
      {loading ? (
        <p className="text-gray-400">Loading...</p>
      ) : (
        <>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-gray-400 border-b border-gray-800">
                <th className="py-2 px-3">Time</th>
                <th className="py-2 px-3">Action</th>
                <th className="py-2 px-3">Entity</th>
                <th className="py-2 px-3">Method</th>
                <th className="py-2 px-3">Path</th>
                <th className="py-2 px-3">Status</th>
                <th className="py-2 px-3">Duration</th>
              </tr>
            </thead>
            <tbody>
              {logs.map(log => (
                <>
                  <tr
                    key={log.id}
                    onClick={() => setExpanded(expanded === log.id ? null : log.id)}
                    className="border-b border-gray-800 cursor-pointer hover:bg-gray-900/50"
                  >
                    <td className="py-2 px-3 text-gray-400 whitespace-nowrap">{new Date(log.timestamp).toLocaleString()}</td>
                    <td className="py-2 px-3 text-violet-400">{log.action}</td>
                    <td className="py-2 px-3 text-gray-300">{log.entity_type}{log.entity_id ? ` #${log.entity_id}` : ''}</td>
                    <td className="py-2 px-3 text-gray-400">{log.method}</td>
                    <td className="py-2 px-3 text-gray-400 max-w-48 truncate">{log.path}</td>
                    <td className={`py-2 px-3 ${log.status_code >= 400 ? 'text-red-400' : 'text-green-400'}`}>{log.status_code}</td>
                    <td className="py-2 px-3 text-gray-500">{log.duration_ms}ms</td>
                  </tr>
                  {expanded === log.id && (
                    <tr key={`${log.id}-detail`} className="border-b border-gray-800">
                      <td colSpan={7} className="p-4 bg-gray-900">
                        <pre className="text-xs text-gray-300 overflow-x-auto">{JSON.stringify(log.detail, null, 2)}</pre>
                        <div className="mt-2 text-xs text-gray-500">
                          IP: {log.ip_address} | User-Agent: {log.user_agent}
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))}
            </tbody>
          </table>

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex items-center justify-center gap-2 mt-4">
              <button
                onClick={() => setPage(Math.max(0, page - 1))}
                disabled={page === 0}
                className="px-3 py-1 bg-gray-800 text-gray-400 rounded text-sm cursor-pointer border-0 disabled:opacity-50"
              >
                Prev
              </button>
              <span className="text-gray-400 text-sm">Page {page + 1} of {totalPages}</span>
              <button
                onClick={() => setPage(Math.min(totalPages - 1, page + 1))}
                disabled={page >= totalPages - 1}
                className="px-3 py-1 bg-gray-800 text-gray-400 rounded text-sm cursor-pointer border-0 disabled:opacity-50"
              >
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
