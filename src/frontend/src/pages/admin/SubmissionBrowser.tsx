import { useEffect, useState } from 'react';
import { getSubmission } from '../../api/client';
import type { Submission, SubmissionDetail } from '../../types';
import axios from 'axios';

const STATUS_COLORS: Record<string, string> = {
  accepted: 'text-green-400',
  wrong_answer: 'text-red-400',
  runtime_error: 'text-red-400',
  compile_error: 'text-red-400',
  time_limit: 'text-orange-400',
  memory_limit: 'text-orange-400',
  pending: 'text-gray-400',
  running: 'text-yellow-400',
};

export default function SubmissionBrowser() {
  const [submissions, setSubmissions] = useState<Submission[]>([]);
  const [loading, setLoading] = useState(true);
  const [detail, setDetail] = useState<SubmissionDetail | null>(null);
  const [statusFilter, setStatusFilter] = useState('');
  const [langFilter, setLangFilter] = useState('');

  useEffect(() => {
    // Fetch recent submissions from all problems. The API doesn't have a global
    // submissions list endpoint, so we fetch the first 10 problems' submissions.
    const api = axios.create({ baseURL: '/api' });
    api.get('/problems').then(async (res) => {
      const problems = res.data as { id: number }[];
      const all: Submission[] = [];
      for (const p of problems.slice(0, 20)) {
        try {
          const r = await api.get<Submission[]>(`/problems/${p.id}/submissions`);
          all.push(...r.data);
        } catch { /* skip */ }
      }
      all.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
      setSubmissions(all);
    }).finally(() => setLoading(false));
  }, []);

  const filtered = submissions
    .filter(s => !statusFilter || s.status === statusFilter)
    .filter(s => !langFilter || s.language === langFilter);

  const viewDetail = async (id: number) => {
    const d = await getSubmission(id);
    setDetail(d);
  };

  const statuses = [...new Set(submissions.map(s => s.status))];
  const languages = [...new Set(submissions.map(s => s.language))];

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Submission Browser</h1>

      <div className="flex gap-3 mb-4">
        <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} className="px-3 py-1.5 bg-gray-800 border border-gray-700 rounded text-white text-sm">
          <option value="">All Statuses</option>
          {statuses.map(s => <option key={s} value={s}>{s.replace('_', ' ')}</option>)}
        </select>
        <select value={langFilter} onChange={e => setLangFilter(e.target.value)} className="px-3 py-1.5 bg-gray-800 border border-gray-700 rounded text-white text-sm">
          <option value="">All Languages</option>
          {languages.map(l => <option key={l} value={l}>{l}</option>)}
        </select>
        <span className="text-gray-500 text-sm self-center">{filtered.length} submissions</span>
      </div>

      {loading ? (
        <p className="text-gray-400">Loading submissions...</p>
      ) : (
        <div className="flex gap-6">
          <div className="flex-1">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-gray-400 border-b border-gray-800">
                  <th className="py-2 px-3">ID</th>
                  <th className="py-2 px-3">Problem</th>
                  <th className="py-2 px-3">Language</th>
                  <th className="py-2 px-3">Status</th>
                  <th className="py-2 px-3">Time</th>
                  <th className="py-2 px-3">Date</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map(s => (
                  <tr
                    key={s.id}
                    onClick={() => viewDetail(s.id)}
                    className={`border-b border-gray-800 cursor-pointer hover:bg-gray-900/50 ${detail?.submission.id === s.id ? 'bg-gray-900' : ''}`}
                  >
                    <td className="py-2 px-3 text-gray-400">#{s.id}</td>
                    <td className="py-2 px-3 text-white">Problem #{s.problem_id}</td>
                    <td className="py-2 px-3 text-gray-300">{s.language}</td>
                    <td className={`py-2 px-3 capitalize ${STATUS_COLORS[s.status] || 'text-gray-400'}`}>{s.status.replace('_', ' ')}</td>
                    <td className="py-2 px-3 text-gray-500">{s.time_ms != null ? `${s.time_ms}ms` : '-'}</td>
                    <td className="py-2 px-3 text-gray-500">{new Date(s.created_at).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            {filtered.length === 0 && <p className="text-gray-500 text-center py-8">No submissions found</p>}
          </div>

          {detail && (
            <div className="w-96 bg-gray-900 rounded-lg border border-gray-800 p-4 max-h-[calc(100vh-200px)] overflow-y-auto">
              <h3 className="text-white font-semibold mb-3">Submission #{detail.submission.id}</h3>
              <div className="space-y-2 text-sm mb-4">
                <p><span className="text-gray-400">Status:</span> <span className={STATUS_COLORS[detail.submission.status] || 'text-white'}>{detail.submission.status}</span></p>
                <p><span className="text-gray-400">Language:</span> <span className="text-white">{detail.submission.language}</span></p>
                <p><span className="text-gray-400">Time:</span> <span className="text-white">{detail.submission.time_ms ?? '-'}ms</span></p>
              </div>
              <h4 className="text-gray-400 text-xs font-semibold mb-2">CODE</h4>
              <pre className="text-xs text-gray-300 bg-gray-950 p-3 rounded overflow-x-auto mb-4 max-h-40 overflow-y-auto">{detail.submission.code}</pre>
              {detail.results.length > 0 && (
                <>
                  <h4 className="text-gray-400 text-xs font-semibold mb-2">TEST RESULTS</h4>
                  <div className="space-y-1">
                    {detail.results.map((r, i) => (
                      <div key={r.id} className="flex items-center gap-2 p-2 rounded bg-gray-800 text-xs">
                        <span className={`w-2 h-2 rounded-full ${r.status === 'accepted' ? 'bg-green-400' : 'bg-red-400'}`} />
                        <span className="text-gray-300">{r.is_hidden ? `Hidden #${i+1}` : `Test #${i+1}`}</span>
                        <span className={`ml-auto ${r.status === 'accepted' ? 'text-green-400' : 'text-red-400'}`}>{r.status}</span>
                      </div>
                    ))}
                  </div>
                </>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
