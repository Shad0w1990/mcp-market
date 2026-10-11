import json
import subprocess
import sys
import math

sys.stdout.reconfigure(encoding='utf-8')

# 1. Fetch exact live data from mcp-market for FOOLAD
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

call_rpc(1, "initialize", {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "audit", "version": "1.0"}})

# Call get_symbol_history for limit 40
res_hist = call_rpc(2, "tools/call", {"name": "get_symbol_history", "arguments": {"symbol_or_inscode": "فولاد", "limit": 40}})
# Call analyze_symbol_technicals for limit 40
res_ta = call_rpc(3, "tools/call", {"name": "analyze_symbol_technicals", "arguments": {"symbol_or_inscode": "فولاد", "limit": 40}})

proc.stdin.close()
proc.terminate()

hist_data = json.loads(res_hist["result"]["content"][0]["text"])
ta_data = json.loads(res_ta["result"]["content"][0]["text"])

# Save raw dumps for evidence
with open(r"d:\GoProjects\mcp-market\scratch\foolad_hist_raw.json", "w", encoding="utf-8") as f:
    json.dump(hist_data, f, ensure_ascii=False, indent=2)

with open(r"d:\GoProjects\mcp-market\scratch\foolad_ta_raw.json", "w", encoding="utf-8") as f:
    json.dump(ta_data, f, ensure_ascii=False, indent=2)

records = hist_data["data"]["records"]
print(f"Total history records retrieved: {len(records)}")
if len(records) > 0:
    print(f"First record in history (newest): Date={records[0]['date_gregorian']}, Close={records[0]['closing_price']}")
    print(f"Last record in history (oldest): Date={records[-1]['date_gregorian']}, Close={records[-1]['closing_price']}")

# The engine reverses records to chronological order (oldest -> newest)
records_chronological = list(reversed(records))
closes = [r["closing_price"] for r in records_chronological]

print(f"\nChronological prices count: {len(closes)}")
print(f"Start price: {closes[0]} on {records_chronological[0]['date_gregorian']}")
print(f"End price: {closes[-1]} on {records_chronological[-1]['date_gregorian']}")

# --- INDEPENDENT REFERENCE IMPLEMENTATION IN PYTHON ---

# 1. Independent SMA(20) at last bar (index 39)
# Window is closes[20:40] (last 20 prices)
sma20_ref = sum(closes[-20:]) / 20.0

# 2. Independent EMA(12)
# Seed is SMA(12) over first 12 prices (indices 0..11)
alpha12 = 2.0 / (12 + 1)
ema12_val = sum(closes[:12]) / 12.0
for p in closes[12:]:
    ema12_val = (p * alpha12) + (ema12_val * (1.0 - alpha12))
ema12_ref = ema12_val

# 3. Independent EMA(26)
alpha26 = 2.0 / (26 + 1)
ema26_val = sum(closes[:26]) / 26.0
for p in closes[26:]:
    ema26_val = (p * alpha26) + (ema26_val * (1.0 - alpha26))
ema26_ref = ema26_val

# 4. Independent MACD
# MACD line = EMA12 - EMA26 for each bar starting from index 25
macd_series = []
# Calculate EMA12 for each bar starting at 11
ema12_arr = [None] * len(closes)
e12 = sum(closes[:12]) / 12.0
ema12_arr[11] = e12
for i in range(12, len(closes)):
    e12 = (closes[i] * alpha12) + (e12 * (1.0 - alpha12))
    ema12_arr[i] = e12

ema26_arr = [None] * len(closes)
e26 = sum(closes[:26]) / 26.0
ema26_arr[25] = e26
for i in range(26, len(closes)):
    e26 = (closes[i] * alpha26) + (e26 * (1.0 - alpha26))
    ema26_arr[i] = e26

for i in range(25, len(closes)):
    macd_series.append(ema12_arr[i] - ema26_arr[i])

macd_last_ref = macd_series[-1]

# Signal line is EMA(9) of macd_series
alpha9 = 2.0 / (9 + 1)
sig9 = sum(macd_series[:9]) / 9.0
for m in macd_series[9:]:
    sig9 = (m * alpha9) + (sig9 * (1.0 - alpha9))
signal_last_ref = sig9
hist_last_ref = macd_last_ref - signal_last_ref

# 5. Independent Wilder's RSI(14)
# First 14 price changes: index 1 to 14
gains = []
losses = []
for i in range(1, 15):
    diff = closes[i] - closes[i-1]
    if diff > 0:
        gains.append(diff)
        losses.append(0.0)
    else:
        gains.append(0.0)
        losses.append(-diff)

avg_gain = sum(gains) / 14.0
avg_loss = sum(losses) / 14.0

for i in range(15, len(closes)):
    diff = closes[i] - closes[i-1]
    g = diff if diff > 0 else 0.0
    l = -diff if diff < 0 else 0.0
    avg_gain = (avg_gain * 13.0 + g) / 14.0
    avg_loss = (avg_loss * 13.0 + l) / 14.0

if avg_loss == 0:
    rsi_ref = 100.0
else:
    rs = avg_gain / avg_loss
    rsi_ref = 100.0 - (100.0 / (1.0 + rs))

# 6. Independent Bollinger Bands (20, 2.0)
bb_prices = closes[-20:]
bb_mid = sum(bb_prices) / 20.0
bb_var = sum((p - bb_mid) ** 2 for p in bb_prices) / 20.0
bb_std = math.sqrt(bb_var)
bb_upper = bb_mid + (2.0 * bb_std)
bb_lower = bb_mid - (2.0 * bb_std)

# --- COMPARISON WITH ENGINE OUTPUT ---
engine_latest = ta_data["data"]["latest"]

print("\n================== AUDIT COMPARISON =================")
print(f"Price at last bar: Engine={engine_latest['close']}, Ref={closes[-1]}")
print(f"SMA(20):           Engine={engine_latest['sma']['sma_20']}, Ref={sma20_ref}, Diff={abs(engine_latest['sma']['sma_20'] - sma20_ref)}")
print(f"EMA(12):           Engine={engine_latest['ema']['ema_12']}, Ref={ema12_ref}, Diff={abs(engine_latest['ema']['ema_12'] - ema12_ref)}")
print(f"EMA(26):           Engine={engine_latest['ema']['ema_26']}, Ref={ema26_ref}, Diff={abs(engine_latest['ema']['ema_26'] - ema26_ref)}")
print(f"RSI(14):           Engine={engine_latest['rsi']}, Ref={rsi_ref}, Diff={abs(engine_latest['rsi'] - rsi_ref)}")
print(f"MACD Line:         Engine={engine_latest['macd']['macd']}, Ref={macd_last_ref}, Diff={abs(engine_latest['macd']['macd'] - macd_last_ref)}")
print(f"MACD Signal:       Engine={engine_latest['macd']['signal']}, Ref={signal_last_ref}, Diff={abs(engine_latest['macd']['signal'] - signal_last_ref)}")
print(f"MACD Hist:         Engine={engine_latest['macd']['histogram']}, Ref={hist_last_ref}, Diff={abs(engine_latest['macd']['histogram'] - hist_last_ref)}")
print(f"BB Middle:         Engine={engine_latest['bollinger_bands']['middle']}, Ref={bb_mid}, Diff={abs(engine_latest['bollinger_bands']['middle'] - bb_mid)}")
print(f"BB Upper:          Engine={engine_latest['bollinger_bands']['upper']}, Ref={bb_upper}, Diff={abs(engine_latest['bollinger_bands']['upper'] - bb_upper)}")
print(f"BB Lower:          Engine={engine_latest['bollinger_bands']['lower']}, Ref={bb_lower}, Diff={abs(engine_latest['bollinger_bands']['lower'] - bb_lower)}")
print("=====================================================")
