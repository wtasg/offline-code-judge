import type { Submission } from '../types';

const statusLabel: Record<string, { text: string; color: string }> = {
  pending: { text: 'Pending', color: 'text-gray-400' },
  running: { text: 'Running...', color: 'text-yellow-400' },
  accepted: { text: 'Accepted', color: 'text-green-400' },
  wrong_answer: { text: 'Wrong Answer', color: 'text-red-400' },
  time_limit: { text: 'Time Limit Exceeded', color: 'text-orange-400' },
  memory_limit: { text: 'Memory Limit Exceeded', color: 'text-orange-400' },
  runtime_error: { text: 'Runtime Error', color: 'text-red-400' },
  compile_error: { text: 'Compile Error', color: 'text-red-400' },
};

export default function OutputPanel({ submission }: { submission: Submission }) {
  const status = statusLabel[submission.status] || { text: submission.status, color: 'text-gray-400' };

  return (
    <div className="mb-4">
      <div className="flex items-center gap-4 mb-2">
        <span className={`text-lg font-semibold ${status.color}`}>{status.text}</span>
        {submission.time_ms != null && (
          <span className="text-gray-500 text-sm">{submission.time_ms} ms</span>
        )}
        {submission.memory_kb != null && submission.memory_kb > 0 && (
          <span className="text-gray-500 text-sm">{submission.memory_kb} KB</span>
        )}
      </div>
    </div>
  );
}
