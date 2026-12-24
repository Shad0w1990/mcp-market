"""Point-in-time dataset loader, label builder, and purged walk-forward splits."""

from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path

import numpy as np
import pandas as pd

# Non-feature metadata columns preserved for alignment, filtering, and auditing.
META_COLS = {
    "date",
    "symbol",
    "ins_code",
    "sector_code",
    "close",
    "yesterday_price",
    "volume",
    "value",
    "trades_count",
    "pe",
    "is_upper_locked",
    "is_lower_locked",
    "is_limit_locked",
    "gap_flag",
    "has_client_type",
}

# Market-level columns usable as context features in both Path A and Path B.
CONTEXT_COLS = [
    "band_pct_at_t",
    "ew_ret_1d",
    "overall_ret_1d",
    "ew_drawdown_ath_pct",
    "overall_minus_ew_20d",
]


def load_dataset(path: str | Path) -> tuple[pd.DataFrame, list[str]]:
    """Load JSONL (from cmd/export-features) or Parquet into a flat DataFrame."""
    p = Path(path)
    pq_path = p.with_suffix(".parquet")
    if p.suffix.lower() == ".parquet":
        df = pd.read_parquet(p)
        feat_cols = [c for c in df.columns if c not in META_COLS and not c.startswith("y_") and c != "label_valid"]
        return df.sort_values(["date", "symbol"]).reset_index(drop=True), sorted(feat_cols)

    # Reuse the Parquet cache when it is at least as fresh as the JSONL export.
    if pq_path.exists() and pq_path.stat().st_mtime >= p.stat().st_mtime:
        df = pd.read_parquet(pq_path)
        feat_cols = [c for c in df.columns if c not in META_COLS and not c.startswith("y_") and c != "label_valid"]
        return df.sort_values(["date", "symbol"]).reset_index(drop=True), sorted(feat_cols)

    rows = []
    feat_keys: set[str] = set()
    with p.open("r", encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            obj = json.loads(line)
            feats = obj.pop("features", None) or {}
            feat_keys.update(feats.keys())
            obj.update(feats)
            rows.append(obj)

    if not rows:
        raise ValueError(f"No rows loaded from {p}")

    df = pd.DataFrame(rows)
    df["date"] = pd.to_datetime(df["date"]).dt.strftime("%Y-%m-%d")
    feat_cols = sorted(feat_keys | {c for c in CONTEXT_COLS if c in df.columns})
    for c in feat_cols:
        if c not in df.columns:
            df[c] = np.nan
        df[c] = pd.to_numeric(df[c], errors="coerce")

    df = df.sort_values(["date", "symbol"]).reset_index(drop=True)
    pq_path = p.with_suffix(".parquet")
    df.to_parquet(pq_path, index=False)
    return df, feat_cols


def build_labels(df: pd.DataFrame, horizon_days: int = 5, stress_threshold: float = -0.03) -> pd.DataFrame:
    """Compute forward PClosing returns, cross-sectional rank target, and stress flag.

    Rows whose forward window (t, t+h] crosses an unexplained corporate-action
    gap (gap_flag == 1) or lacks a valid close/entry bar are marked label_valid=False.
    """
    out = df.sort_values(["symbol", "date"]).copy()
    g = out.groupby("symbol", sort=False)

    # Forward close strictly on PClosing (VWAP) after horizon_days sessions of the symbol.
    fwd_close = g["close"].shift(-horizon_days)
    raw_ret = (fwd_close - out["close"]) / out["close"].where(out["close"] > 0)

    # Any unexplained corporate-action jump inside (t, t+h] invalidates the label.
    if "gap_flag" in out.columns:
        gap_sum = np.zeros(len(out), dtype=np.float64)
        for k in range(1, horizon_days + 1):
            gap_sum += g["gap_flag"].shift(-k).fillna(1.0).to_numpy()
        no_gap = gap_sum == 0
    else:
        no_gap = np.ones(len(out), dtype=bool)

    # Also ensure entry bar (t+1) exists and is not upper-locked for realism tracking.
    if "is_upper_locked" in out.columns:
        out["next_upper_locked"] = g["is_upper_locked"].shift(-1).fillna(0).astype(int)
    else:
        out["next_upper_locked"] = 0

    valid = (
        raw_ret.notna()
        & np.isfinite(raw_ret.to_numpy())
        & (raw_ret.abs() < 0.80)  # sanity guard against unrecorded reverse splits
        & no_gap
    )
    out[f"y_ret_{horizon_days}d"] = raw_ret.where(valid)

    # Equal-weight universe forward return per date (computed strictly over valid symbols).
    ew_fwd = out.groupby("date")[f"y_ret_{horizon_days}d"].transform("mean")
    out[f"y_ew_ret_{horizon_days}d"] = ew_fwd
    out[f"y_excess_{horizon_days}d"] = out[f"y_ret_{horizon_days}d"] - ew_fwd

    # Daily cross-sectional percentile rank in [0, 1] for Path B ranking target.
    out[f"y_rank_{horizon_days}d"] = (
        out.groupby("date")[f"y_excess_{horizon_days}d"].rank(pct=True, method="average")
    )
    out[f"y_stress_{horizon_days}d"] = (ew_fwd < stress_threshold).astype(float)
    out.loc[ew_fwd.isna(), f"y_stress_{horizon_days}d"] = np.nan
    out["label_valid"] = valid & out[f"y_rank_{horizon_days}d"].notna()

    return out.sort_values(["date", "symbol"]).reset_index(drop=True)


def build_market_daily(df: pd.DataFrame, horizon_days: int = 5, stress_threshold: float = -0.03) -> pd.DataFrame:
    """Aggregate stock cross-section into one daily row for Path A regime modeling."""
    agg = df.groupby("date", as_index=False).agg(
        ew_ret_1d=("ew_ret_1d", "first") if "ew_ret_1d" in df.columns else ("close", lambda s: np.nan),
        overall_ret_1d=("overall_ret_1d", "first") if "overall_ret_1d" in df.columns else ("close", lambda s: np.nan),
        ew_drawdown_ath_pct=("ew_drawdown_ath_pct", "first") if "ew_drawdown_ath_pct" in df.columns else ("close", lambda s: np.nan),
        overall_minus_ew_20d=("overall_minus_ew_20d", "first") if "overall_minus_ew_20d" in df.columns else ("close", lambda s: np.nan),
        pct_upper_locked=("is_upper_locked", "mean") if "is_upper_locked" in df.columns else ("close", lambda s: np.nan),
        pct_lower_locked=("is_lower_locked", "mean") if "is_lower_locked" in df.columns else ("close", lambda s: np.nan),
        mean_buyer_power=("buyer_power_ratio", "median") if "buyer_power_ratio" in df.columns else ("close", lambda s: np.nan),
        band_pct_at_t=("band_pct_at_t", "first") if "band_pct_at_t" in df.columns else ("close", lambda s: np.nan),
        y_ew_ret=(f"y_ew_ret_{horizon_days}d", "first"),
    )
    agg = agg.sort_values("date").reset_index(drop=True)
    # Fallback equal-weight 1d return from stock closes when index feed is missing.
    if agg["ew_ret_1d"].isna().all() and f"y_ret_1d" in df.columns:
        agg["ew_ret_1d"] = df.groupby("date")["y_ret_1d"].mean().reindex(agg["date"]).to_numpy()
    agg["ew_ret_5d"] = (1.0 + agg["ew_ret_1d"].fillna(0.0)).rolling(5, min_periods=3).apply(np.prod, raw=True) - 1.0
    agg["ew_vol_20d"] = agg["ew_ret_1d"].rolling(20, min_periods=10).std() * np.sqrt(252.0)
    agg["lock_imbalance"] = agg["pct_upper_locked"].fillna(0.0) - agg["pct_lower_locked"].fillna(0.0)
    agg["y_stress"] = np.where(agg["y_ew_ret"].notna(), (agg["y_ew_ret"] < stress_threshold).astype(float), np.nan)
    return agg


@dataclass(frozen=True)
class FoldSplit:
    window_index: int
    train_dates: list[str]
    test_dates: list[str]
    train_start: str
    train_end: str
    test_start: str
    test_end: str


def purged_walk_forward_splits(
    dates: list[str],
    train_days: int = 120,
    test_days: int = 20,
    step_days: int = 20,
    embargo_days: int = 5,
) -> list[FoldSplit]:
    """Chronological rolling splits with an embargo gap >= horizon_days.

    Aligns with internal/analysis/research/walkforward.go while eliminating
    overlapping-label leakage between train end and test start.
    """
    unique_dates = sorted(set(dates))
    splits: list[FoldSplit] = []
    idx = 0
    win = 0
    while idx + train_days + embargo_days + test_days <= len(unique_dates):
        win += 1
        tr = unique_dates[idx : idx + train_days]
        te_start = idx + train_days + embargo_days
        te = unique_dates[te_start : te_start + test_days]
        splits.append(
            FoldSplit(
                window_index=win,
                train_dates=tr,
                test_dates=te,
                train_start=tr[0],
                train_end=tr[-1],
                test_start=te[0],
                test_end=te[-1],
            )
        )
        idx += step_days
    return splits


class FoldScaler:
    """Fold-local winsorizer, median imputer, z-scorer, and missingness mask."""

    def __init__(self, low_q: float = 0.01, high_q: float = 0.99):
        self.low_q = low_q
        self.high_q = high_q
        self.lo: np.ndarray | None = None
        self.hi: np.ndarray | None = None
        self.median: np.ndarray | None = None
        self.mean: np.ndarray | None = None
        self.std: np.ndarray | None = None

    def fit(self, X: np.ndarray) -> "FoldScaler":
        X = np.asarray(X, dtype=np.float32)
        with np.errstate(all="ignore"):
            self.lo = np.nanquantile(X, self.low_q, axis=0)
            self.hi = np.nanquantile(X, self.high_q, axis=0)
            self.median = np.nanmedian(X, axis=0)
        self.lo = np.where(np.isfinite(self.lo), self.lo, 0.0)
        self.hi = np.where(np.isfinite(self.hi), self.hi, 0.0)
        self.median = np.where(np.isfinite(self.median), self.median, 0.0)

        clipped = np.clip(np.where(np.isfinite(X), X, self.median), self.lo, self.hi)
        self.mean = clipped.mean(axis=0)
        self.std = clipped.std(axis=0)
        self.std = np.where(self.std > 1e-6, self.std, 1.0)
        return self

    def transform(self, X: np.ndarray, include_mask: bool = True) -> np.ndarray:
        assert self.lo is not None and self.hi is not None and self.median is not None
        assert self.mean is not None and self.std is not None
        X = np.asarray(X, dtype=np.float32)
        missing = ~np.isfinite(X)
        filled = np.where(missing, self.median, X)
        clipped = np.clip(filled, self.lo, self.hi)
        norm = ((clipped - self.mean) / self.std).astype(np.float32)
        norm = np.clip(norm, -8.0, 8.0)
        if not include_mask:
            return norm
        return np.concatenate([norm, missing.astype(np.float32)], axis=1)

    def to_dict(self) -> dict:
        return {
            "low_q": self.low_q,
            "high_q": self.high_q,
            "lo": self.lo.tolist(),
            "hi": self.hi.tolist(),
            "median": self.median.tolist(),
            "mean": self.mean.tolist(),
            "std": self.std.tolist(),
        }


def spearman_ic(pred: np.ndarray, target: np.ndarray) -> float:
    """Exact average-tie Spearman rank correlation without scipy."""
    mask = np.isfinite(pred) & np.isfinite(target)
    if mask.sum() < 5:
        return float("nan")
    p_rank = pd.Series(pred[mask]).rank(method="average").to_numpy(dtype=np.float64)
    t_rank = pd.Series(target[mask]).rank(method="average").to_numpy(dtype=np.float64)
    p_c = p_rank - p_rank.mean()
    t_c = t_rank - t_rank.mean()
    denom = np.sqrt((p_c * p_c).sum() * (t_c * t_c).sum())
    if denom <= 1e-12:
        return float("nan")
    return float((p_c * t_c).sum() / denom)
