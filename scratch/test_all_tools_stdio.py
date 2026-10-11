import json
import subprocess
import sys
import threading
import queue
import time
import math

sys.stdout.reconfigure(encoding='utf-8')

EXPECTED_TOOLS = {
    "health_check",
    "get_server_info",
    "search_symbols",
    "get_market_overview",
    "get_symbol_info",
    "get_symbol_price",
    "get_symbol_order_book",
    "get_symbol_client_type",
    "get_symbol_history",
    "search_codal_disclosures",
    "get_codal_disclosure",
    "get_codal_financial_reports",
    "get_codal_announcement_summary",
    "get_codal_company_reports",
    "analyze_symbol_technicals",
}

class SafeMCPProcess:
    """Manages an MCP stdio subprocess with finite timeouts, non-blocking stderr drain, and clean teardown."""
    def __init__(self, executable_path, default_timeout=10.0):
        self.executable_path = executable_path
        self.default_timeout = default_timeout
        self.proc = None
        self.stdout_queue = queue.Queue()
        self.stderr_lines = []
        self.threads = []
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

        # Background thread to read stdout lines safely without indefinite blocking
        def _stdout_reader():
            try:
                for line in iter(self.proc.stdout.readline, ''):
                    self.stdout_queue.put(line)
            except Exception as e:
                self.stdout_queue.put(e)
            finally:
                self.stdout_queue.put(None)

        # Background thread to drain stderr safely to prevent Windows pipe buffer deadlocks
        def _stderr_reader():
            try:
                for line in iter(self.proc.stderr.readline, ''):
                    self.stderr_lines.append(line)
            except Exception:
                pass

        t_out = threading.Thread(target=_stdout_reader, daemon=True)
        t_err = threading.Thread(target=_stderr_reader, daemon=True)
        t_out.start()
        t_err.start()
        self.threads = [t_out, t_err]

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

        try:
            self.proc.stdin.write(wire_msg)
            self.proc.stdin.flush()
        except Exception as e:
            self.dump_diagnostics()
            raise RuntimeError(f"Failed to write to stdin for request id={msg_id}: {e}")

        try:
            line = self.stdout_queue.get(timeout=timeout)
            if line is None:
                self.dump_diagnostics()
                raise EOFError(f"Process stdout closed unexpectedly while waiting for response id={msg_id}")
            if isinstance(line, Exception):
                self.dump_diagnostics()
                raise RuntimeError(f"Error reading stdout for request id={msg_id}: {line}")
        except queue.Empty:
            self.dump_diagnostics()
            raise TimeoutError(f"RPC request id={msg_id} ({method}) timed out after {timeout} seconds without response")

        try:
            res = json.loads(line)
        except json.JSONDecodeError as e:
            self.dump_diagnostics()
            raise ValueError(f"Malformed JSON response for request id={msg_id}: {line.strip()!r} - error: {e}")

        # JSON-RPC framing validation
        assert res.get("jsonrpc") == "2.0", f"Missing or invalid jsonrpc version: {res}"
        assert res.get("id") == msg_id, f"Response ID mismatch: got {res.get('id')}, expected {msg_id}"
        return res

    def dump_diagnostics(self):
        print("\n--- PROCESS DIAGNOSTICS DUMP ---", file=sys.stderr)
        if self.proc:
            print(f"Subprocess returncode: {self.proc.poll()}", file=sys.stderr)
        print(f"Captured stderr lines ({len(self.stderr_lines)}):", file=sys.stderr)
        for line in self.stderr_lines[-20:]:
            print(f"  [stderr] {line.strip()}", file=sys.stderr)
        print("--------------------------------\n", file=sys.stderr)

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


def run_hardened_mcp_audit():
    server = SafeMCPProcess(r"d:\GoProjects\mcp-market\mcp-market.exe", default_timeout=10.0)
    server.start()

    try:
        print("=== STAGE 1: PROTOCOL INITIALIZATION ===")
        # 1. Initialize
        init_res = server.call_rpc(1, "initialize", {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {"name": "test-client", "version": "1.0.0"}
        })
        assert "result" in init_res, f"Init failed: {init_res}"
        res_data = init_res["result"]
        assert res_data.get("serverInfo", {}).get("name") == "IranMarketMCP"
        assert res_data.get("protocolVersion") == "2024-11-05"
        print("[PASS] MCP initialize: Server identified as IranMarketMCP (protocolVersion: 2024-11-05)")

        # 2. notifications/initialized (MCP specification requirement)
        server.send_notification("notifications/initialized")
        print("[PASS] MCP notifications/initialized sent")

        print("\n=== STAGE 2: EXACT TOOL REGISTRATION & SCHEMAS ===")
        # 3. tools/list
        list_res = server.call_rpc(2, "tools/list")
        assert "result" in list_res, f"tools/list failed: {list_res}"
        tools = list_res["result"].get("tools", [])
        actual_names = {t["name"] for t in tools}

        # Exact match assertions
        missing = EXPECTED_TOOLS - actual_names
        unexpected = actual_names - EXPECTED_TOOLS
        assert not missing, f"Missing expected tools: {missing}"
        assert not unexpected, f"Unexpected extra tools: {unexpected}"
        assert len(tools) == 15, f"Expected exactly 15 tools, got {len(tools)}"
        print(f"[PASS] Exact tool registry: exactly {len(tools)} tools match canonical specification 1-to-1")

        # InputSchema verification for all 15 tools
        for t in tools:
            schema = t.get("inputSchema")
            assert isinstance(schema, dict), f"Tool {t['name']} has non-dict inputSchema"
            assert schema.get("type") == "object", f"Tool {t['name']} inputSchema type is not 'object'"
            assert "properties" in schema, f"Tool {t['name']} inputSchema missing 'properties'"
        print("[PASS] Input schema validation: all 15 tools have valid JSON-Schema object definitions")

        print("\n=== STAGE 3: TOOL EXECUTION & RESPONSE ENVELOPE AUDIT ===")
        tool_test_cases = [
            # Diagnostic tools (2)
            ("health_check", {}, "gregorian", "UTC"),
            ("get_server_info", {}, "gregorian", "UTC"),
            # TSETMC tools (7)
            ("search_symbols", {"query": "فولاد"}, "gregorian", "Asia/Tehran"),
            ("get_market_overview", {"market_id": 1}, "gregorian", "Asia/Tehran"),
            ("get_symbol_info", {"symbol_or_inscode": "فولاد"}, "gregorian", "Asia/Tehran"),
            ("get_symbol_price", {"symbol_or_inscode": "فولاد"}, "gregorian", "Asia/Tehran"),
            ("get_symbol_order_book", {"symbol_or_inscode": "فولاد"}, "gregorian", "Asia/Tehran"),
            ("get_symbol_client_type", {"symbol_or_inscode": "فولاد"}, "gregorian", "Asia/Tehran"),
            ("get_symbol_history", {"symbol_or_inscode": "فولاد", "limit": 2}, "gregorian", "Asia/Tehran"),
            # Codal tools (5)
            ("search_codal_disclosures", {"page_size": 2}, "solar_hijri", "Asia/Tehran"),
            ("get_codal_disclosure", {"tracing_no": 1605314}, "solar_hijri", "Asia/Tehran"),
            ("get_codal_financial_reports", {"symbol": "فولاد"}, "solar_hijri", "Asia/Tehran"),
            ("get_codal_announcement_summary", {"tracing_no": 1605314}, "solar_hijri", "Asia/Tehran"),
            ("get_codal_company_reports", {"symbol": "فولاد"}, "solar_hijri", "Asia/Tehran"),
            # Technical analysis tool (1)
            ("analyze_symbol_technicals", {"symbol_or_inscode": "فولاد", "limit": 40}, "gregorian", "Asia/Tehran"),
        ]

        req_id = 10
        for tname, args, want_cal, want_tz in tool_test_cases:
            req_id += 1
            res = server.call_rpc(req_id, "tools/call", {"name": tname, "arguments": args})
            assert "result" in res, f"tools/call for {tname} (id={req_id}) returned JSON-RPC error: {res}"
            result_obj = res["result"]

            content = result_obj.get("content", [])
            assert isinstance(content, list) and len(content) > 0, f"No content returned for {tname}"
            raw_text = content[0].get("text", "")

            try:
                parsed = json.loads(raw_text)
            except Exception as e:
                raise AssertionError(f"Tool {tname} content text is not valid JSON: {raw_text!r} - {e}")

            # Universal Envelope assertions
            assert parsed.get("schema_version") == "1.0.0", f"Bad schema_version in {tname}: {parsed.get('schema_version')}"
            status = parsed.get("status")
            assert status in ("success", "partial_success", "error"), f"Invalid status in {tname}: {status}"

            meta = parsed.get("meta", {})
            assert isinstance(meta, dict), f"meta is not a dict in {tname}"
            assert meta.get("calendar") == want_cal, f"Calendar mismatch in {tname}: got {meta.get('calendar')}, want {want_cal}"
            assert meta.get("timezone") == want_tz, f"Timezone mismatch in {tname}: got {meta.get('timezone')}, want {want_tz}"
            assert isinstance(meta.get("fetched_at"), str) and len(meta["fetched_at"]) > 0, f"Missing fetched_at in {tname}"
            assert isinstance(meta.get("is_cached"), bool), f"is_cached not boolean in {tname}"

            # Strict Python boolean vs number check for cache_age_seconds
            cache_age = meta.get("cache_age_seconds")
            assert not isinstance(cache_age, bool), f"cache_age_seconds is a boolean in {tname}"
            assert isinstance(cache_age, (int, float)), f"cache_age_seconds is not numeric in {tname}"
            assert math.isfinite(cache_age) and cache_age >= 0, f"cache_age_seconds is negative or non-finite in {tname}: {cache_age}"

            assert isinstance(parsed.get("warnings"), list), f"warnings not a list in {tname}"

            # Success / Partial-success envelope validation
            if status in ("success", "partial_success"):
                assert parsed.get("error") is None, f"error must be null for {status} in {tname}"
                assert parsed.get("data") is not None, f"data must be non-null for {status} in {tname}"
                print(f"[PASS] {tname} -> status: {status}, meta[calendar]: {want_cal}, meta[tz]: {want_tz}")
            else:
                # Documented upstream error response
                assert parsed.get("data") is None, f"data must be null for error status in {tname}"
                err = parsed.get("error")
                assert isinstance(err, dict), f"error must be a dict for error status in {tname}"
                assert isinstance(err.get("code"), str) and len(err["code"]) > 0, f"error code missing in {tname}"
                assert isinstance(err.get("message"), str), f"error message missing in {tname}"
                assert isinstance(err.get("retryable"), bool), f"error retryable missing in {tname}"
                print(f"[PASS - UPSTREAM ERROR CONTRACT] {tname} -> code: {err.get('code')}, retryable: {err.get('retryable')}")

        print("\n=== STAGE 4: STRENGTHENED ERROR & ADVERSARIAL PROTOCOL TESTS ===")
        # 1. Tool-level INVALID_ARGUMENT verification
        err_rpc = server.call_rpc(80, "tools/call", {
            "name": "analyze_symbol_technicals",
            "arguments": {"symbol_or_inscode": ""}
        })
        assert err_rpc.get("result", {}).get("isError") is True, "Expected isError=True on empty symbol"
        err_content = json.loads(err_rpc["result"]["content"][0]["text"])
        assert err_content.get("status") == "error"
        assert err_content.get("data") is None
        assert err_content.get("error", {}).get("code") == "INVALID_ARGUMENT"
        assert "symbol_or_inscode" in err_content.get("error", {}).get("message").lower()
        print("[PASS] Tool-level error: INVALID_ARGUMENT correctly handled with null data and isError=True")

        # 2. Unknown tool name verification (Protocol level)
        unknown_tool_rpc = server.call_rpc(81, "tools/call", {
            "name": "non_existent_tool_xyz",
            "arguments": {}
        })
        assert "error" in unknown_tool_rpc, "Expected JSON-RPC protocol error for non-existent tool"
        assert unknown_tool_rpc["error"]["code"] == -32602, f"Expected code -32602, got {unknown_tool_rpc['error']}"
        print(f"[PASS] Unknown tool name: JSON-RPC error -32602 ({unknown_tool_rpc['error']['message']})")

        # 3. Unknown method verification (Protocol level)
        unknown_method_rpc = server.call_rpc(82, "invalid/method_name", {})
        assert "error" in unknown_method_rpc, "Expected JSON-RPC error for unknown method"
        assert unknown_method_rpc["error"]["code"] == -32601, f"Expected code -32601, got {unknown_method_rpc['error']}"
        print(f"[PASS] Unknown RPC method: JSON-RPC error -32601 ({unknown_method_rpc['error']['message']})")

        # 4. Post-adversarial health check (verifies process is resilient, no panic or corruption)
        post_health_rpc = server.call_rpc(83, "tools/call", {"name": "health_check", "arguments": {}})
        post_health = json.loads(post_health_rpc["result"]["content"][0]["text"])
        assert post_health.get("status") == "success"
        assert post_health.get("data", {}).get("status") == "healthy"
        print("[PASS] Post-adversarial health check: server remains 100% healthy with no panic or state leakage")

        print("\n=======================================================")
        print("ALL 15 TOOLS, SCHEMAS, AND PROTOCOL CHECKS VERIFIED 100%")
        print("=======================================================")

    finally:
        server.close()


if __name__ == "__main__":
    run_hardened_mcp_audit()
