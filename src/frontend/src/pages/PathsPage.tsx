import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { getPaths, getPath } from '../api/client';
import type { PathSummary, PathDetail } from '../types';

export default function PathsPage() {
  const [paths, setPaths] = useState<PathSummary[]>([]);
  const [selectedPath, setSelectedPath] = useState<PathDetail | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getPaths()
      .then(setPaths)
      .finally(() => setLoading(false));
  }, []);

  const selectPath = async (id: number) => {
    const detail = await getPath(id);
    setSelectedPath(detail);
  };

  if (loading) return <p className="p-6 text-gray-400">Loading...</p>;

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Learning Paths</h1>

      <div className="grid grid-cols-3 gap-4 mb-8">
        {paths.map((p) => (
          <button
            key={p.id}
            onClick={() => selectPath(p.id)}
            className={`text-left p-4 rounded-lg border cursor-pointer ${
              selectedPath?.id === p.id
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

      {selectedPath && (
        <div>
          <h2 className="text-lg font-semibold text-white mb-4">{selectedPath.name}</h2>
          <div className="space-y-2">
            {selectedPath.nodes?.map((node, i) => (
              <Link
                key={node.id}
                to={`/problems/${node.problem_id}`}
                className="flex items-center gap-4 p-4 rounded-lg bg-gray-900 border border-gray-800 hover:border-violet-600 no-underline transition-colors"
              >
                <span className="text-gray-500 w-8 text-center">{i + 1}</span>
                <span className="text-white flex-1">{node.problem?.title}</span>
                {node.solved ? (
                  <span className="text-green-400 text-sm">Solved</span>
                ) : (
                  <span className="text-gray-600 text-sm">Not solved</span>
                )}
              </Link>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
