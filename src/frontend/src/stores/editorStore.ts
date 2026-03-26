import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { ProblemTemplate, Submission, SubmissionResult } from '../types';
import { submitCode, getSubmission } from '../api/client';

interface EditorStore {
  language: string;
  code: string;
  submitting: boolean;
  currentSubmission: Submission | null;
  results: SubmissionResult[];
  polling: boolean;
  templates: Record<string, string>;
  setLanguage: (lang: string) => void;
  setCode: (code: string) => void;
  submit: (problemId: number) => Promise<void>;
  pollResults: (submissionId: number) => Promise<void>;
  loadTemplates: (templates: ProblemTemplate[]) => void;
  reset: () => void;
}

const DEFAULT_CODE: Record<string, string> = {
  python: '# Write your solution here\nimport sys\n\ndef solve():\n    pass\n\nsolve()\n',
  javascript: '// Write your solution here\nconst readline = require("readline");\nconst rl = readline.createInterface({ input: process.stdin });\nconst lines = [];\nrl.on("line", l => lines.push(l));\nrl.on("close", () => {\n  // solve\n});\n',
  typescript_v6: '// Write your solution here\nconst readline = require("readline");\nconst rl = readline.createInterface({ input: process.stdin });\nconst lines: string[] = [];\nrl.on("line", (line: string) => lines.push(line));\nrl.on("close", () => {\n  // solve\n});\n',
  go: 'package main\n\nimport (\n\t"fmt"\n)\n\nfunc main() {\n\tfmt.Println("hello")\n}\n',
};

export const useEditorStore = create<EditorStore>()(
  persist((set, get) => ({
  language: 'python',
  code: DEFAULT_CODE['python'],
  submitting: false,
  currentSubmission: null,
  results: [],
  polling: false,
  templates: {},

  setLanguage: (language) => {
    const { templates } = get();
    const code = templates[language] ?? DEFAULT_CODE[language] ?? '';
    set({ language, code });
  },

  setCode: (code) => set({ code }),

  submit: async (problemId: number) => {
    const { language, code } = get();
    set({ submitting: true, currentSubmission: null, results: [] });
    try {
      const sub = await submitCode({ problem_id: problemId, language, code });
      set({ currentSubmission: sub, submitting: false });
      // Start polling for results
      get().pollResults(sub.id);
    } catch {
      set({ submitting: false });
    }
  },

  pollResults: async (submissionId: number) => {
    set({ polling: true });
    const poll = async () => {
      try {
        const data = await getSubmission(submissionId);
        set({ currentSubmission: data.submission, results: data.results });
        if (data.submission.status === 'pending' || data.submission.status === 'running') {
          setTimeout(poll, 1000);
        } else {
          set({ polling: false });
        }
      } catch {
        set({ polling: false });
      }
    };
    poll();
  },

  reset: () => set({
    currentSubmission: null,
    results: [],
    polling: false,
    templates: {},
  }),

  loadTemplates: (templates: ProblemTemplate[]) => {
    const templateMap: Record<string, string> = {};
    for (const t of templates) {
      templateMap[t.language] = t.template_code;
    }
    const lang = get().language;
    const code = templateMap[lang] ?? DEFAULT_CODE[lang] ?? '';
    set({ templates: templateMap, code });
  },
  }), {
    name: 'editor-store',
    partialize: (state) => ({
      language: state.language,
      code: state.code,
    }),
  })
);
