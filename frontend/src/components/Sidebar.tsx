import { ChevronRight, Code2, Layers, Plus, Search } from 'lucide-react';
import { useState } from 'react';
import type { FunctionData } from '../types';
import './Sidebar.css';

interface SidebarProps {
    functions: FunctionData[];
    selectedFunction: FunctionData | null;
    onSelectFunction: (fn: FunctionData) => void;
    onCreateFunction: (name: string, runtime: string) => void;
}

export function Sidebar({ functions, selectedFunction, onSelectFunction, onCreateFunction }: SidebarProps) {
    const [searchQuery, setSearchQuery] = useState('');
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [newFnName, setNewFnName] = useState('');
    const [newFnRuntime, setNewFnRuntime] = useState('python3.11');

    const filteredFunctions = functions.filter(fn =>
        fn.name.toLowerCase().includes(searchQuery.toLowerCase())
    );

    const handleCreate = () => {
        if (newFnName.trim()) {
            onCreateFunction(newFnName.trim(), newFnRuntime);
            setNewFnName('');
            setShowCreateModal(false);
        }
    };

    const getRuntimeIcon = (runtime: string) => {
        if (runtime.includes('python')) return '🐍';
        if (runtime.includes('node')) return '📦';
        if (runtime.includes('go')) return '🔵';
        return '⚡';
    };

    return (
        <aside className="sidebar">
            <div className="sidebar-header">
                <h2 className="sidebar-title">
                    <Layers size={18} />
                    Functions
                </h2>
                <button className="btn btn-primary btn-sm" onClick={() => setShowCreateModal(true)}>
                    <Plus size={16} />
                    New
                </button>
            </div>

            <div className="sidebar-search">
                <Search size={16} className="search-icon" />
                <input
                    type="text"
                    className="input search-input"
                    placeholder="Search functions..."
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                />
            </div>

            <div className="function-list">
                {filteredFunctions.map(fn => (
                    <button
                        key={fn.id}
                        className={`function-item ${selectedFunction?.id === fn.id ? 'active' : ''}`}
                        onClick={() => onSelectFunction(fn)}
                    >
                        <span className="function-icon">{getRuntimeIcon(fn.runtime)}</span>
                        <div className="function-info">
                            <span className="function-name">{fn.name}</span>
                            <span className="function-meta">
                                {fn.runtime} • v{fn.version}
                            </span>
                        </div>
                        <div className="function-status">
                            <span className={`status-dot status-${fn.status}`} />
                            <ChevronRight size={16} className="chevron" />
                        </div>
                    </button>
                ))}
            </div>

            <div className="sidebar-footer">
                <div className="stats">
                    <div className="stat">
                        <span className="stat-value">{functions.length}</span>
                        <span className="stat-label">Functions</span>
                    </div>
                    <div className="stat">
                        <span className="stat-value">{functions.filter(f => f.status === 'ready').length}</span>
                        <span className="stat-label">Ready</span>
                    </div>
                </div>
            </div>

            {showCreateModal && (
                <div className="modal-overlay" onClick={() => setShowCreateModal(false)}>
                    <div className="modal" onClick={e => e.stopPropagation()}>
                        <h3 className="modal-title">
                            <Code2 size={20} />
                            Create Function
                        </h3>
                        <div className="modal-body">
                            <label className="form-label">Function Name</label>
                            <input
                                type="text"
                                className="input"
                                placeholder="my-function"
                                value={newFnName}
                                onChange={(e) => setNewFnName(e.target.value)}
                                autoFocus
                            />
                            <label className="form-label">Runtime</label>
                            <select
                                className="input select"
                                value={newFnRuntime}
                                onChange={(e) => setNewFnRuntime(e.target.value)}
                            >
                                <option value="python3.11">Python 3.11</option>
                                <option value="python3.10">Python 3.10</option>
                                <option value="node20">Node.js 20</option>
                                <option value="node18">Node.js 18</option>
                            </select>
                        </div>
                        <div className="modal-actions">
                            <button className="btn btn-secondary" onClick={() => setShowCreateModal(false)}>
                                Cancel
                            </button>
                            <button className="btn btn-primary" onClick={handleCreate}>
                                Create Function
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </aside>
    );
}
