import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { Problem, ProblemTemplate, TestCase } from '../types';
import { getProblems, getProblem } from '../api/client';

interface ProblemStore {
  problems: Problem[];
  currentProblem: Problem | null;
  testCases: TestCase[];
  templates: ProblemTemplate[];
  loading: boolean;
  error: string | null;
  filter: string;
  setFilter: (f: string) => void;
  fetchProblems: () => Promise<void>;
  fetchProblem: (id: number) => Promise<void>;
}

export const useProblemStore = create<ProblemStore>()(
  persist((set) => ({
  problems: [],
  currentProblem: null,
  testCases: [],
  templates: [],
  loading: false,
  error: null,
  filter: '',

  setFilter: (filter) => set({ filter }),

  fetchProblems: async () => {
    set({ loading: true, error: null });
    try {
      const problems = await getProblems();
      set({ problems, loading: false });
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Failed to fetch problems';
      set({ loading: false, error: errorMsg });
    }
  },

  fetchProblem: async (id: number) => {
    set({ loading: true, error: null });
    try {
      const data = await getProblem(id);
      set({
        currentProblem: data.problem,
        testCases: data.test_cases,
        templates: data.templates ?? [],
        loading: false,
        error: null,
      });
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : `Problem ${id} not found`;
      // Create a default problem so the UI doesn't get stuck on "Loading..."
      const defaultProblem: Problem = {
        id,
        title: `Problem ${id}`,
        description: 'This problem was not found in the database.',
        difficulty: 'easy',
        constraints_json: {},
        limits_json: { time_ms: 1000, memory_mb: 256 },
        interface_json: {},
        created_at: new Date().toISOString(),
      };
      set({ 
        currentProblem: defaultProblem,
        testCases: [],
        templates: [],
        loading: false, 
        error: errorMsg,
      });
    }
  },
  }), {
    name: 'problem-store',
    partialize: (state) => ({
      filter: state.filter,
    }),
  })
);
