/**
 * SCP Node.js Runtime Runner
 * Executes user functions in a sandboxed environment
 */
const fs = require('fs');
const path = require('path');
const os = require('os');
const https = require('https');
const http = require('http');
const unzipper = require('unzipper');

async function downloadCode(codeUrl, destDir) {
  console.log(`[SCP] Downloading code from: ${codeUrl}`);
  
  return new Promise((resolve, reject) => {
    const protocol = codeUrl.startsWith('https') ? https : http;
    
    protocol.get(codeUrl, (response) => {
      if (response.statusCode !== 200) {
        reject(new Error(`Failed to download: ${response.statusCode}`));
        return;
      }
      
      response
        .pipe(unzipper.Extract({ path: destDir }))
        .on('close', () => {
          console.log(`[SCP] Code extracted to: ${destDir}`);
          resolve(destDir);
        })
        .on('error', reject);
    }).on('error', reject);
  });
}

function loadHandler(codeDir, handlerPath) {
  // handlerPath format: "module.function" or "index.handler"
  const parts = handlerPath.split('.');
  const funcName = parts.pop();
  const moduleName = parts.join('.') || 'index';
  
  const modulePath = path.join(codeDir, `${moduleName}.js`);
  
  if (!fs.existsSync(modulePath)) {
    throw new Error(`Module file not found: ${moduleName}.js`);
  }
  
  const module = require(modulePath);
  
  if (typeof module[funcName] !== 'function') {
    throw new Error(`Handler function '${funcName}' not found in module '${moduleName}'`);
  }
  
  return module[funcName];
}

async function executeFunction(handler, event, context) {
  try {
    const result = await Promise.resolve(handler(event, context));
    return {
      statusCode: 200,
      body: typeof result === 'string' ? result : JSON.stringify(result)
    };
  } catch (error) {
    return {
      statusCode: 500,
      body: JSON.stringify({
        error: error.message,
        stack: error.stack
      })
    };
  }
}

async function main() {
  const startTime = Date.now();
  
  const functionId = process.env.SCP_FUNCTION_ID || 'unknown';
  const codePath = process.env.SCP_CODE_PATH || '';
  const handlerPath = process.env.SCP_HANDLER || 'index.handler';
  const inputPayload = process.env.SCP_INPUT_PAYLOAD || '{}';
  const minioEndpoint = process.env.MINIO_ENDPOINT || 'minio.scp-system.svc.cluster.local:9000';
  
  console.log(`[SCP] Starting Node.js runtime for function: ${functionId}`);
  console.log(`[SCP] Handler: ${handlerPath}`);
  
  let event;
  try {
    event = JSON.parse(inputPayload);
  } catch {
    event = { raw: inputPayload };
  }
  
  const context = {
    functionId,
    functionName: process.env.SCP_FUNCTION_NAME || '',
    memoryLimitMb: parseInt(process.env.SCP_MEMORY_MB || '128'),
    timeoutSeconds: parseInt(process.env.SCP_TIMEOUT || '30'),
    invocationId: process.env.SCP_INVOCATION_ID || '',
  };
  
  let result = { statusCode: 500, body: 'Unknown error' };
  
  try {
    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'scp-'));
    
    try {
      const codeUrl = `http://${minioEndpoint}/functions/${codePath}`;
      await downloadCode(codeUrl, tmpDir);
      
      const handler = loadHandler(tmpDir, handlerPath);
      console.log('[SCP] Handler loaded successfully');
      
      result = await executeFunction(handler, event, context);
    } finally {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    }
  } catch (error) {
    result = {
      statusCode: 500,
      body: JSON.stringify({
        error: error.message,
        type: error.constructor.name,
        stack: error.stack
      })
    };
  }
  
  const durationMs = Date.now() - startTime;
  
  const output = {
    result,
    duration_ms: durationMs,
    function_id: functionId
  };
  
  console.log(`[SCP] Execution completed in ${durationMs}ms`);
  console.log(`[SCP_OUTPUT]${JSON.stringify(output)}[/SCP_OUTPUT]`);
  
  process.exit(result.statusCode === 200 ? 0 : 1);
}

main().catch(console.error);
