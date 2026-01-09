import { Terminal as TerminalIcon, Trash2 } from 'lucide-react';
import { useEffect, useRef } from 'react';
import './Terminal.css';

interface TerminalProps {
    logs: string[];
    onClear: () => void;
}

export function Terminal({ logs, onClear }: TerminalProps) {
    const logsEndRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        logsEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [logs]);

    const getLogClass = (log: string) => {
        if (log.includes('Error') || log.includes('error') || log.includes('Failed')) return 'log-error';
        if (log.includes('✓') || log.includes('successfully')) return 'log-success';
        if (log.includes('Warning') || log.includes('warning')) return 'log-warning';
        return '';
    };

    return (
        <div className="terminal-container glass-card">
            <div className="terminal-header">
                <div className="terminal-title">
                    <TerminalIcon size={14} />
                    <span>Output</span>
                </div>
                <button className="btn btn-secondary btn-icon btn-xs" onClick={onClear} title="Clear">
                    <Trash2 size={12} />
                </button>
            </div>

            <div className="terminal-content">
                {logs.length === 0 ? (
                    <div className="terminal-empty">
                        No logs yet. Deploy or test a function to see output.
                    </div>
                ) : (
                    logs.map((log, i) => (
                        <div key={i} className={`log-line ${getLogClass(log)}`}>
                            <span className="log-timestamp">{new Date().toLocaleTimeString()}</span>
                            <span className="log-message">{log}</span>
                        </div>
                    ))
                )}
                <div ref={logsEndRef} />
            </div>
        </div>
    );
}
