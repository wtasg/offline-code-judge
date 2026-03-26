import { useEffect, useState } from 'react';
import { getProblems, createProblem, updateProblem, deleteProblem } from '../../api/client';
import type { Problem } from '../../types';

const DIFF_COLORS: Record<string, string> = {
  easy: 'text-green-400', medium: 'text-yellow-400', hard: 'text-red-400',
};

export default function ProblemManagement() {
  const [problems, setProblems] = useState<Problem[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<Partial<Problem> | null>(null);
  const [search, setSearch] = useState('');
  const [sortKey, setSortKey] = useState<'id' | 'title' | 'difficulty'>('id');
  const [sortAsc, setSortAsc] = useState(true);

  const load = () => {
    setLoading(true);
    getProblems().then(setProblems).finally(() => setLoading(false));
  };

  useEffect(() => { load(); }, []);

  const filtered = problems
    .filter(p => p.title.toLowerCase().includes(search.toLowerCase()))
    .sort((a, b) => {
      const av = a[sortKey], bv = b[sortKey];
      const cmp = typeof av === 'number' ? av - (bv as number) : String(av).localeCompare(String(bv));
      return sortAsc ? cmp : -cmp;
    });

  const toggleSort = (key: typeof sortKey) => {
    if (sortKey === key) setSortAsc(!sortAsc);
    else { setSortKey(key); setSortAsc(true); }
  };

  const handleSave = async () => {
    if (!editing) return;
    if (editing.id) {
      await updateProblem(editing.id, editing);
    } else {
      await createProblem(editing);
    }
    setEditing(null);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm('Delete this problem?')) return;
    await deleteProblem(id);
    load();
  };

  return (
    <div className="p-6">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-white">Problem Management</h1>
        <button
          onClick={() => setEditing({ title: '', description: '', difficulty: 'easy' })}
          className="px-4 py-2 bg-violet-600 text-white text-sm rounded hover:bg-violet-700 cursor-pointer border-0"
        >
          New Problem
        </button>
      </div>

      <input
        type="text"
        placeholder="Search problems..."
        value={search}
        onChange={e => setSearch(e.target.value)}
        className="w-full mb-4 px-4 py-2 bg-gray-900 border border-gray-700 rounded text-white text-sm"
      />

      {editing && (
        <div className="mb-6 bg-gray-900 border border-gray-700 rounded-lg p-4">
          <h3 className="text-white font-semibold mb-3">{editing.id ? 'Edit' : 'New'} Problem</h3>
          <div className="space-y-3">
            <input
              placeholder="Title"
              value={editing.title || ''}
              onChange={e => setEditing({ ...editing, title: e.target.value })}
              className="w-full px-3 py-2 bg-gray-800 border border-gray-700 rounded text-white text-sm"
            />
            <textarea
              placeholder="Description"
              value={editing.description || ''}
              onChange={e => setEditing({ ...editing, description: e.target.value })}
              rows={6}
              className="w-full px-3 py-2 bg-gray-800 border border-gray-700 rounded text-white text-sm resize-y"
            />
            <select
              value={editing.difficulty || 'easy'}
              onChange={e => setEditing({ ...editing, difficulty: e.target.value as Problem['difficulty'] })}
              className="px-3 py-2 bg-gray-800 border border-gray-700 rounded text-white text-sm"
            >
              <option value="easy">Easy</option>
              <option value="medium">Medium</option>
              <option value="hard">Hard</option>
            </select>
            <div className="flex gap-2">
              <button onClick={handleSave} className="px-4 py-2 bg-violet-600 text-white text-sm rounded cursor-pointer border-0">Save</button>
              <button onClick={() => setEditing(null)} className="px-4 py-2 bg-gray-700 text-white text-sm rounded cursor-pointer border-0">Cancel</button>
            </div>
          </div>
        </div>
      )}

      {loading ? (
        <p className="text-gray-400">Loading...</p>
      ) : (
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-gray-400 border-b border-gray-800">
              <th className="py-2 px-3 cursor-pointer" onClick={() => toggleSort('id')}>ID {sortKey === 'id' && (sortAsc ? '↑' : '↓')}</th>
              <th className="py-2 px-3 cursor-pointer" onClick={() => toggleSort('title')}>Title {sortKey === 'title' && (sortAsc ? '↑' : '↓')}</th>
              <th className="py-2 px-3 cursor-pointer" onClick={() => toggleSort('difficulty')}>Difficulty {sortKey === 'difficulty' && (sortAsc ? '↑' : '↓')}</th>
              <th className="py-2 px-3">Created</th>
              <th className="py-2 px-3">Actions</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map(p => (
              <tr key={p.id} className="border-b border-gray-800 hover:bg-gray-900/50">
                <td className="py-2 px-3 text-gray-400">#{p.id}</td>
                <td className="py-2 px-3 text-white">{p.title}</td>
                <td className={`py-2 px-3 capitalize ${DIFF_COLORS[p.difficulty]}`}>{p.difficulty}</td>
                <td className="py-2 px-3 text-gray-500">{new Date(p.created_at).toLocaleDateString()}</td>
                <td className="py-2 px-3">
                  <button onClick={() => setEditing(p)} className="text-violet-400 hover:text-violet-300 mr-3 bg-transparent border-0 cursor-pointer text-sm">Edit</button>
                  <button onClick={() => handleDelete(p.id)} className="text-red-400 hover:text-red-300 bg-transparent border-0 cursor-pointer text-sm">Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
