# ml — Iran Market specialist model (research only)

Small tabular ML pipeline for Tehran Stock Exchange data. Every output is descriptive and
probabilistic: no buy/sell/hold wording, no stop-loss or take-profit levels, no automated orders.

## Files

| File | Role |
|---|---|
| `dataset.py` | JSONL/Parquet loader, forward labels on `PClosing` (VWAP), purged walk-forward splits with embargo, fold-local scaler + missingness mask, exact Spearman IC |
| `evaluate.py` | OOS scoring with TSE costs from `internal/analysis/backtest` (`DefaultFeeModel` + slippage), upper-lock entry filter, phase-4 promotion gate |
| `train.py` | Trains and compares ridge, `TinyRankMLP` (PyTorch, CUDA if present), `HistGradientBoosting`, `RandomForest`, and an MLP+HGB rank-average blend; picks the champion on OOS IC; refits on full history; saves sealed manifest + ONNX |
| `server_ml.py` | Sidecar MCP server (`stdio`) with `ml_model_status`, `ml_rank_stocks`, `ml_predict_regime`; verifies artifact SHA-256 on load |
| `artifacts/` | `*.pt` (MLP + scaler), `*.pkl` (HGB, ridge weights, Path A regime model), `*.onnx`, `*.manifest.json` (ignored by git) |

## Commands

Export features from TSETMC (needs reachable `cdn.tsetmc.com`):

```powershell
cd D:\GoProjects\mcp-market
go run ./cmd/export-features -top 200 -limit 1200 -out ml/data
```

`-limit` accepts up to `4000` daily bars via `GetRawSymbolHistoryDeep`; `momentum_12_1`
(253-bar warmup) only materializes on deep exports. Interactive MCP tools keep the 300-bar cap.

Train on real data (multi-year default that finishes in reasonable time):

```powershell
python ml/train.py --data ml/data/features_daily.jsonl --horizon 5 --embargo 5 `
  --train-days 480 --test-days 60 --step-days 60 --min-trade-value 20000000000
```

Add `--no-rf` to skip the RandomForest sanity check on large panels.

Pipeline smoke test on **synthetic** data (never real performance):

```powershell
python ml/train.py --smoke
python ml/server_ml.py --self-test --model tse_ranker_smoke_synthetic
```

Run the MCP sidecar:

```powershell
python ml/server_ml.py --artifacts ml/artifacts            # latest non-smoke manifest
```

## Model selection and leakage guards

- Train window `T`, then `embargo >= horizon` trading days, then test window. No test rows in fitting or scaling.
- HGB grid is chosen on an inner chronological validation slice of each train window, then refit on the whole window.
- MLP early stopping uses an inner validation slice with embargo; no random row splits anywhere.
- Features are normalized with a fold-local winsorizer/median-imputer/z-scorer; missing values also enter the network as an explicit mask.
- Labels drop rows whose forward window crosses an unexplained price gap or suspicious return.
- RandomForest is a sanity check only; it is never champion because its artifact is heavy.
- Path A regime model: class-balanced logistic regression, Platt-calibrated on the held-out tail of market history.

## Status

- Real dataset exported on 2026-12-21: 199 liquid symbols, 215,273 daily rows, 2021-12-19 to 2026-12-20
  (1,197 labelled trading dates, 48 usable features after dropping sparse/constant ones).
- Trained model `tse_ranker_h5_v1` (horizon 5 sessions, 12 purged walk-forward windows from 2023-10-01 to
  2026-09-30): champion is `hgb_rank` with OOS mean Spearman IC `+0.3023`, positive-IC ratio `0.97`,
  top-decile net `+0.85%` per 5 sessions after TSE costs, spread `+3.84%`; all roadmap gates pass.
  `mlp_hgb_blend` is close (`IC +0.2947`, net `+0.86%`).
- Path A stress regime classifier did not beat the base-rate Brier score out of sample
  (`0.1249` vs `0.1166`), so its probability should be treated as experimental.
- Trained rows are Saturday to Wednesday only (Thursday/Friday count = 0 among 1,202 dates), matching the
  TSE regular week. `ml_model_status` now reports Tehran session state (09:00-12:30, Sat-Wed).
- `D:\mcp\bin\mcp-market.exe` still has the old index-history parser until the MCP server process is restarted;
  `D:\mcp\mcp-market.exe` already contains the `FlexString` fix.
- Model output is descriptive ranking/probability only; it is not a buy/sell signal and was not yet run in
  live shadow mode for 20-40 sessions.
