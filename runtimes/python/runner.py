#!/usr/bin/env python3
"""
SCP Python Runtime Runner
Executes user functions in a sandboxed environment
"""
import json
import os
import sys
import time
import traceback
import urllib.request
import zipfile
import tempfile
import importlib.util
from io import BytesIO

def download_code(code_url: str, dest_dir: str) -> str:
    """Download and extract function code from MinIO."""
    print(f"[SCP] Downloading code from: {code_url}")
    
    try:
        with urllib.request.urlopen(code_url, timeout=30) as response:
            code_zip = response.read()
        
        with zipfile.ZipFile(BytesIO(code_zip)) as zf:
            zf.extractall(dest_dir)
        
        print(f"[SCP] Code extracted to: {dest_dir}")
        return dest_dir
    except Exception as e:
        print(f"[SCP] Failed to download code: {e}")
        raise

def load_handler(code_dir: str, handler_path: str):
    """Load the handler function from user code."""
    # handler_path format: "module.function" or "module:function"
    parts = handler_path.replace(":", ".").rsplit(".", 1)
    if len(parts) == 1:
        module_name = "handler"
        func_name = parts[0]
    else:
        module_name = parts[0]
        func_name = parts[1]
    
    # Add code directory to path
    sys.path.insert(0, code_dir)
    
    # Try to find the module
    module_file = os.path.join(code_dir, f"{module_name.replace('.', '/')}.py")
    if not os.path.exists(module_file):
        # Try without subdirectory
        module_file = os.path.join(code_dir, f"{module_name}.py")
    
    if not os.path.exists(module_file):
        raise FileNotFoundError(f"Module file not found: {module_name}.py")
    
    # Load the module
    spec = importlib.util.spec_from_file_location(module_name, module_file)
    module = importlib.util.module_from_spec(spec)
    sys.modules[module_name] = module
    spec.loader.exec_module(module)
    
    # Get the handler function
    if not hasattr(module, func_name):
        raise AttributeError(f"Handler function '{func_name}' not found in module '{module_name}'")
    
    return getattr(module, func_name)

def execute_function(handler, event: dict, context: dict) -> dict:
    """Execute the handler function with the given event."""
    try:
        result = handler(event, context)
        return {
            "statusCode": 200,
            "body": result if isinstance(result, str) else json.dumps(result)
        }
    except Exception as e:
        return {
            "statusCode": 500,
            "body": json.dumps({
                "error": str(e),
                "traceback": traceback.format_exc()
            })
        }

def main():
    """Main entry point for the runtime."""
    start_time = time.time()
    
    # Get environment variables
    function_id = os.environ.get("SCP_FUNCTION_ID", "unknown")
    code_path = os.environ.get("SCP_CODE_PATH", "")
    handler_path = os.environ.get("SCP_HANDLER", "handler.handler")
    input_payload = os.environ.get("SCP_INPUT_PAYLOAD", "{}")
    minio_endpoint = os.environ.get("MINIO_ENDPOINT", "minio.scp-system.svc.cluster.local:9000")
    
    print(f"[SCP] Starting Python runtime for function: {function_id}")
    print(f"[SCP] Handler: {handler_path}")
    
    # Parse input
    try:
        event = json.loads(input_payload) if input_payload else {}
    except json.JSONDecodeError:
        event = {"raw": input_payload}
    
    # Create context
    context = {
        "function_id": function_id,
        "function_name": os.environ.get("SCP_FUNCTION_NAME", ""),
        "memory_limit_mb": int(os.environ.get("SCP_MEMORY_MB", "128")),
        "timeout_seconds": int(os.environ.get("SCP_TIMEOUT", "30")),
        "invocation_id": os.environ.get("SCP_INVOCATION_ID", ""),
    }
    
    result = {"statusCode": 500, "body": "Unknown error"}
    
    try:
        with tempfile.TemporaryDirectory() as tmpdir:
            # Download code
            code_url = f"http://{minio_endpoint}/functions/{code_path}"
            code_dir = download_code(code_url, tmpdir)
            
            # Load handler
            handler = load_handler(code_dir, handler_path)
            print(f"[SCP] Handler loaded successfully")
            
            # Execute function
            result = execute_function(handler, event, context)
            
    except FileNotFoundError as e:
        result = {"statusCode": 404, "body": json.dumps({"error": str(e)})}
    except Exception as e:
        result = {
            "statusCode": 500,
            "body": json.dumps({
                "error": str(e),
                "type": type(e).__name__,
                "traceback": traceback.format_exc()
            })
        }
    
    # Calculate duration
    duration_ms = int((time.time() - start_time) * 1000)
    
    # Output result
    output = {
        "result": result,
        "duration_ms": duration_ms,
        "function_id": function_id
    }
    
    print(f"[SCP] Execution completed in {duration_ms}ms")
    print(f"[SCP_OUTPUT]{json.dumps(output)}[/SCP_OUTPUT]")
    
    sys.exit(0 if result["statusCode"] == 200 else 1)

if __name__ == "__main__":
    main()
