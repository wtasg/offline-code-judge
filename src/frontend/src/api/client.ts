import axios from 'axios';
import type {
  Problem, ProblemTemplate, Submission, SubmissionDetail, PathSummary, PathDetail, Progress,
  AnalyticsOverview, DailyActivity, LanguageStat, DifficultyStat,
  AuditLog, AuditFilter, AuditActionStat,
} from '../types';

const api = axios.create({
  baseURL: '/api',
});

// Problems
export const getProblems = (difficulty?: string) =>
  api.get<Problem[]>('/problems', { params: difficulty ? { difficulty } : {} }).then(r => r.data);

export const getProblem = (id: number) =>
  api.get<{ problem: Problem; test_cases: TestCase[]; templates: ProblemTemplate[] }>(`/problems/${id}`).then(r => r.data);

export const getProblemTemplates = (id: number) =>
  api.get<ProblemTemplate[]>(`/problems/${id}/templates`).then(r => r.data);

export const upsertProblemTemplate = (id: number, language: string, template_code: string) =>
  api.put<ProblemTemplate>(`/problems/${id}/templates/${language}`, { template_code }).then(r => r.data);

export const deleteProblemTemplate = (id: number, language: string) =>
  api.delete(`/problems/${id}/templates/${language}`);

export const createProblem = (data: Partial<Problem>) =>
  api.post<Problem>('/problems', data).then(r => r.data);

export const updateProblem = (id: number, data: Partial<Problem>) =>
  api.put<Problem>(`/problems/${id}`, data).then(r => r.data);

export const deleteProblem = (id: number) =>
  api.delete(`/problems/${id}`);

// Submissions
export const submitCode = (data: { problem_id: number; language: string; code: string }) =>
  api.post<Submission>('/submissions', data).then(r => r.data);

export const getSubmission = (id: number) =>
  api.get<SubmissionDetail>(`/submissions/${id}`).then(r => r.data);

export const getSubmissions = (problemId: number) =>
  api.get<Submission[]>(`/problems/${problemId}/submissions`).then(r => r.data);

// Paths
export const getPaths = () =>
  api.get<PathSummary[]>('/paths').then(r => r.data);

export const getPath = (id: number) =>
  api.get<PathDetail>(`/paths/${id}`).then(r => r.data);

// Progress
export const getProgress = () =>
  api.get<Progress>('/progress').then(r => r.data);

// Re-export types used in API responses
import type { TestCase } from '../types';

// Analytics
export const getAnalyticsOverview = () =>
  api.get<AnalyticsOverview>('/analytics/overview').then(r => r.data);

export const getAnalyticsActivity = (range: string) =>
  api.get<DailyActivity[]>('/analytics/activity', { params: { range } }).then(r => r.data);

export const getAnalyticsLanguages = () =>
  api.get<LanguageStat[]>('/analytics/languages').then(r => r.data);

export const getAnalyticsDifficulty = () =>
  api.get<DifficultyStat[]>('/analytics/difficulty').then(r => r.data);

// Audit logs
export const getAuditLogs = (filter: AuditFilter) =>
  api.get<{ logs: AuditLog[]; total: number }>('/admin/audit-logs', { params: filter }).then(r => r.data);

export const getAuditStats = () =>
  api.get<AuditActionStat[]>('/admin/audit-logs/stats').then(r => r.data);
