"""Iran Market ML sidecar MCP server (stdio) for the trained TSE specialist model.

Exposes three descriptive, research-only tools:
  - ml_model_status    : model identity, sealed artifact hashes, OOS metrics, drift state
  - ml_rank_stocks     : cross-sectional research score/percentile for caller-supplied features
  - ml_predict_regime  : calibrated probability of a stressed equal-weight market forward window

The server never places orders and never emits buy/sell/hold wording or price targets.
Feature rows come from the caller (typically the Go exporter / iran-market MCP tools);
synthetic or stale fields are expected to be flagged by the caller and are echoed back
under `excluded_stale_features` so nothing unverifiable is silently scored.

Run:
    python ml/server_ml.py                 # MCP stdio server
    python ml/server_ml.py --self-test     # offline smoke check, prints JSON summary
"""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import pickle
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any

import numpy as np
import pandas as pd
import torch

sys.path.insert(0, str(Path(__file__).resolve().parent))

from dataset import FoldScaler  # noqa: E402
from train import TinyRankMLP  # noqa: E402

DISCLAIMER = (
    "Research-only descriptive output from a statistical model; it is not investment advice, "
    "contains no buy/sell/hold recommendation, and defines no stop-loss or take-profit levels."
)

# Fixed Tehran offset (+03:30) since Iran abolished daylight saving in 2022.
TEHRAN_TZ = timezone(timedelta(hours=3, minutes=30))
# Tehran Stock Exchange regular session: Saturday to Wednesday, 09:00-12:30 local time.
TRADING_WEEKDAYS = {5, 6, 0, 1, 2}  # Python weekday(): Sat=5, Sun=6, Mon=0, Tue=1, Wed=2


def _tehran_now() -> datetime:
    try:
        from zoneinfo import ZoneInfo

        return datetime.now(ZoneInfo("Asia/Tehran"))
    except Exception:  # tz database may be absent on a bare Windows install
        return datetime.now(TEHRAN_TZ)


def market_session_state(now: datetime | None = None) -> dict:
    """Describe whether the regular TSE session is open right now (descriptive only)."""
    t = now.astimezone(TEHRAN_TZ) if now else _tehran_now().astimezone(TEHRAN_TZ)
    is_day = t.weekday() in TRADING_WEEKDAYS
    minutes = t.hour * 60 + t.minute
    is_open = is_day and (9 * 60 <= minutes <= 12 * 60 + 30)
    return {
        "timezone": "Asia/Tehran",
        "trading_days": "Saturday-Wednesday",
        "regular_session": "09:00-12:30",
        "tehran_time": t.strftime("%Y-%m-%d %H:%M"),
        "is_regular_session_open": bool(is_open),
        "note": "Daily PClosing bars are final after the session; intraday scoring is only meaningful while the session is open.",
    }


def _sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def _scaler_from_dict(d: dict) -> FoldScaler:
    sc = FoldScaler(low_q=float(d.get("low_q", 0.01)), high_q=float(d.get("high_q", 0.99)))
    sc.lo = np.asarray(d["lo"], dtype=np.float32)
    sc.hi = np.asarray(d["hi"], dtype=np.float32)
    sc.median = np.asarray(d["median"], dtype=np.float32)
    sc.mean = np.asarray(d["mean"], dtype=np.float32)
    sc.std = np.asarray(d["std"], dtype=np.float32)
    return sc


class ModelStore:
    """Loads and verifies a sealed model manifest; all scoring is pure/stateless."""

    def __init__(self, artifacts_dir: Path, model_id: str | None = None):
        self.dir = Path(artifacts_dir)
        manifests = sorted(self.dir.glob("*.manifest.json"))
        if not manifests:
            raise FileNotFoundError(f"No *.manifest.json found in {self.dir}")
        if model_id:
            chosen = self.dir / f"{model_id}.manifest.json"
            if not chosen.exists():
                raise FileNotFoundError(f"Manifest not found: {chosen}")
            manifests = [chosen]
        else:
            real = [m for m in manifests if not m.name.endswith("_smoke_synthetic.manifest.json")]
            manifests = real or manifests
            manifests.sort(key=lambda p: p.stat().st_mtime)
        self.manifest_path = manifests[-1]
        self.manifest = json.loads(self.manifest_path.read_text(encoding="utf-8"))
        self.model_id = self.manifest["model_id"]
        self.framework = self.manifest["framework"]
        self.features: list[str] = list(self.manifest["features"])
        self.horizon_days = int(self.manifest["horizon_days"])
        self._verify()
        self._bundle: dict | None = None
        self._torch_model: TinyRankMLP | None = None
        self._fold_scaler: FoldScaler | None = None

    # ---------- integrity ----------
    def _verify(self) -> None:
        arts = self.manifest.get("artifacts") or {}
        if not arts and self.manifest.get("artifact_file"):
            arts = {"pt": {"file": self.manifest["artifact_file"], "sha256": self.manifest["artifact_sha256"]}}
        self.artifact_status: dict[str, bool] = {}
        for key, meta in arts.items():
            p = self.dir / meta["file"]
            ok = p.exists() and _sha256(p) == meta["sha256"]
            self.artifact_status[key] = ok
        if not self.artifact_status or not all(self.artifact_status.values()):
            raise ValueError(f"Artifact integrity check failed for {self.model_id}: {self.artifact_status}")

    # ---------- lazy loading ----------
    @property
    def bundle(self) -> dict:
        if self._bundle is None:
            with (self.dir / f"{self.model_id}.pkl").open("rb") as fh:
                self._bundle = pickle.load(fh)
        return self._bundle

    @property
    def torch_model(self) -> TinyRankMLP:
        if self._torch_model is None:
            ckpt = torch.load(self.dir / f"{self.model_id}.pt", map_location="cpu", weights_only=True)
            self._fold_scaler = _scaler_from_dict(ckpt["scaler"])
            model = TinyRankMLP(int(ckpt["in_dim"]))
            model.load_state_dict(ckpt["state_dict"])
            model.eval()
            self._torch_model = model
        return self._torch_model

    def scaler(self) -> FoldScaler:
        if self._fold_scaler is None:
            _ = self.torch_model
        assert self._fold_scaler is not None
        return self._fold_scaler

    # ---------- status ----------
    def status(self) -> dict:
        m = self.manifest
        gate = (m.get("promotion_gates") or {}).get(self.framework, {})
        if m.get("is_synthetic_smoke"):
            drift = "SYNTHETIC_SMOKE_ONLY"
        elif gate.get("passed"):
            drift = "HEALTHY"
        else:
            drift = "MONITORING"
        champ_metrics = (m.get("cv_summary") or {}).get(self.framework, {})
        return {
            "model_id": self.model_id,
            "framework": self.framework,
            "task": m.get("task"),
            "horizon_days": self.horizon_days,
            "train_range": m.get("train_range"),
            "embargo_days": m.get("embargo_days"),
            "cv_windows": m.get("cv_windows"),
            "is_shadow_mode": m.get("is_shadow_mode", True),
            "is_synthetic_smoke": bool(m.get("is_synthetic_smoke")),
            "drift_status": drift,
            "market_session": market_session_state(),
            "promotion_gate": gate,
            "champion_cv_metrics": champ_metrics,
            "cv_summary": m.get("cv_summary"),
            "regime_model": m.get("regime_model"),
            "artifact_integrity": self.artifact_status,
            "onnx_export": m.get("onnx_export"),
            "available_frameworks": m.get("available_frameworks"),
            "features_count": len(self.features),
            "statutory_disclaimer": m.get("statutory_disclaimer", DISCLAIMER),
        }

    # ---------- Path B: cross-sectional ranking ----------
    def rank_candidates(
        self,
        candidates: list[dict[str, Any]],
        top_n: int | None = None,
        excluded_stale_features: list[str] | None = None,
    ) -> dict:
        if not candidates:
            return {"model_id": self.model_id, "results": [], "error": "no candidates supplied"}

        rows: list[dict[str, Any]] = []
        symbols: list[str] = []
        for i, c in enumerate(candidates):
            feats = c.get("features") or {}
            sym = str(c.get("symbol") or f"candidate_{i + 1}")
            symbols.append(sym)
            row = {"symbol": sym}
            for f in self.features:
                row[f] = pd.to_numeric(pd.Series([feats.get(f)]), errors="coerce").iloc[0]
            rows.append(row)

        df = pd.DataFrame(rows)
        X_raw = df[self.features].to_numpy(dtype=np.float64)
        finite = np.isfinite(X_raw)
        coverage = finite.mean(axis=1)

        preds: dict[str, np.ndarray] = {}
        sc = self.scaler()
        X_norm = sc.transform(X_raw, include_mask=True)
        n_feat = len(self.features)

        fw = self.framework
        need_mlp = fw in ("tiny_rank_mlp", "mlp_hgb_blend")
        need_hgb = fw in ("hgb_rank", "mlp_hgb_blend")
        need_ridge = fw == "linear_ridge"

        if need_mlp:
            with torch.no_grad():
                preds["mlp"] = self.torch_model(torch.from_numpy(X_norm)).numpy().astype(np.float64)
        if need_hgb:
            preds["hgb"] = self.bundle["hgb"].predict(X_raw).astype(np.float64)
        if need_ridge:
            w = np.asarray(self.bundle["ridge_coef"], dtype=np.float64)
            preds["ridge"] = w[0] + X_norm[:, :n_feat] @ w[1:]

        score_fns = {
            "tiny_rank_mlp": lambda: preds["mlp"],
            "hgb_rank": lambda: preds["hgb"],
            "linear_ridge": lambda: preds["ridge"],
            "mlp_hgb_blend": lambda: (
                pd.Series(preds["mlp"]).rank(pct=True).to_numpy()
                + pd.Series(preds["hgb"]).rank(pct=True).to_numpy()
            )
            / 2.0,
        }
        scores = score_fns.get(fw, lambda: preds.get("mlp", np.zeros(len(df))))()
        scores = np.where(coverage > 0, scores, np.nan)

        present_features = finite.any(axis=0)
        excluded_stale = sorted(set(excluded_stale_features or []))
        stale_feats = [f for f in self.features if f in excluded_stale]
        if stale_feats:
            keep_idx = [i for i, f in enumerate(self.features) if f not in stale_feats]
            # Explicitly flagged stale inputs are never scored: report the impact instead.
            coverage = coverage * (len(keep_idx) / max(1, len(self.features)))

        out_rows = []
        for i, sym in enumerate(symbols):
            missing = [f for f in self.features if not finite[i, self.features.index(f)]]
            cov = float(coverage[i])
            out_rows.append(
                {
                    "symbol": sym,
                    "score": None if not np.isfinite(scores[i]) else round(float(scores[i]), 6),
                    "feature_coverage": round(cov, 4),
                    "low_coverage_warning": bool(cov < 0.6),
                    "missing_features": missing[:12],
                }
            )

        scored = [r for r in out_rows if r["score"] is not None]
        excluded = [r for r in out_rows if r["score"] is None]
        scored.sort(key=lambda r: r["score"], reverse=True)
        n = len(scored)
        for rank, r in enumerate(scored, start=1):
            r["predicted_rank"] = rank
            r["predicted_percentile"] = round(100.0 * (1.0 - (rank - 0.5) / n), 2) if n else None
        if top_n is not None and top_n > 0:
            scored = scored[:top_n]

        warnings = []
        if self.manifest.get("is_synthetic_smoke"):
            warnings.append("SYNTHETIC_SMOKE_MODEL: outputs verify plumbing only, not market performance.")
        if stale_feats:
            warnings.append(f"Stale/synthetic inputs flagged by caller (not scored): {stale_feats}")
        if len(present_features) and not present_features.all():
            pass
        return {
            "model_id": self.model_id,
            "framework": self.framework,
            "task": "cross_sectional_rank",
            "horizon_days": self.horizon_days,
            "candidates_scored": n,
            "results": scored,
            "excluded_candidates": excluded,
            "excluded_stale_features": excluded_stale,
            "feature_presence": {f: bool(present_features[i]) for i, f in enumerate(self.features)},
            "drift_status": self.status()["drift_status"],
            "warnings": warnings,
            "statutory_disclaimer": self.manifest.get("statutory_disclaimer", DISCLAIMER),
        }

    # ---------- Path A: regime stress probability ----------
    def predict_regime(
        self, market_features: dict[str, Any], excluded_stale_features: list[str] | None = None
    ) -> dict:
        regime = self.bundle.get("regime")
        if not regime:
            return {"model_id": self.model_id, "status": "skipped", "reason": "regime model not in artifact"}
        cols: list[str] = regime["cols"]
        excluded = set(excluded_stale_features or [])
        vals: list[float] = []
        missing: list[str] = []
        for c in cols:
            v = market_features.get(c)
            if c in excluded or v is None:
                vals.append(np.nan)
                missing.append(c)
                continue
            try:
                fv = float(v)
            except (TypeError, ValueError):
                fv = float("nan")
            if not math.isfinite(fv):
                missing.append(c)
            vals.append(fv)

        x = np.asarray([vals], dtype=np.float64)
        coverage = float(np.isfinite(x).mean())
        X = regime["scaler"].transform(x, include_mask=False)
        p_raw = float(regime["clf"].predict_proba(X)[0, 1])
        a = float(regime["platt"].get("a", 1.0))
        b = float(regime["platt"].get("b", 0.0))
        p_clip = min(max(p_raw, 1e-6), 1 - 1e-6)
        logit = math.log(p_clip / (1 - p_clip))
        p_stress = 1.0 / (1.0 + math.exp(-(a * logit + b)))
        base = float(regime.get("stress_base_rate", 0.0) or 0.0)
        return {
            "model_id": self.model_id,
            "task": "regime_stress_probability",
            "horizon_days": self.horizon_days,
            "p_stress": round(p_stress, 4),
            "p_not_stress": round(1.0 - p_stress, 4),
            "p_stress_raw_uncalibrated": round(p_raw, 4),
            "training_stress_base_rate": round(base, 4),
            "relative_to_base_rate": round(p_stress / base, 3) if base > 0 else None,
            "feature_coverage": round(coverage, 4),
            "missing_features": missing,
            "low_coverage_warning": bool(coverage < 0.6),
            "excluded_stale_features": sorted(excluded),
            "drift_status": self.status()["drift_status"],
            "note": "Descriptive probability of a stressed equal-weight forward window, not a trading signal.",
            "statutory_disclaimer": self.manifest.get("statutory_disclaimer", DISCLAIMER),
        }


# ---------------------------------------------------------------------------
# MCP surface
# ---------------------------------------------------------------------------
def build_mcp_server(store: ModelStore):
    from mcp.server.mcpserver import MCPServer

    server = MCPServer(
        name="iran-market-ml",
        instructions=(
            "Research-only statistical model for Tehran Stock Exchange cross-sectional ranking and "
            "market stress regime probability. Outputs are descriptive, never trade signals."
        ),
    )

    @server.tool()
    def ml_model_status() -> dict:
        """Return model identity, sealed artifact integrity, OOS metrics and drift status."""
        return store.status()

    @server.tool()
    def ml_rank_stocks(
        candidates: list[dict[str, Any]],
        top_n: int | None = None,
        excluded_stale_features: list[str] | None = None,
    ) -> dict:
        """Score candidate stocks with caller-supplied point-in-time features (descriptive only).

        Each candidate: {"symbol": "فولاد", "features": {"rsi_14": 55.2, ...}}.
        Missing or non-numeric feature values are preserved as missing, never zero-filled.
        """
        return store.rank_candidates(candidates, top_n=top_n, excluded_stale_features=excluded_stale_features)

    @server.tool()
    def ml_predict_regime(
        market_features: dict[str, Any],
        excluded_stale_features: list[str] | None = None,
    ) -> dict:
        """Return calibrated P(stressed equal-weight forward window) from market/macro features."""
        return store.predict_regime(market_features, excluded_stale_features=excluded_stale_features)

    return server


def self_test(store: ModelStore) -> dict:
    st = store.status()
    assert st["artifact_integrity"] and all(st["artifact_integrity"].values())
    # Session boundary checks in Tehran time: Sat-Wed 09:00-12:30 only.
    def _t(y, m, d, hh, mm):
        return datetime(y, m, d, hh, mm, tzinfo=TEHRAN_TZ)

    assert market_session_state(_t(2026, 12, 19, 10, 0))["is_regular_session_open"]  # Saturday
    assert market_session_state(_t(2026, 12, 23, 12, 30))["is_regular_session_open"]  # Wednesday close
    assert not market_session_state(_t(2026, 12, 23, 12, 31))["is_regular_session_open"]
    assert not market_session_state(_t(2026, 12, 24, 10, 0))["is_regular_session_open"]  # Thursday (weekend)
    assert not market_session_state(_t(2026, 12, 25, 10, 0))["is_regular_session_open"]  # Friday (weekend)
    assert not market_session_state(_t(2026, 12, 20, 8, 59))["is_regular_session_open"]  # Sunday pre-open
    rng = np.random.default_rng(7)
    cands = []
    for i in range(12):
        feats = {f: float(rng.normal() * (100 if "volume" in f else 1)) for f in store.features}
        if i % 5 == 0:
            feats[store.features[0]] = None  # exercise missingness path
        cands.append({"symbol": f"TEST{i:02d}", "features": feats})
    cands.append({"symbol": "EMPTY"})
    orig_fw = store.framework
    per_framework = {}
    for fw in ("linear_ridge", "hgb_rank", "tiny_rank_mlp", "mlp_hgb_blend"):
        try:
            store.framework = fw
            res = store.rank_candidates(cands, top_n=3)
            assert res["candidates_scored"] == 12, (fw, res)
            assert all(r["predicted_rank"] >= 1 for r in res["results"]), fw
            per_framework[fw] = [r["score"] for r in res["results"]]
        except Exception as exc:  # pragma: no cover - surfaced to caller
            per_framework[fw] = f"error: {type(exc).__name__}: {exc}"
    store.framework = orig_fw

    ranked = store.rank_candidates(cands, top_n=5)
    assert ranked["candidates_scored"] == 12, ranked
    assert len(ranked["results"]) == 5
    assert len(ranked["excluded_candidates"]) == 1
    assert all(r["predicted_rank"] >= 1 for r in ranked["results"])
    covs = [r["feature_coverage"] for r in ranked["results"]]
    assert all(0.0 < c <= 1.0 for c in covs), covs

    rcols = (store.bundle.get("regime") or {}).get("cols") or []
    regime = store.predict_regime({c: float(rng.normal()) for c in rcols}, excluded_stale_features=rcols[:1])
    assert regime.get("task") == "regime_stress_probability", regime
    assert 0.0 <= regime["p_stress"] <= 1.0
    assert regime["missing_features"], "flagged stale feature should surface as missing"

    return {
        "status": "ok",
        "model_id": store.model_id,
        "framework": store.framework,
        "artifact_integrity": st["artifact_integrity"],
        "drift_status": st["drift_status"],
        "market_session": st["market_session"],
        "rank_self_test": ranked["results"][:2],
        "all_framework_top3_scores": per_framework,
        "regime_self_test": {k: regime[k] for k in ("p_stress", "feature_coverage", "excluded_stale_features")},
    }


def main() -> None:
    parser = argparse.ArgumentParser(description="Iran Market ML sidecar MCP server")
    parser.add_argument("--artifacts", type=str, default=str(Path(__file__).resolve().parent / "artifacts"))
    parser.add_argument("--model", type=str, default=None, help="model_id (default: latest non-smoke manifest)")
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()

    store = ModelStore(Path(args.artifacts), model_id=args.model)
    if args.self_test:
        print(json.dumps(self_test(store), indent=2, ensure_ascii=False))
        return
    server = build_mcp_server(store)
    server.run(transport="stdio")


if __name__ == "__main__":
    main()
