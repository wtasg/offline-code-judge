import type { SubmissionResult } from '../types';

export default function TestResults({ results }: { results: SubmissionResult[] }) {
  if (results.length === 0) return null;

  return (
    <div className="space-y-2">
      <h3 className="text-sm font-semibold text-gray-400">Test Results</h3>
      {results.map((r, i) => (
        <div
          key={r.id}
          className="flex items-center gap-3 p-3 rounded bg-gray-900 border border-gray-800"
        >
          <span className={`w-2 h-2 rounded-full ${
            r.status === 'accepted' ? 'bg-green-400' :
            r.status === 'pending' ? 'bg-gray-400' :
            'bg-red-400'
          }`} />
          <span className="text-gray-300 text-sm flex-1">
            {r.is_hidden ? `Hidden Test ${i + 1}` : `Test ${i + 1}`}
          </span>
          <span className={`text-xs ${
            r.status === 'accepted' ? 'text-green-400' : 'text-red-400'
          }`}>
            {r.status === 'accepted' ? 'Passed' : r.status.replace('_', ' ')}
          </span>
          {r.time_ms != null && (
            <span className="text-gray-600 text-xs">{r.time_ms}ms</span>
          )}
        </div>
      ))}
      {results.some((r) => !r.is_hidden && r.status !== 'accepted' && r.stdout) && (
        <div className="mt-3">
          <h4 className="text-xs text-gray-500 mb-1">Output</h4>
          {results
            .filter((r) => !r.is_hidden && r.status !== 'accepted')
            .map((r) => (
              <div key={r.id} className="mb-2">
                {r.stdout && (
                  <pre className="text-xs text-gray-300 bg-gray-950 p-2 rounded overflow-x-auto">
                    {r.stdout}
                  </pre>
                )}
                {r.stderr && (
                  <pre className="text-xs text-red-400 bg-gray-950 p-2 rounded overflow-x-auto mt-1">
                    {r.stderr}
                  </pre>
                )}
              </div>
            ))}
        </div>
      )}
    </div>
  );
}
