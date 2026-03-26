import { useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useProblemStore } from '../stores/problemStore';

const difficultyColor: Record<string, string> = {
  easy: 'text-green-400',
  medium: 'text-yellow-400',
  hard: 'text-red-400',
};

export default function ProblemList() {
  const { problems, loading, filter, setFilter, fetchProblems } = useProblemStore();

  useEffect(() => {
    fetchProblems();
  }, [fetchProblems]);

  const filtered = filter
    ? problems.filter((p) => p.difficulty === filter)
    : problems;

  return (
    <div className="p-6">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-white">Problems</h1>
        <div className="flex gap-2">
          {['', 'easy', 'medium', 'hard'].map((d) => (
            <button
              key={d}
              onClick={() => setFilter(d)}
              className={`px-3 py-1 rounded text-sm cursor-pointer border-0 ${
                filter === d
                  ? 'bg-violet-600 text-white'
                  : 'bg-gray-800 text-gray-400 hover:text-white'
              }`}
            >
              {d || 'All'}
            </button>
          ))}
        </div>
      </div>

      {loading ? (
        <p className="text-gray-400">Loading...</p>
      ) : (
        <div className="space-y-2">
          {filtered.map((problem) => (
            <Link
              key={problem.id}
              to={`/problems/${problem.id}`}
              className="block p-4 rounded-lg bg-gray-900 border border-gray-800 hover:border-violet-600 no-underline transition-colors"
            >
              <div className="flex items-center justify-between">
                <div>
                  <span className="text-gray-500 mr-3">#{problem.id}</span>
                  <span className="text-white font-medium">{problem.title}</span>
                </div>
                <span className={`text-sm capitalize ${difficultyColor[problem.difficulty]}`}>
                  {problem.difficulty}
                </span>
              </div>
            </Link>
          ))}
          {filtered.length === 0 && (
            <p className="text-gray-500 text-center py-8">No problems found</p>
          )}
        </div>
      )}
    </div>
  );
}
