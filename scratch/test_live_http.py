import urllib.request
import urllib.error
import json
import time
import ssl
import sys

sys.stdout.reconfigure(encoding='utf-8')

USER_AGENT_BROWSER = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
USER_AGENT_DEFAULT = "Python-urllib/3.13"

ctx = ssl.create_default_context()

tests = [
    # 1. TSETMC Real SelectedIndexes 1 (Bourse)
    {
        "name": "TSETMC SelectedIndexes/1 (Bourse - Browser UA)",
        "url": "https://cdn.tsetmc.com/api/Index/GetIndexB1LastAll/SelectedIndexes/1",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 2. TSETMC Real SelectedIndexes 2 (FaraBourse)
    {
        "name": "TSETMC SelectedIndexes/2 (FaraBourse - Browser UA)",
        "url": "https://cdn.tsetmc.com/api/Index/GetIndexB1LastAll/SelectedIndexes/2",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 3. TSETMC SelectedIndexes with Default UA (Test User-Agent requirement)
    {
        "name": "TSETMC SelectedIndexes/1 (Default Python UA)",
        "url": "https://cdn.tsetmc.com/api/Index/GetIndexB1LastAll/SelectedIndexes/1",
        "headers": {"User-Agent": USER_AGENT_DEFAULT, "Accept": "application/json"}
    },
    # 4. TSETMC Legacy/Obsolete MarketOverview endpoint (Investigate HTML response)
    {
        "name": "TSETMC GetMarketOverview/1 (Obsolete Endpoint Investigation)",
        "url": "https://cdn.tsetmc.com/api/Market/GetMarketOverview/1",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 5. TSETMC Instrument Info (Valid InsCode)
    {
        "name": "TSETMC GetInstrumentInfo (Valid InsCode 35700344742885862)",
        "url": "https://cdn.tsetmc.com/api/Instrument/GetInstrumentInfo/35700344742885862",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 6. TSETMC Instrument Info (Invalid InsCode 99999999999999999)
    {
        "name": "TSETMC GetInstrumentInfo (Invalid InsCode)",
        "url": "https://cdn.tsetmc.com/api/Instrument/GetInstrumentInfo/99999999999999999",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 7. TSETMC ClosingPriceInfo (Valid InsCode)
    {
        "name": "TSETMC GetClosingPriceInfo (Valid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceInfo/35700344742885862",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 8. TSETMC ClosingPriceInfo (Invalid InsCode)
    {
        "name": "TSETMC GetClosingPriceInfo (Invalid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceInfo/99999999999999999",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 9. TSETMC BestLimits (Valid InsCode)
    {
        "name": "TSETMC BestLimits (Valid InsCode)",
        "url": "https://cdn.tsetmc.com/api/BestLimits/35700344742885862",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 10. TSETMC BestLimits (Invalid InsCode)
    {
        "name": "TSETMC BestLimits (Invalid InsCode)",
        "url": "https://cdn.tsetmc.com/api/BestLimits/99999999999999999",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 11. TSETMC ClientType Single (Valid InsCode)
    {
        "name": "TSETMC GetClientType Single (Valid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClientType/GetClientType/35700344742885862/1/0",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 12. TSETMC ClientType Single (Invalid InsCode)
    {
        "name": "TSETMC GetClientType Single (Invalid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClientType/GetClientType/99999999999999999/1/0",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 13. TSETMC Daily History (Valid InsCode)
    {
        "name": "TSETMC GetClosingPriceDailyList (Valid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList/35700344742885862/5",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 14. TSETMC Daily History (Invalid InsCode)
    {
        "name": "TSETMC GetClosingPriceDailyList (Invalid InsCode)",
        "url": "https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList/99999999999999999/5",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 15. TSETMC ClientType All Market
    {
        "name": "TSETMC GetClientTypeAll (Market Aggregate)",
        "url": "https://cdn.tsetmc.com/api/ClientType/GetClientTypeAll",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 16. Codal Search API (Valid Symbol 'فولاد')
    {
        "name": "Codal Search API (Valid Symbol 'فولاد')",
        "url": "https://search.codal.ir/api/search/v2/q?search=true&Symbol=%D9%81%D9%88%D9%84%D8%A7%D8%AF&PageNumber=1",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 17. Codal Search API (Non-existent Symbol)
    {
        "name": "Codal Search API (Non-existent Symbol)",
        "url": "https://search.codal.ir/api/search/v2/q?search=true&Symbol=%D9%86%D9%85%D8%A7%D8%AF_%D9%86%D8%A7%D9%85%D9%88%D8%AC%D9%88%D8%AF_99999",
        "headers": {"User-Agent": USER_AGENT_BROWSER, "Accept": "application/json"}
    },
    # 18. Codal Search API with Default UA
    {
        "name": "Codal Search API (Default Python UA)",
        "url": "https://search.codal.ir/api/search/v2/q?search=true&Symbol=%D9%81%D9%88%D9%84%D8%A7%D8%AF&PageNumber=1",
        "headers": {"User-Agent": USER_AGENT_DEFAULT, "Accept": "application/json"}
    }
]

print("=== STARTING COMPREHENSIVE LIVE HTTP AUDIT ===")
results = []

for t in tests:
    name = t["name"]
    url = t["url"]
    headers = t["headers"]
    req = urllib.request.Request(url, headers=headers)

    t0 = time.time()
    try:
        with urllib.request.urlopen(req, timeout=10, context=ctx) as resp:
            elapsed = time.time() - t0
            status_code = resp.getcode()
            content_type = resp.headers.get("Content-Type", "")
            raw_body = resp.read()
            size = len(raw_body)

            body_str = ""
            try:
                body_str = raw_body.decode("utf-8")
            except UnicodeDecodeError:
                body_str = raw_body.decode("latin1", errors="replace")

            is_json = False
            json_keys = []
            is_attacker = None
            body_format = "UNKNOWN"

            if "application/json" in content_type or body_str.strip().startswith(("{", "[")):
                try:
                    data = json.loads(body_str)
                    is_json = True
                    body_format = "JSON"
                    if isinstance(data, dict):
                        json_keys = list(data.keys())
                        if "IsAttacker" in data:
                            is_attacker = data["IsAttacker"]
                    elif isinstance(data, list):
                        json_keys = [f"array_len_{len(data)}"]
                except Exception:
                    body_format = "MALFORMED_JSON"
            elif "<!doctype html" in body_str.lower() or "<html" in body_str.lower():
                body_format = "HTML"
            else:
                body_format = "TEXT_OR_BINARY"

            preview = body_str[:120].replace("\r", " ").replace("\n", " ").strip()

            outcome = "JSON_SUCCESS" if is_json else "NON_JSON_RESPONSE"

            print(f"[{outcome}] {name}")
            print(f"     Status: {status_code}, Content-Type: {content_type}, Format: {body_format}, Elapsed: {elapsed*1000:.1f}ms")
            if is_json:
                print(f"     JSON Keys: {json_keys}")
                if is_attacker is not None:
                    print(f"     Observed IsAttacker: {is_attacker}")
            else:
                print(f"     Body Preview: {preview}")

            results.append({
                "name": name,
                "url": url,
                "status_code": status_code,
                "content_type": content_type,
                "body_format": body_format,
                "json_parsed": is_json,
                "json_keys": json_keys,
                "is_attacker_observed": is_attacker,
                "body_size_bytes": size,
                "elapsed_ms": round(elapsed * 1000, 1),
                "body_preview": preview,
                "verdict": outcome
            })

    except urllib.error.HTTPError as e:
        elapsed = time.time() - t0
        content_type = e.headers.get("Content-Type", "") if e.headers else ""
        err_body = e.read()
        preview = err_body[:120].decode("utf-8", errors="replace").replace("\r", " ").replace("\n", " ").strip()
        print(f"[HTTP_ERROR] {name}")
        print(f"     HTTP {e.code} ({e.reason}), Content-Type: {content_type}, Elapsed: {elapsed*1000:.1f}ms")
        print(f"     Preview: {preview}")
        results.append({
            "name": name,
            "url": url,
            "status_code": e.code,
            "content_type": content_type,
            "body_format": "ERROR_BODY",
            "json_parsed": False,
            "json_keys": [],
            "is_attacker_observed": None,
            "body_size_bytes": len(err_body),
            "elapsed_ms": round(elapsed * 1000, 1),
            "body_preview": preview,
            "verdict": f"HTTP_{e.code}_{e.reason}"
        })

    except urllib.error.URLError as e:
        elapsed = time.time() - t0
        print(f"[NETWORK_ERROR] {name} -> {e.reason}")
        results.append({
            "name": name,
            "url": url,
            "status_code": None,
            "content_type": "",
            "body_format": "NONE",
            "json_parsed": False,
            "json_keys": [],
            "is_attacker_observed": None,
            "body_size_bytes": 0,
            "elapsed_ms": round(elapsed * 1000, 1),
            "body_preview": str(e.reason),
            "verdict": "NETWORK_UNAVAILABLE"
        })

    time.sleep(0.3)

with open(r"d:\GoProjects\mcp-market\scratch\live_audit_results.json", "w", encoding="utf-8") as f:
    json.dump(results, f, ensure_ascii=False, indent=2)

print("\nAudit completed. Rigorous results saved to scratch/live_audit_results.json")
