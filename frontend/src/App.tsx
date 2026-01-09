import { useState } from 'react';
import './App.css';
import { Editor } from './components/Editor';
import { FunctionList } from './components/FunctionList';
import { Header } from './components/Header';
import { Sidebar } from './components/Sidebar';
import { Terminal } from './components/Terminal';
import type { FunctionData } from './types';

const SAMPLE_FUNCTIONS: FunctionData[] = [
  { id: '1', name: 'hello-world', runtime: 'python3.11', status: 'ready', lastDeployed: '2 min ago', version: 3 },
  { id: '2', name: 'process-data', runtime: 'node20', status: 'ready', lastDeployed: '1 hour ago', version: 7 },
  { id: '3', name: 'send-email', runtime: 'python3.11', status: 'deploying', version: 1 },
];

const SAMPLE_CODE = `def handler(event, context):
    """
    SCP Function Handler
    
    Args:
        event: Input data (dict)
        context: Runtime context
    
    Returns:
        Response data
    """
    name = event.get('name', 'World')
    
    return {
        'statusCode': 200,
        'body': f'Hello, {name}! Welcome to SCP.',
        'headers': {
            'Content-Type': 'application/json'
        }
    }
`;

function App() {
  const [functions, setFunctions] = useState<FunctionData[]>(SAMPLE_FUNCTIONS);
  const [selectedFunction, setSelectedFunction] = useState<FunctionData | null>(SAMPLE_FUNCTIONS[0]);
  const [code, setCode] = useState(SAMPLE_CODE);
  const [logs, setLogs] = useState<string[]>([
    '[SCP] Runtime initialized',
    '[SCP] Waiting for function invocation...',
  ]);
  const [isDeploying, setIsDeploying] = useState(false);

  const handleDeploy = async () => {
    if (!selectedFunction) return;

    setIsDeploying(true);
    setLogs(prev => [...prev, `[SCP] Deploying ${selectedFunction.name}...`]);

    // Simulate deployment
    await new Promise(resolve => setTimeout(resolve, 2000));

    setLogs(prev => [...prev,
      `[SCP] Code uploaded to MinIO`,
    `[SCP] Version ${selectedFunction.version + 1} deployed successfully!`,
    `[SCP] Function ready at: /invoke/${selectedFunction.id}`
    ]);

    setFunctions(prev => prev.map(f =>
      f.id === selectedFunction.id
        ? { ...f, version: f.version + 1, lastDeployed: 'Just now', status: 'ready' as const }
        : f
    ));

    setIsDeploying(false);
  };

  const handleTest = async () => {
    if (!selectedFunction) return;

    setLogs(prev => [...prev,
    `[SCP] Invoking ${selectedFunction.name}...`,
    `[SCP] POST /invoke/${selectedFunction.id}`,
      `[SCP] Input: {"name": "Developer"}`
    ]);

    await new Promise(resolve => setTimeout(resolve, 500));

    setLogs(prev => [...prev,
      `[SCP] ✓ Response (200) - 45ms`,
      `[SCP] Output: {"statusCode": 200, "body": "Hello, Developer! Welcome to SCP."}`,
    ]);
  };

  const handleCreateFunction = (name: string, runtime: string) => {
    const newFn: FunctionData = {
      id: String(Date.now()),
      name,
      runtime,
      status: 'ready',
      version: 1,
    };
    setFunctions(prev => [...prev, newFn]);
    setSelectedFunction(newFn);
    setCode(runtime.includes('python') ? SAMPLE_CODE : `exports.handler = async (event, context) => {
  return {
    statusCode: 200,
    body: JSON.stringify({ message: 'Hello from ${name}!' })
  };
};`);
  };

  return (
    <div className="app">
      <Header />
      <div className="app-content">
        <Sidebar
          functions={functions}
          selectedFunction={selectedFunction}
          onSelectFunction={setSelectedFunction}
          onCreateFunction={handleCreateFunction}
        />
        <main className="main-content">
          <div className="editor-panel">
            <Editor
              code={code}
              onChange={setCode}
              language={selectedFunction?.runtime.includes('python') ? 'python' : 'javascript'}
              functionName={selectedFunction?.name}
              onDeploy={handleDeploy}
              onTest={handleTest}
              isDeploying={isDeploying}
            />
          </div>
          <div className="bottom-panel">
            <Terminal logs={logs} onClear={() => setLogs([])} />
            <FunctionList
              functions={functions}
              selectedFunction={selectedFunction}
              onSelect={setSelectedFunction}
            />
          </div>
        </main>
      </div>
    </div>
  );
}

export default App;
