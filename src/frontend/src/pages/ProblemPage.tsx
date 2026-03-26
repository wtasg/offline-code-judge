import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import Editor from '@monaco-editor/react';
import { useProblemStore } from '../stores/problemStore';
import { useEditorStore } from '../stores/editorStore';
import TestResults from '../components/TestResults';
import OutputPanel from '../components/OutputPanel';

const langToMonaco: Record<string, string> = {
  python: 'python',
  javascript: 'javascript',
  typescript_v6: 'typescript',
  go: 'go',
};

function getSignatureHint(interfaceJson: Record<string, unknown>): string | null {
  try {
    const iface = interfaceJson as {
      function_name?: string;
      input_mode?: string;
      arguments?: { name: string; type: string }[];
      return?: { type: string };
    };
    if (iface.input_mode !== 'platform_wrapper' || !iface.function_name) return null;
    const args = (iface.arguments ?? [])
      .filter(a => !a.name.startsWith('_'))
      .map(a => `${a.name}: ${a.type}`)
      .join(', ');
    const ret = iface.return?.type ?? 'void';
    return `${iface.function_name}(${args}) → ${ret}`;
  } catch {
    return null;
  }
}

export default function ProblemPage() {
  const { id } = useParams<{ id: string }>();
  const { currentProblem, testCases, templates, loading, error, fetchProblem } = useProblemStore();
  const {
    language, code, submitting, currentSubmission, results, polling,
    setLanguage, setCode, submit, reset, loadTemplates,
  } = useEditorStore();

  // Panel state with localStorage persistence
  const [problemPanelVisible, setProblemPanelVisible] = useState(() => {
    const saved = localStorage.getItem('problemPanelVisible');
    return saved !== null ? JSON.parse(saved) : true;
  });
  const [outputPanelVisible, setOutputPanelVisible] = useState(() => {
    const saved = localStorage.getItem('outputPanelVisible');
    return saved !== null ? JSON.parse(saved) : true;
  });
  const [problemWidth, setProblemWidth] = useState(() => {
    const saved = localStorage.getItem('problemWidth');
    return saved !== null ? parseFloat(saved) : 50;
  });
  const [outputHeight, setOutputHeight] = useState(() => {
    const saved = localStorage.getItem('outputHeight');
    return saved !== null ? parseFloat(saved) : 256;
  });
  const [isDraggingVertical, setIsDraggingVertical] = useState(false);
  const [isDraggingHorizontal, setIsDraggingHorizontal] = useState(false);
  const [dragState, setDragState] = useState<{ initialY: number; initialHeight: number } | null>(null);
  const [editorReady, setEditorReady] = useState(false);

  // Persist panel visibility and sizes to localStorage
  useEffect(() => {
    localStorage.setItem('problemPanelVisible', JSON.stringify(problemPanelVisible));
  }, [problemPanelVisible]);

  useEffect(() => {
    localStorage.setItem('outputPanelVisible', JSON.stringify(outputPanelVisible));
  }, [outputPanelVisible]);

  useEffect(() => {
    localStorage.setItem('problemWidth', JSON.stringify(problemWidth));
  }, [problemWidth]);

  useEffect(() => {
    localStorage.setItem('outputHeight', JSON.stringify(outputHeight));
  }, [outputHeight]);

  useEffect(() => {
    if (id) {
      fetchProblem(parseInt(id));
      reset();
    }
  }, [id, fetchProblem, reset]);

  useEffect(() => {
    if (templates.length > 0) {
      loadTemplates(templates);
    }
  }, [templates, loadTemplates]);

  const handleVerticalDragStart = () => {
    setIsDraggingVertical(true);
  };

  const handleHorizontalDragStart = (e: React.MouseEvent) => {
    setIsDraggingHorizontal(true);
    setDragState({ initialY: e.clientY, initialHeight: outputHeight });
  };

  useEffect(() => {
    const handleMouseMove = (e: MouseEvent) => {
      if (isDraggingVertical) {
        const container = document.getElementById('problem-page-container');
        if (container) {
          const newWidth = Math.max(20, Math.min(80, (e.clientX / container.clientWidth) * 100));
          setProblemWidth(newWidth);
        }
      }
      if (isDraggingHorizontal && dragState) {
        const deltaY = e.clientY - dragState.initialY; // Positive when dragging down, negative when dragging up
        const newHeight = Math.max(100, dragState.initialHeight - deltaY); // Subtract so dragging up increases editor space
        setOutputHeight(newHeight);
      }
    };

    const handleMouseUp = () => {
      setIsDraggingVertical(false);
      setIsDraggingHorizontal(false);
      setDragState(null);
    };

    if (isDraggingVertical || isDraggingHorizontal) {
      document.addEventListener('mousemove', handleMouseMove);
      document.addEventListener('mouseup', handleMouseUp);
      return () => {
        document.removeEventListener('mousemove', handleMouseMove);
        document.removeEventListener('mouseup', handleMouseUp);
      };
    }
  }, [isDraggingVertical, isDraggingHorizontal, dragState]);

  if (loading || !currentProblem) {
    return <p className="p-6 text-gray-400">Loading...</p>;
  }

  if (error && !currentProblem?.description) {
    return (
      <div className="p-6 text-gray-300">
        <p className="text-red-400 mb-4">Error: {error}</p>
        <p className="text-sm text-gray-400">The problem could not be found in the database. You can still write and test code below.</p>
      </div>
    );
  }

  const signatureHint = getSignatureHint(currentProblem.interface_json);

  return (
    <div id="problem-page-container" className="flex h-[calc(100vh-53px)] bg-gray-950">
      {/* Left: Problem Description Panel */}
      {problemPanelVisible && (
        <div className="flex flex-col border-r border-gray-800" style={{ width: `${problemWidth}%` }}>
          <div className="flex items-center justify-between p-3 border-b border-gray-800 bg-gray-900">
            <h2 className="text-sm font-semibold text-white">Problem</h2>
            <button
              onClick={() => setProblemPanelVisible(false)}
              className="text-gray-400 hover:text-white text-lg cursor-pointer border-0 bg-transparent p-0 leading-none"
              title="Minimize Problem Panel"
            >
              ✕
            </button>
          </div>
          <div className="flex-1 overflow-y-auto p-6">
            <h1 className="text-xl font-bold text-white mb-2">{currentProblem.title}</h1>
            <span className={`text-sm capitalize px-2 py-0.5 rounded ${
              currentProblem.difficulty === 'easy' ? 'bg-green-900 text-green-400' :
              currentProblem.difficulty === 'medium' ? 'bg-yellow-900 text-yellow-400' :
              'bg-red-900 text-red-400'
            }`}>
              {currentProblem.difficulty}
            </span>

            <div className="mt-4 text-gray-300 whitespace-pre-wrap leading-relaxed">
              {currentProblem.description}
            </div>

            {testCases.length > 0 && (
              <div className="mt-6">
                <h2 className="text-lg font-semibold text-white mb-3">Examples</h2>
                {testCases.map((tc, i) => (
                  <div key={tc.id} className="mb-4 bg-gray-900 rounded-lg p-4 border border-gray-800">
                    <p className="text-sm text-gray-400 mb-2">Example {i + 1}</p>
                    <div className="grid grid-cols-2 gap-4">
                      <div>
                        <p className="text-xs text-gray-500 mb-1">Input</p>
                        <pre className="text-sm text-gray-300 bg-gray-950 p-2 rounded overflow-x-auto">{tc.input}</pre>
                      </div>
                      <div>
                        <p className="text-xs text-gray-500 mb-1">Output</p>
                        <pre className="text-sm text-gray-300 bg-gray-950 p-2 rounded overflow-x-auto">{tc.output}</pre>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}

      {/* Vertical divider */}
      {problemPanelVisible && (
        <div
          onMouseDown={handleVerticalDragStart}
          className="w-1 bg-gray-700 hover:bg-violet-600 cursor-col-resize transition-colors"
          title="Drag to resize"
        />
      )}

      {/* Right: Editor + Results */}
      <div id="editor-container" className="flex flex-col flex-1">
        {/* Toolbar */}
        <div className="flex items-center justify-between p-3 border-b border-gray-800 bg-gray-950">
          <div className="flex items-center gap-2">
            {!problemPanelVisible && (
              <button
                onClick={() => setProblemPanelVisible(true)}
                className="px-2 py-1 text-xs bg-gray-800 text-gray-300 hover:text-white rounded border border-gray-700 cursor-pointer"
                title="Show Problem Panel"
              >
                Show Problem
              </button>
            )}
            <select
              value={language}
              onChange={(e) => setLanguage(e.target.value)}
              className="bg-gray-800 text-white text-sm px-3 py-1.5 rounded border border-gray-700"
            >
              <option value="python">Python</option>
              <option value="javascript">JavaScript</option>
              <option value="typescript_v6">TypeScript v6</option>
              <option value="go">Go</option>
            </select>
          </div>

          {signatureHint && (
            <span className="text-xs text-gray-400 font-mono truncate max-w-xs" title={signatureHint}>
              {signatureHint}
            </span>
          )}

          <button
            onClick={() => submit(currentProblem.id)}
            disabled={submitting || polling}
            className="px-4 py-1.5 bg-violet-600 text-white text-sm rounded hover:bg-violet-700 disabled:opacity-50 cursor-pointer border-0"
          >
            {submitting ? 'Submitting...' : polling ? 'Judging...' : 'Submit'}
          </button>
        </div>

        {/* Editor */}
        <div
          className="flex-1 min-h-0 border-b border-gray-800 relative"
          style={{
            height: outputPanelVisible
              ? `calc(100% - ${outputHeight}px)`
              : '100%',
          }}
        >
          {!editorReady && (
            <div className="absolute inset-0 flex items-center justify-center bg-gray-950 text-gray-400 z-50">
              <div className="flex flex-col items-center gap-2">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-violet-600"></div>
                <p>Loading editor...</p>
              </div>
            </div>
          )}
          <Editor
            height="100%"
            language={langToMonaco[language] || language}
            value={code}
            onChange={(v) => setCode(v || '')}
            theme="vs-dark"
            onMount={() => setEditorReady(true)}
            options={{
              minimap: { enabled: false },
              fontSize: 14,
              scrollBeyondLastLine: false,
              padding: { top: 12 },
            }}
          />
        </div>

        {/* Horizontal divider */}
        {outputPanelVisible && (
          <div
            onMouseDown={(e) => handleHorizontalDragStart(e as unknown as React.MouseEvent)}
            className="h-1 bg-gray-700 hover:bg-violet-600 cursor-row-resize transition-colors"
            title="Drag to resize"
          />
        )}

        {/* Output Panel */}
        {outputPanelVisible && (
          <div className="flex flex-col border-t border-gray-800 bg-gray-950" style={{ height: `${outputHeight}px` }}>
            <div className="flex items-center justify-between p-2 border-b border-gray-800 bg-gray-900">
              <h2 className="text-sm font-semibold text-white">Results</h2>
              <button
                onClick={() => setOutputPanelVisible(false)}
                className="text-gray-400 hover:text-white text-lg cursor-pointer border-0 bg-transparent p-0 leading-none"
                title="Minimize Results"
              >
                ✕
              </button>
            </div>
            <div className="flex-1 overflow-y-auto p-4">
              {currentSubmission ? (
                <div>
                  <OutputPanel submission={currentSubmission} />
                  <TestResults results={results} />
                </div>
              ) : (
                <p className="text-gray-500 text-sm">Submit your code to see results</p>
              )}
            </div>
          </div>
        )}

        {/* Show Results Button */}
        {!outputPanelVisible && (
          <div className="flex items-center justify-center border-t border-gray-800 bg-gray-900 p-2">
            <button
              onClick={() => setOutputPanelVisible(true)}
              className="px-3 py-1 text-sm bg-violet-600 text-white rounded hover:bg-violet-700 cursor-pointer border-0"
            >
              Show Results
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
