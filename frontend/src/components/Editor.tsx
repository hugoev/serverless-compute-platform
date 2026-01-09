import MonacoEditor from '@monaco-editor/react';
import { Clock, Play, Rocket, Settings } from 'lucide-react';
import './Editor.css';

interface EditorProps {
    code: string;
    onChange: (code: string) => void;
    language: string;
    functionName?: string;
    onDeploy: () => void;
    onTest: () => void;
    isDeploying: boolean;
}

export function Editor({ code, onChange, language, functionName, onDeploy, onTest, isDeploying }: EditorProps) {
    return (
        <div className="editor-container glass-card">
            <div className="editor-header">
                <div className="editor-tabs">
                    <div className="editor-tab active">
                        <span className="tab-icon">📄</span>
                        {functionName ? `${functionName}.${language === 'python' ? 'py' : 'js'}` : 'untitled'}
                    </div>
                </div>
                <div className="editor-actions">
                    <button className="btn btn-secondary btn-sm" title="Settings">
                        <Settings size={14} />
                    </button>
                    <button className="btn btn-secondary btn-sm" onClick={onTest}>
                        <Play size={14} />
                        Test
                    </button>
                    <button
                        className="btn btn-primary btn-sm"
                        onClick={onDeploy}
                        disabled={isDeploying}
                    >
                        {isDeploying ? (
                            <>
                                <Clock size={14} className="animate-spin" />
                                Deploying...
                            </>
                        ) : (
                            <>
                                <Rocket size={14} />
                                Deploy
                            </>
                        )}
                    </button>
                </div>
            </div>

            <div className="monaco-wrapper">
                <MonacoEditor
                    height="100%"
                    language={language}
                    value={code}
                    onChange={(value) => onChange(value || '')}
                    theme="vs-dark"
                    options={{
                        fontSize: 14,
                        fontFamily: "'JetBrains Mono', 'Fira Code', monospace",
                        fontLigatures: true,
                        minimap: { enabled: true, scale: 0.75 },
                        scrollBeyondLastLine: false,
                        smoothScrolling: true,
                        cursorBlinking: 'smooth',
                        cursorSmoothCaretAnimation: 'on',
                        renderWhitespace: 'selection',
                        bracketPairColorization: { enabled: true },
                        guides: { bracketPairs: true },
                        padding: { top: 16, bottom: 16 },
                        lineNumbers: 'on',
                        roundedSelection: true,
                        scrollbar: {
                            verticalScrollbarSize: 8,
                            horizontalScrollbarSize: 8,
                        },
                    }}
                />
            </div>

            <div className="editor-footer">
                <div className="footer-left">
                    <span className="footer-item">
                        <span className="language-dot" /> {language === 'python' ? 'Python' : 'JavaScript'}
                    </span>
                    <span className="footer-item">UTF-8</span>
                    <span className="footer-item">LF</span>
                </div>
                <div className="footer-right">
                    <span className="footer-item">Ln 1, Col 1</span>
                    <span className="footer-item">{code.split('\n').length} lines</span>
                </div>
            </div>
        </div>
    );
}
