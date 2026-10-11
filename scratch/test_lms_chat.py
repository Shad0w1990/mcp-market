import urllib.request
import json
import sys

url = "http://127.0.0.1:1234/v1/chat/completions"
payload = {
    "model": "qwen3.8-9b-distill",
    "messages": [
        {"role": "user", "content": "Ping. Answer with 'pong' only."}
    ],
    "temperature": 0.1,
    "max_tokens": 10
}

req = urllib.request.Request(
    url,
    data=json.dumps(payload).encode("utf-8"),
    headers={"Content-Type": "application/json"}
)

try:
    with urllib.request.urlopen(req, timeout=30) as resp:
        res = json.loads(resp.read().decode("utf-8"))
        print("[SUCCESS] LM Studio HTTP Server responded:")
        print(json.dumps(res, indent=2))
except urllib.error.HTTPError as e:
    print(f"[HTTP ERROR {e.code}] {e.reason}:", file=sys.stderr)
    print(e.read().decode("utf-8", errors="replace"), file=sys.stderr)
    sys.exit(1)
except Exception as e:
    print(f"[ERROR] Request failed: {e}", file=sys.stderr)
    sys.exit(1)
