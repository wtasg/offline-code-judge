export interface Problem {
  id: number;
  title: string;
  description: string;
  difficulty: 'easy' | 'medium' | 'hard';
  constraints_json: Record<string, unknown>;
  limits_json: { time_ms: number; memory_mb: number };
  interface_json: Record<string, unknown>;
  created_at: string;
}

export interface ProblemTemplate {
  id: number;
  problem_id: number;
  language: string;
  template_code: string;
  updated_at: string;
}

export interface TestCase {
  id: number;
  problem_id: number;
  input: string;
  output: string;
  is_hidden: boolean;
}

export interface Submission {
  id: number;
  user_id: number;
  problem_id: number;
  language: string;
  code: string;
  status: string;
  time_ms: number | null;
  memory_kb: number | null;
  created_at: string;
}

export interface SubmissionResult {
  id: number;
  submission_id: number;
  test_case_id: number;
  status: string;
  time_ms: number | null;
  memory_kb: number | null;
  stdout: string;
  stderr: string;
  is_hidden: boolean;
}

export interface SubmissionDetail {
  submission: Submission;
  results: SubmissionResult[];
}

export interface PathSummary {
  id: number;
  name: string;
  description: string;
  created_at: string;
}

export interface PathNode {
  id: number;
  path_id: number;
  problem_id: number;
  order_index: number;
  problem: Problem;
  solved: boolean;
}

export interface PathDetail extends PathSummary {
  nodes: PathNode[];
}

export interface Progress {
  solved: number;
  attempted: number;
  activity: { day: string; count: number }[];
}

// Analytics types
export interface AnalyticsOverview {
  solved: number;
  total_submissions: number;
  streak_days: number;
  avg_time_ms: number;
}

export interface DailyActivity {
  date: string;
  count: number;
}

export interface LanguageStat {
  language: string;
  count: number;
}

export interface DifficultyStat {
  difficulty: string;
  solved: number;
  attempted: number;
  total: number;
}

// Audit types
export interface AuditLog {
  id: number;
  timestamp: string;
  user_id: number;
  action: string;
  entity_type: string;
  entity_id: number;
  detail: Record<string, unknown> | null;
  ip_address: string;
  user_agent: string;
  method: string;
  path: string;
  status_code: number;
  duration_ms: number;
}

export interface AuditFilter {
  action?: string;
  entity_type?: string;
  start_date?: string;
  end_date?: string;
  limit: number;
  offset: number;
}

export interface AuditActionStat {
  action: string;
  count: number;
}
