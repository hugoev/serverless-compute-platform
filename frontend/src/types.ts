// Shared types for SCP Frontend

export interface FunctionData {
    id: string;
    name: string;
    runtime: string;
    status: 'ready' | 'deploying' | 'error';
    lastDeployed?: string;
    version: number;
}

export interface LogEntry {
    timestamp: Date;
    level: 'info' | 'warn' | 'error' | 'debug';
    message: string;
}
