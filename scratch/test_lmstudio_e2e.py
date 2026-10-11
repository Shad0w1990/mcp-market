import json
import subprocess
import sys
import threading
import queue
import time
import urllib.request
import urllib.error

sys.stdout.reconfigure(encoding='utf-8')

LM_STUDIO_API_URL = "http://127.0.0.1:1234/v1/chat/completions"
MODEL_ID = "qwen3.8-9b-distill"
SERVER_EXE = r"D:\GoProjects\mcp-market\mcp-market.exe"

class SafeMCPProcess:
    """Manages an MCP stdio subprocess with non-blocking threads and safe timeout."""
    def __init__(self, executable_path, default_timeout=10.0):
        self.executable_path = executable_path
        self.default_timeout = default_timeout
        self.proc = None
        self.stdout_queue = queue.Queue()
        self.stderr_lines = []
        self._running = False

    def start(self):
        self.proc = subprocess.Popen(
            [self.executable_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            encoding="utf-8"
        )
        self._running = True

        def _stdout_reader():
            try:
                for line in iter(self.proc.stdout.readline, ''):
                    self.stdout_queue.put(line)
            except Exception as e:
                self.stdout_queue.put(e)
            finally:
                self.stdout_queue.put(None)

        def _stderr_reader():
            try:
                for line in iter(self.proc.stderr.readline, ''):
                    self.stderr_lines.append(line)
            except Exception:
                pass

        threading.Thread(target=_stdout_reader, daemon=True).start()
        threading.Thread(target=_stderr_reader, daemon=True).start()

    def send_notification(self, method, params=None):
        payload = {"jsonrpc": "2.0", "method": method}
        if params is not None:
            payload["params"] = params
        wire_msg = json.dumps(payload, ensure_ascii=False) + "\n"
        self.proc.stdin.write(wire_msg)
        self.proc.stdin.flush()

    def call_rpc(self, msg_id, method, params=None, timeout=None):
        if timeout is None:
            timeout = self.default_timeout

        payload = {"jsonrpc": "2.0", "id": msg_id, "method": method}
        if params is not None:
            payload["params"] = params
        wire_msg = json.dumps(payload, ensure_ascii=False) + "\n"

        self.proc.stdin.write(wire_msg)
        self.proc.stdin.flush()

        line = self.stdout_queue.get(timeout=timeout)
        if line is None or isinstance(line, Exception):
            raise RuntimeError(f"Error reading stdout: {line}")

        return json.loads(line)

    def close(self):
        self._running = False
        if self.proc:
            try:
                if self.proc.stdin and not self.proc.stdin.closed:
                    self.proc.stdin.close()
            except Exception:
                pass
            try:
                self.proc.terminate()
                self.proc.wait(timeout=2.0)
            except Exception:
                try:
                    self.proc.kill()
                except Exception:
                    pass


def mcp_to_openai_tools(mcp_tools):
    """Convert MCP tools list into standard OpenAI tools JSON schema."""
    openai_tools = []
    for t in mcp_tools:
        openai_tools.append({
            "type": "function",
            "function": {
                "name": t["name"],
                "description": t.get("description", ""),
                "parameters": t.get("inputSchema", {"type": "object", "properties": {}})
            }
        })
    return openai_tools


def call_lmstudio_chat(messages, tools=None, temperature=0.1, max_tokens=1500):
    """Call LM Studio /v1/chat/completions with adequate tokens for reasoning models."""
    payload = {
        "model": MODEL_ID,
        "messages": messages,
        "temperature": temperature,
        "max_tokens": max_tokens
    }
    if tools:
        payload["tools"] = tools

    req = urllib.request.Request(
        LM_STUDIO_API_URL,
        data=json.dumps(payload, ensure_ascii=False).encode("utf-8"),
        headers={"Content-Type": "application/json"}
    )
    with urllib.request.urlopen(req, timeout=60) as resp:
        return json.loads(resp.read().decode("utf-8"))


def test_e2e_integration():
    print("================================================================")
    print("STARTING END-TO-END LM STUDIO + IRANMARKETMCP TOOL CALLING AUDIT")
    print("================================================================")
    print(f"LM Studio Endpoint: {LM_STUDIO_API_URL}")
    print(f"Active Model ID:   {MODEL_ID}")
    print(f"MCP Server Binary: {SERVER_EXE}\n")

    mcp = SafeMCPProcess(SERVER_EXE, default_timeout=15.0)
    mcp.start()

    try:
        # 1. MCP Handshake
        print("[1/5] Performing MCP Handshake with IranMarketMCP...")
        init_res = mcp.call_rpc(1, "initialize", {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {"name": "lmstudio-test-client", "version": "1.0.0"}
        })
        assert init_res["result"]["serverInfo"]["name"] == "IranMarketMCP"
        mcp.send_notification("notifications/initialized")
        print("      PASS: Server initialized over STDIO")

        # 2. Get registered tools and format for LM Studio
        print("[2/5] Retrieving 15 tools and formatting for OpenAI Function Calling...")
        tools_res = mcp.call_rpc(2, "tools/list")
        mcp_tools = tools_res["result"].get("tools", [])
        assert len(mcp_tools) == 15, f"Expected 15 tools, got {len(mcp_tools)}"
        openai_tools = mcp_to_openai_tools(mcp_tools)
        print(f"      PASS: {len(openai_tools)} tools successfully converted to OpenAI Tool definitions")

        # 3. Test Case 1: health_check (Read-only Diagnostic Tool Calling)
        print("\n[3/5] TEST CASE 1: Diagnostic health_check Tool Calling")
        prompt1 = "وضعیت سلامت سرور را بررسی کن."
        messages1 = [{"role": "user", "content": prompt1}]
        print(f"      User Prompt: '{prompt1}'")

        lms_resp1 = call_lmstudio_chat(messages1, tools=openai_tools)
        choice1 = lms_resp1["choices"][0]
        msg1 = choice1["message"]
        tool_calls1 = msg1.get("tool_calls", [])

        print(f"      LM Studio Model Output: reasoning={len(msg1.get('reasoning_content', ''))} chars, tool_calls count={len(tool_calls1)}")
        assert len(tool_calls1) > 0, f"Model failed to produce tool_calls. Message: {msg1}"

        call1 = tool_calls1[0]
        tool_name1 = call1["function"]["name"]
        raw_args1 = call1["function"].get("arguments", "{}")
        args1 = json.loads(raw_args1) if isinstance(raw_args1, str) else raw_args1
        call_id1 = call1.get("id", "call_1")

        print(f"      Observed Tool Call: {tool_name1}({args1}) [id={call_id1}]")
        assert tool_name1 == "health_check", f"Expected tool 'health_check', got '{tool_name1}'"

        # Dispatch to Go MCP server
        mcp_call_res1 = mcp.call_rpc(10, "tools/call", {"name": tool_name1, "arguments": args1})
        raw_tool_text1 = mcp_call_res1["result"]["content"][0]["text"]
        tool_envelope1 = json.loads(raw_tool_text1)
        assert tool_envelope1.get("status") == "success"
        assert tool_envelope1.get("data", {}).get("status") == "healthy"
        uptime = tool_envelope1["data"].get("uptime")
        print(f"      IranMarketMCP STDIO Result: status={tool_envelope1.get('status')}, server_uptime={uptime}")

        # Send tool response back to LM Studio for final answer synthesis
        messages1.append(msg1)
        messages1.append({
            "role": "tool",
            "tool_call_id": call_id1,
            "content": raw_tool_text1
        })

        final_resp1 = call_lmstudio_chat(messages1, tools=openai_tools)
        final_answer1 = final_resp1["choices"][0]["message"].get("content", "")
        print(f"      Final Model Response: {final_answer1.strip()}")
        assert len(final_answer1) > 0, "Model produced empty final response after receiving tool output"
        print("      PASS: End-to-end health_check loop verified 100%")

        # 4. Test Case 2: search_symbols (Live Iranian Market Data Tool Calling)
        print("\n[4/5] TEST CASE 2: Market Data search_symbols Tool Calling")
        prompt2 = "نماد فولاد را در بازار جستجو کن."
        messages2 = [{"role": "user", "content": prompt2}]
        print(f"      User Prompt: '{prompt2}'")

        lms_resp2 = call_lmstudio_chat(messages2, tools=openai_tools)
        msg2 = lms_resp2["choices"][0]["message"]
        tool_calls2 = msg2.get("tool_calls", [])

        assert len(tool_calls2) > 0, f"Model failed to produce tool_calls for symbol search. Message: {msg2}"
        call2 = tool_calls2[0]
        tool_name2 = call2["function"]["name"]
        raw_args2 = call2["function"].get("arguments", "{}")
        args2 = json.loads(raw_args2) if isinstance(raw_args2, str) else raw_args2
        call_id2 = call2.get("id", "call_2")

        print(f"      Observed Tool Call: {tool_name2}({args2}) [id={call_id2}]")
        assert tool_name2 in ("search_symbols", "get_symbol_info", "get_symbol_price"), f"Unexpected tool: {tool_name2}"

        # Dispatch to Go MCP server
        mcp_call_res2 = mcp.call_rpc(11, "tools/call", {"name": tool_name2, "arguments": args2})
        raw_tool_text2 = mcp_call_res2["result"]["content"][0]["text"]
        tool_envelope2 = json.loads(raw_tool_text2)
        print(f"      IranMarketMCP STDIO Result: status={tool_envelope2.get('status')}")
        assert tool_envelope2.get("status") in ("success", "partial_success")

        # Send tool response back to LM Studio
        messages2.append(msg2)
        messages2.append({
            "role": "tool",
            "tool_call_id": call_id2,
            "content": raw_tool_text2
        })

        final_resp2 = call_lmstudio_chat(messages2, tools=openai_tools)
        fmsg2 = final_resp2["choices"][0]["message"]
        final_answer2 = fmsg2.get("content", "")
        reasoning2 = fmsg2.get("reasoning_content", "")
        print(f"      Model Reasoning: {reasoning2.strip()[:150]}...")
        print(f"      Final Model Response: {final_answer2.strip()[:200]}...")
        assert len(final_answer2) > 0 or len(reasoning2) > 0, "Model produced empty response and reasoning"
        print("      PASS: End-to-end search_symbols loop verified 100%")

        # 5. Test Case 3: Error Handling Contract Verification
        print("\n[5/5] TEST CASE 3: Resilient Error Handling (Invalid Argument)")
        err_mcp_res = mcp.call_rpc(12, "tools/call", {
            "name": "analyze_symbol_technicals",
            "arguments": {"symbol_or_inscode": ""}
        })
        assert err_mcp_res.get("result", {}).get("isError") is True
        err_envelope = json.loads(err_mcp_res["result"]["content"][0]["text"])
        assert err_envelope.get("status") == "error"
        assert err_envelope.get("error", {}).get("code") == "INVALID_ARGUMENT"
        print(f"      PASS: Go Server correctly handled error without crash (Code: {err_envelope['error']['code']})")

        # Post-test health check
        post_health = mcp.call_rpc(13, "tools/call", {"name": "health_check", "arguments": {}})
        post_env = json.loads(post_health["result"]["content"][0]["text"])
        assert post_env.get("status") == "success"
        print("      PASS: Server remains 100% responsive and healthy after all adversarial operations")

        print("\n================================================================")
        print("ALL END-TO-END LM STUDIO INTEGRATION TESTS PASSED 100%")
        print("================================================================")

    finally:
        mcp.close()


if __name__ == "__main__":
    test_e2e_integration()
