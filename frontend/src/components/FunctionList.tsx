import { Activity, Clock, Zap } from 'lucide-react';
import type { FunctionData } from '../types';
import './FunctionList.css';

interface FunctionListProps {
    functions: FunctionData[];
    selectedFunction: FunctionData | null;
    onSelect: (fn: FunctionData) => void;
}

export function FunctionList({ functions, selectedFunction, onSelect }: FunctionListProps) {
    return (
        <div className="function-list-container glass-card">
            <div className="function-list-header">
                <div className="function-list-title">
                    <Activity size={14} />
                    <span>Function Overview</span>
                </div>
            </div>

            <div className="function-table-wrapper">
                <table className="function-table">
                    <thead>
                        <tr>
                            <th>Name</th>
                            <th>Runtime</th>
                            <th>Status</th>
                            <th>Version</th>
                            <th>Last Deploy</th>
                        </tr>
                    </thead>
                    <tbody>
                        {functions.map(fn => (
                            <tr
                                key={fn.id}
                                className={selectedFunction?.id === fn.id ? 'active' : ''}
                                onClick={() => onSelect(fn)}
                            >
                                <td>
                                    <div className="fn-name">
                                        <Zap size={14} className="fn-icon" />
                                        {fn.name}
                                    </div>
                                </td>
                                <td>
                                    <span className="badge badge-primary">{fn.runtime}</span>
                                </td>
                                <td>
                                    <span className={`badge badge-${fn.status === 'ready' ? 'success' : fn.status === 'deploying' ? 'warning' : 'error'}`}>
                                        {fn.status}
                                    </span>
                                </td>
                                <td>
                                    <span className="version">v{fn.version}</span>
                                </td>
                                <td>
                                    <span className="last-deploy">
                                        <Clock size={12} />
                                        {fn.lastDeployed || 'Never'}
                                    </span>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
