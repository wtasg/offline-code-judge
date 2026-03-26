import { useEffect, useState } from 'react';
import { getPaths, getPath } from '../../api/client';
import type { PathSummary, PathDetail } from '../../types';

export default function PathManagement() {
  const [paths, setPaths] = useState<PathSummary[]>([]);
  const [selected, setSelected] = useState<PathDetail | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getPaths().then(setPaths).finally(() => setLoading(false));
  }, []);

  const selectPath = async (id: number) => {
    const detail = await getPath(id);
    setSelected(detail);
  };

  if (loading) return <p className="p-6 text-gray-400">Loading...</p>;

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Path Management</h1>
      <div className="grid grid-cols-3 gap-4 mb-6">
        {paths.map(p => (
          <button
            key={p.id}
            onClick={() => selectPath(p.id)}
            className={`text-left p-4 rounded-lg border cursor-pointer ${
              selected?.id === p.id
                ? 'bg-violet-900/30 border-violet-600'
                : 'bg-gray-900 border-gray-800 hover:border-gray-600'
            }`}
          >
            <h3 className="text-white font-medium">{p.name}</h3>
            <p className="text-gray-400 text-sm mt-1">{p.description}</p>
          </button>
        ))}
        {paths.length === 0 && (
          <p className="text-gray-500 col-span-3 text-center py-8">No paths created yet</p>
        )}
      </div>
      {selected && (
        <div className="bg-gray-900 rounded-lg border border-gray-800 p-4">
          <h2 className="text-lg font-semibold text-white mb-4">{selected.name}</h2>
          <p className="text-gray-400 text-sm mb-4">{selected.description}</p>
          <div className="space-y-2">
            {selected.nodes?.map((node, i) => (
              <div key={node.id} className="flex items-center gap-4 p-3 rounded bg-gray-800 border border-gray-700">
                <span className="text-gray-500 w-8 text-center">{i + 1}</span>
                <span className="text-white flex-1">{node.problem?.title || `Problem #${node.problem_id}`}</span>
                <span className={node.solved ? 'text-green-400 text-sm' : 'text-gray-600 text-sm'}>
                  {node.solved ? 'Solved' : 'Unsolved'}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
