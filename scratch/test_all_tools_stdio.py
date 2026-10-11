import json
import subprocess
import sys

sys.stdout.reconfigure(encoding='utf-8')

def test_all_15_tools():
    proc = subprocess.Popen(
        [r"d:\GoProjects\mcp-market\mcp-market.exe"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        encoding="utf-8"
    )

    def call_rpc(msg_id, method, params=None):
        payload = {"jsonrpc": "2.0", "id": msg_id, "method": method}
        if params is not None:
            payload["params"] = params
        proc.stdin.write(json.dumps(payload) + "\n")
        proc.stdin.flush()
        line = proc.stdout.readline()
        return json.loads(line)

    # 1. Initialize
    init_res = call_rpc(1, "initialize", {
        "protocolVersion": "2024-11-05",
        "capabilities": {},
        "clientInfo": {"name": "test-client", "version": "1.0.0"}
    })
    assert init_res.get("result", {}).get("serverInfo", {}).get("name") == "IranMarketMCP"
    print("[PASS] MCP initialize: IranMarketMCP connected")

    # 2. tools/list
    list_res = call_rpc(2, "tools/list")
    tools = list_res.get("result", {}).get("tools", [])
    assert len(tools) == 15, f"Expected 15 tools, got {len(tools)}"
    print(f"[PASS] tools/list: verified exactly {len(tools)} registered tools")

    # Verify tool contract for each of the 15 tools
    tool_calls = [
        # Base tools (2)
        ("health_check", {}, "gregorian", "UTC"),
        ("get_server_info", {}, "gregorian", "UTC"),
        # TSETMC market tools (7)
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
        # Technical analysis engine (1)
        ("analyze_symbol_technicals", {"symbol_or_inscode": "فولاد", "limit": 40}, "gregorian", "Asia/Tehran"),
    ]

    for idx, (tname, args, want_cal, want_tz) in enumerate(tool_calls, start=3):
        res = call_rpc(idx, "tools/call", {"name": tname, "arguments": args})
        content = res.get("result", {}).get("content", [])
        assert len(content) > 0, f"No content for {tname}"
        raw_text = content[0].get("text", "")
        parsed = json.loads(raw_text)

        assert parsed.get("schema_version") == "1.0.0", f"Bad schema_version in {tname}"
        if parsed.get("status") not in ["success", "partial_success"]:
            print(f"FAILED on {tname}, payload: {raw_text}")
        assert parsed.get("status") in ["success", "partial_success"], f"Status error in {tname}: {parsed.get('status')}"
        assert parsed.get("error") is None, f"error not null in {tname}"
        assert parsed.get("data") is not None, f"data null in {tname}"
        assert isinstance(parsed.get("warnings"), list), f"warnings not list in {tname}"

        meta = parsed.get("meta", {})
        assert meta.get("calendar") == want_cal, f"Calendar mismatch in {tname}: got {meta.get('calendar')}, want {want_cal}"
        assert meta.get("timezone") == want_tz, f"Timezone mismatch in {tname}: got {meta.get('timezone')}, want {want_tz}"
        assert "fetched_at" in meta and len(meta["fetched_at"]) > 0, f"Missing fetched_at in {tname}"
        assert isinstance(meta.get("is_cached"), bool), f"is_cached not boolean in {tname}"
        assert isinstance(meta.get("cache_age_seconds"), (int, float)), f"cache_age_seconds not number in {tname}"

        if tname == "analyze_symbol_technicals":
            data = parsed.get("data", {})
            latest = data.get("latest", {})
            print(f"   [TA Detail] Symbol: {data.get('symbol')}, Candles: {data.get('candle_count')}, Close: {latest.get('close')}")
            print(f"   [TA Indicators] RSI: {latest.get('rsi')}, SMA20: {latest.get('sma', {}).get('sma_20')}, EMA12: {latest.get('ema', {}).get('ema_12')}, MACD: {latest.get('macd', {}).get('macd')}")

        print(f"[PASS] {tname} -> status: {parsed.get('status')}, calendar: {meta.get('calendar')}, timezone: {meta.get('timezone')}")

    # Test error contract
    err_res = call_rpc(99, "tools/call", {"name": "analyze_symbol_technicals", "arguments": {"symbol_or_inscode": ""}})
    assert err_res.get("result", {}).get("isError") is True
    err_content = json.loads(err_res["result"]["content"][0]["text"])
    assert err_content.get("status") == "error"
    assert err_content.get("error", {}).get("code") == "INVALID_ARGUMENT"
    assert err_content.get("data") is None
    print(f"[PASS] Error contract verification -> code: {err_content.get('error', {}).get('code')}")

    proc.stdin.close()
    proc.terminate()
    print("\nALL 15 MCP TOOLS AND CONTRACTS AUDITED & VERIFIED SUCCESSFULLY!")

if __name__ == "__main__":
    test_all_15_tools()
