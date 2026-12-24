"""Purged walk-forward trainer for Path B (cross-sectional ranker) and Path A (regime stress).

Model zoo: ridge baseline, TinyRankMLP (PyTorch/CUDA), HistGradientBoosting and
RandomForest (scikit-learn), plus a rank-average blend. Hyperparameters are
chosen on an inner chronological validation window with embargo, never on the
out-of-sample test fold. All outputs are descriptive/probabilistic research
artifacts, never trade signals.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import pickle
import random
import warnings
from pathlib import Path

import numpy as np
import pandas as pd
import torch
import torch.nn as nn

from dataset import (
    FoldScaler,
    build_labels,
    build_market_daily,
    load_dataset,
    purged_walk_forward_splits,
    spearman_ic,
)
from evaluate import check_roadmap_gate, evaluate_predictions

try:  # Optional tree models; the pipeline still runs without scikit-learn.
    from sklearn.ensemble import HistGradientBoostingRegressor, RandomForestRegressor
    from sklearn.linear_model import LogisticRegression
    from sklearn.inspection import permutation_importance

    HAS_SKLEARN = True
except ImportError:  # pragma: no cover - dependency guard
    HAS_SKLEARN = False

# Mirrors internal/analysis/screener/presets.go builtin_multifactor_descriptive.
MULTIFACTOR_WEIGHTS = {
    "ma_cross_20_50": 1.2,
    "rsi_14": 0.8,
    "macd_hist": 1.2,
    "ppo_12_26": 1.2,  # normalized MACD proxy when macd_hist is absent
    "mfi_14": 1.2,
    "close_to_vwap20_pct": 1.0,
    "buyer_power_ratio": 1.2,
}

MARKET_FEATURES = [
    "ew_ret_1d",
    "ew_ret_5d",
    "ew_vol_20d",
    "ew_drawdown_ath_pct",
    "overall_minus_ew_20d",
    "lock_imbalance",
    "mean_buyer_power",
    "band_pct_at_t",
]

DISCLAIMER = (
    "Research-only probabilistic ranking output; no buy/sell/hold advice, "
    "stop-loss/take-profit orders, or automated execution."
)

# Small, deterministic grid from ml_model_roadmap.md §3.1. Selection happens on
# an inner chronological validation slice (with embargo) of each train window.
HGB_GRID: list[dict] = [
    {"max_leaf_nodes": 7, "learning_rate": 0.04, "l2_regularization": 2.0, "min_samples_leaf": 60},
    {"max_leaf_nodes": 15, "learning_rate": 0.05, "l2_regularization": 2.0, "min_samples_leaf": 50},
    {"max_leaf_nodes": 31, "learning_rate": 0.05, "l2_regularization": 5.0, "min_samples_leaf": 80},
]


def inner_validation_dates(dates: np.ndarray, embargo_days: int, val_fraction: float = 0.20) -> tuple[list, list]:
    """Chronological inner train/validation split with an embargo gap >= horizon."""
    unique_d = sorted(set(dates.tolist()))
    if len(unique_d) < 3 * embargo_days + 10:
        return unique_d, []
    cut = max(1, int(len(unique_d) * (1.0 - val_fraction)))
    val_start = min(len(unique_d) - 1, cut)
    tr_end = max(0, val_start - embargo_days - 1)
    return unique_d[: tr_end + 1], unique_d[val_start:]


def daily_ic(pred: np.ndarray, target: np.ndarray, dates: np.ndarray) -> float:
    ics = []
    for dt in np.unique(dates):
        m = dates == dt
        ic = spearman_ic(pred[m], target[m])
        if np.isfinite(ic):
            ics.append(ic)
    return float(np.mean(ics)) if ics else 0.0


def fit_predict_hgb(
    X_tr: np.ndarray,
    y_tr: np.ndarray,
    d_tr: np.ndarray,
    X_te: np.ndarray,
    embargo_days: int = 5,
    seed: int = 42,
    grid: list[dict] | None = None,
) -> tuple[np.ndarray, object | None, dict, float]:
    """HistGradientBoosting ranker with NaN-native inputs and inner-validated params."""
    if not HAS_SKLEARN:
        return np.full(len(X_te), np.nan), None, {}, 0.0

    grid = grid or HGB_GRID
    tr_dates, va_dates = inner_validation_dates(d_tr, embargo_days)
    has_val = len(va_dates) > 0
    if has_val:
        m_tr = np.isin(d_tr, tr_dates)
        m_va = np.isin(d_tr, va_dates)
        has_val = bool(m_tr.sum() >= 200 and m_va.sum() >= 40)

    best = (None, -2.0, grid[0])
    for params in grid:
        model = HistGradientBoostingRegressor(
            loss="squared_error",
            max_iter=200,
            early_stopping=False,  # no random row split: labels overlap in time
            random_state=seed,
            **params,
        )
        if has_val:
            model.fit(X_tr[m_tr], y_tr[m_tr])
            ic = daily_ic(model.predict(X_tr[m_va]), y_tr[m_va], d_tr[m_va])
        else:
            model.fit(X_tr, y_tr)
            ic = 0.0
        if ic > best[1]:
            best = (model, ic, params)

    _, inner_ic, best_params = best
    # Params were picked on the inner window; refit them on the whole train window.
    final_model = HistGradientBoostingRegressor(
        loss="squared_error",
        max_iter=200,
        early_stopping=False,
        random_state=seed,
        **best_params,
    )
    final_model.fit(X_tr, y_tr)
    return final_model.predict(X_te).astype(np.float64), final_model, best_params, float(inner_ic)


def fit_predict_rf(
    X_tr: np.ndarray,
    y_tr: np.ndarray,
    X_te: np.ndarray,
    seed: int = 42,
    n_estimators: int = 150,
    max_depth: int = 6,
) -> tuple[np.ndarray, object | None]:
    """RandomForest sanity-check model on fold-scaled (imputed) features."""
    if not HAS_SKLEARN:
        return np.full(len(X_te), np.nan), None
    model = RandomForestRegressor(
        n_estimators=n_estimators,
        max_depth=max_depth,
        min_samples_leaf=25,
        max_features=0.5,
        max_samples=0.8,
        n_jobs=-1,
        random_state=seed,
    )
    model.fit(X_tr, y_tr)
    return model.predict(X_te).astype(np.float64), model


def blend_ranks(df: pd.DataFrame, cols: list[str], weights: list[float] | None = None) -> np.ndarray:
    """Per-date percentile-rank average, so scale differences between models vanish."""
    usable = [c for c in cols if c in df.columns and df[c].notna().any()]
    if not usable:
        return np.full(len(df), np.nan)
    w = np.asarray(weights if weights and len(weights) == len(usable) else [1.0] * len(usable))
    acc = np.zeros(len(df), dtype=np.float64)
    for col, wi in zip(usable, w):
        r = df.groupby("date")[col].rank(pct=True).to_numpy(dtype=np.float64)
        acc += wi * np.where(np.isfinite(r), r, 0.5)
    return acc / w.sum()


def top_feature_importance(
    model: object, X: np.ndarray, y: np.ndarray, features: list[str], seed: int = 42, max_rows: int = 4000
) -> list[dict]:
    """Permutation importance on a bounded sample (descriptive, not causal)."""
    if not HAS_SKLEARN or model is None or len(X) < 50:
        return []
    rng = np.random.default_rng(seed)
    idx = rng.choice(len(X), size=min(max_rows, len(X)), replace=False)
    try:
        res = permutation_importance(
            model, X[idx], y[idx], n_repeats=3, random_state=seed, scoring="r2", n_jobs=1
        )
    except Exception:  # pragma: no cover - model may not support it
        return []
    order = np.argsort(-np.abs(res.importances_mean))[:20]
    return [
        {"feature": features[i], "importance_mean": round(float(res.importances_mean[i]), 5)}
        for i in order
        if np.isfinite(res.importances_mean[i])
    ]


def _make_logistic():
    """Balanced logistic regression with regularisation across sklearn versions.

    sklearn 1.10 deprecated `C` in favour of `alpha` (= 1/C); older releases only
    accept `C`, so try the modern spelling first and fall back.
    """
    try:
        return LogisticRegression(class_weight="balanced", alpha=2.0, max_iter=2000)
    except TypeError:  # pragma: no cover - older scikit-learn
        return LogisticRegression(class_weight="balanced", C=0.5, max_iter=2000)


def platt_calibrate(p_val: np.ndarray, y_val: np.ndarray, p_test: np.ndarray) -> tuple[np.ndarray, dict]:
    """Fit a 2-parameter sigmoid on held-out probabilities (Brier/logloss calibration).

    The calibrated mapping is kept only when it actually lowers validation logloss;
    otherwise the raw probability is returned unchanged.
    """
    if len(p_val) < 20 or len(np.unique(y_val)) < 2:
        return p_test, {"status": "skipped", "reason": "insufficient inner validation rows"}

    def _sigmoid(z: np.ndarray) -> np.ndarray:
        return 1.0 / (1.0 + np.exp(-z))

    def _logit(p: np.ndarray) -> np.ndarray:
        p = np.clip(p, 1e-6, 1 - 1e-6)
        return np.log(p / (1 - p))

    def _nll(params: np.ndarray, p: np.ndarray) -> float:
        a, b = params
        q = np.clip(_sigmoid(a * _logit(p) + b), 1e-6, 1 - 1e-6)
        return float(-np.mean(y_val * np.log(q) + (1 - y_val) * np.log(1 - q)))

    from scipy.optimize import minimize

    raw_nll = _nll(np.array([1.0, 0.0]), p_val)
    res = minimize(
        lambda w: _nll(w, p_val),
        x0=np.array([1.0, 0.0]),
        method="L-BFGS-B",
        bounds=[(0.05, 5.0), (-6.0, 6.0)],
    )
    a, b = (float(res.x[0]), float(res.x[1]))
    cal_nll = _nll(np.array([a, b]), p_val)
    if not res.success or cal_nll >= raw_nll:
        return p_test, {
            "status": "kept_identity",
            "reason": "calibration did not improve validation logloss",
            "raw_logloss": round(raw_nll, 5),
        }
    return _sigmoid(a * _logit(p_test) + b), {
        "status": "ok",
        "slope": round(a, 4),
        "intercept": round(b, 4),
        "raw_logloss": round(raw_nll, 5),
        "calibrated_logloss": round(cal_nll, 5),
    }


def seed_everything(seed: int = 42) -> None:
    random.seed(seed)
    np.random.seed(seed)
    torch.manual_seed(seed)
    if torch.cuda.is_available():
        torch.cuda.manual_seed_all(seed)


def compute_sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


class TinyRankMLP(nn.Module):
    """Lightweight regularized MLP (~4K params) from ml_model_roadmap.md §3.1."""

    def __init__(self, in_dim: int):
        super().__init__()
        self.net = nn.Sequential(
            nn.Linear(in_dim, 64),
            nn.LayerNorm(64),
            nn.SiLU(),
            nn.Dropout(0.30),
            nn.Linear(64, 32),
            nn.LayerNorm(32),
            nn.SiLU(),
            nn.Dropout(0.20),
            nn.Linear(32, 1),
        )

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        return self.net(x).squeeze(-1)


def score_multifactor(df: pd.DataFrame) -> np.ndarray:
    """Compute winsorized cross-sectional baseline matching screener/presets.go."""
    used = []
    for k, w in MULTIFACTOR_WEIGHTS.items():
        if k == "ppo_12_26" and "macd_hist" in df.columns:
            continue
        if k in df.columns and df[k].notna().any():
            used.append((k, w))
    if not used:
        return np.zeros(len(df), dtype=np.float64)

    total_score = np.zeros(len(df), dtype=np.float64)
    total_weight = np.zeros(len(df), dtype=np.float64)
    for col, w in used:
        def _norm(s: pd.Series) -> pd.Series:
            valid = s.dropna()
            if len(valid) < 3:
                return pd.Series(np.nan, index=s.index)
            lo, hi = valid.quantile(0.05), valid.quantile(0.95)
            if hi <= lo + 1e-12:
                return pd.Series(0.5, index=s.index)
            return ((s.clip(lo, hi) - lo) / (hi - lo))

        z = df.groupby("date")[col].transform(_norm).to_numpy(dtype=np.float64)
        ok = np.isfinite(z)
        total_score[ok] += w * z[ok]
        total_weight[ok] += w
    return np.where(total_weight > 0, total_score / np.maximum(total_weight, 1e-9), np.nan)


def fit_predict_ridge(X_tr: np.ndarray, y_tr: np.ndarray, X_te: np.ndarray, alpha: float = 50.0) -> tuple[np.ndarray, np.ndarray]:
    """Closed-form Ridge regression baseline (zero extra dependencies)."""
    ones_tr = np.ones((len(X_tr), 1), dtype=np.float64)
    ones_te = np.ones((len(X_te), 1), dtype=np.float64)
    A = np.concatenate([ones_tr, X_tr.astype(np.float64)], axis=1)
    B = np.concatenate([ones_te, X_te.astype(np.float64)], axis=1)
    reg = np.eye(A.shape[1], dtype=np.float64) * alpha
    reg[0, 0] = 0.0  # do not penalize intercept
    w = np.linalg.solve(A.T @ A + reg, A.T @ y_tr.astype(np.float64))
    return B @ w, w


def fit_predict_mlp(
    X_tr: np.ndarray,
    y_tr: np.ndarray,
    d_tr: np.ndarray,
    X_te: np.ndarray,
    device: torch.device,
    epochs: int = 60,
    lr: float = 1e-3,
    weight_decay: float = 1e-2,
    embargo_days: int = 5,
    seed: int = 42,
) -> tuple[np.ndarray, TinyRankMLP, float, int]:
    """Train TinyRankMLP with inner chronological val split (with embargo) & early stopping on IC."""
    seed_everything(seed)
    unique_d = sorted(set(d_tr.tolist()))
    cut = max(1, int(len(unique_d) * 0.80))
    inner_tr_end = unique_d[max(0, cut - embargo_days - 1)]
    inner_va_start = unique_d[min(len(unique_d) - 1, cut)]

    is_tr = d_tr <= inner_tr_end
    is_va = d_tr >= inner_va_start
    if is_tr.sum() < 50 or is_va.sum() < 20:
        is_tr = np.ones(len(X_tr), dtype=bool)
        is_va = np.zeros(len(X_tr), dtype=bool)

    model = TinyRankMLP(X_tr.shape[1]).to(device)
    opt = torch.optim.AdamW(model.parameters(), lr=lr, weight_decay=weight_decay)
    sched = torch.optim.lr_scheduler.CosineAnnealingLR(opt, T_max=max(1, epochs))
    huber = nn.HuberLoss(delta=0.25)

    # Map each training date to its sample indices for leak-free same-date pairwise ranking.
    xt_np = X_tr[is_tr]
    yt_np = y_tr[is_tr].astype(np.float32)
    dt_np = d_tr[is_tr]
    date_groups = [torch.tensor(np.where(dt_np == dt)[0], dtype=torch.long, device=device) for dt in np.unique(dt_np)]

    xt = torch.from_numpy(xt_np).to(device)
    yt = torch.from_numpy(yt_np).to(device)
    xv = torch.from_numpy(X_tr[is_va]).to(device) if is_va.any() else None
    yv = y_tr[is_va] if is_va.any() else None
    dv = d_tr[is_va] if is_va.any() else None

    best_ic = -2.0
    best_state = {k: v.detach().cpu().clone() for k, v in model.state_dict().items()}
    best_epoch = epochs
    patience = 12
    stale = 0

    for epoch in range(epochs):
        model.train()
        order = list(range(len(date_groups)))
        random.shuffle(order)
        for gi in order:
            idx = date_groups[gi]
            if len(idx) < 4:
                continue
            xb, yb = xt[idx], yt[idx]
            pred = model(xb)
            loss = huber(pred, yb)
            # Same-date pairwise margin loss directly targets cross-sectional rank IC.
            perm_g = torch.randperm(len(xb), device=device)
            half = len(xb) // 2
            i1, i2 = perm_g[:half], perm_g[half : 2 * half]
            diff_y = yb[i1] - yb[i2]
            valid_pair = diff_y.abs() > 0.15
            if valid_pair.any():
                sign = torch.sign(diff_y[valid_pair])
                pair_loss = torch.relu(0.10 - sign * (pred[i1][valid_pair] - pred[i2][valid_pair])).mean()
                loss = loss + 0.35 * pair_loss
            opt.zero_grad(set_to_none=True)
            loss.backward()
            torch.nn.utils.clip_grad_norm_(model.parameters(), 2.0)
            opt.step()
        sched.step()

        if xv is not None and yv is not None and dv is not None:
            model.eval()
            with torch.no_grad():
                vp = model(xv).cpu().numpy()
            val_ics = []
            for dt in np.unique(dv):
                m = dv == dt
                ic = spearman_ic(vp[m], yv[m])
                if np.isfinite(ic):
                    val_ics.append(ic)
            mean_ic = float(np.mean(val_ics)) if val_ics else 0.0
            if mean_ic > best_ic + 1e-4:
                best_ic = mean_ic
                best_state = {k: v.detach().cpu().clone() for k, v in model.state_dict().items()}
                best_epoch = epoch + 1
                stale = 0
            else:
                stale += 1
                if stale >= patience:
                    break

    if xv is not None:
        model.load_state_dict(best_state)
    model.eval()
    with torch.no_grad():
        preds = model(torch.from_numpy(X_te).to(device)).cpu().numpy()
    return preds.astype(np.float64), model, best_ic, best_epoch


def train_regime_stress_classifier(mkt: pd.DataFrame, splits: list, out_dir: Path, embargo_days: int = 5) -> dict:
    """Path A: balanced logistic regression predicting P(ew_ret_h < -3%).

    Probabilities are Platt-calibrated on an inner chronological slice of each
    train window, so the reported Brier score is comparable to the base rate.
    """
    cols = [c for c in MARKET_FEATURES if c in mkt.columns and mkt[c].notna().sum() >= 20]
    if not cols or mkt["y_stress"].notna().sum() < 40:
        return {"status": "skipped", "reason": "insufficient market history rows"}
    if not HAS_SKLEARN:
        return {"status": "skipped", "reason": "scikit-learn not installed"}

    oof_rows = []
    calibration = []
    for sp in splits:
        tr = mkt[mkt["date"].isin(sp.train_dates) & mkt["y_stress"].notna()]
        te = mkt[mkt["date"].isin(sp.test_dates) & mkt["y_stress"].notna()]
        if len(tr) < 40 or len(te) < 3 or tr["y_stress"].nunique() < 2:
            continue

        tr_dates, va_dates = inner_validation_dates(tr["date"].to_numpy(), embargo_days, val_fraction=0.25)
        fit_rows = tr[tr["date"].isin(tr_dates)]
        va_rows = tr[tr["date"].isin(va_dates)]
        if len(fit_rows) < 30 or len(va_rows) < 10 or va_rows["y_stress"].nunique() < 2:
            fit_rows, va_rows = tr, tr.iloc[0:0]

        scaler = FoldScaler().fit(fit_rows[cols].to_numpy())
        X_fit = scaler.transform(fit_rows[cols].to_numpy(), include_mask=False)
        y_fit = fit_rows["y_stress"].to_numpy(dtype=np.float64)
        X_te = scaler.transform(te[cols].to_numpy(), include_mask=False)

        clf = _make_logistic()
        clf.fit(X_fit, y_fit)
        p_te = clf.predict_proba(X_te)[:, 1]

        if len(va_rows) >= 10:
            X_va = scaler.transform(va_rows[cols].to_numpy(), include_mask=False)
            p_va = clf.predict_proba(X_va)[:, 1]
            p_te, calib = platt_calibrate(p_va, va_rows["y_stress"].to_numpy(dtype=np.float64), p_te)
            calibration.append(calib)

        tmp = te[["date", "y_stress"]].copy()
        tmp["p_stress"] = p_te
        oof_rows.append(tmp)

    if not oof_rows:
        return {"status": "skipped", "reason": "no valid class-balanced folds"}
    oof = pd.concat(oof_rows, ignore_index=True)
    y = oof["y_stress"].to_numpy()
    p = np.clip(oof["p_stress"].to_numpy(), 1e-6, 1 - 1e-6)
    brier = float(np.mean((p - y) ** 2))
    base_rate = float(y.mean())
    base_brier = float(np.mean((base_rate - y) ** 2))
    return {
        "status": "ok",
        "features": cols,
        "days_evaluated": int(len(oof)),
        "stress_base_rate": round(base_rate, 4),
        "brier_score": round(brier, 4),
        "baseline_brier": round(base_brier, 4),
        "brier_skill_score": round(1.0 - brier / max(base_brier, 1e-9), 4),
        "platt_calibration": calibration,
    }


def fit_final_regime(mkt: pd.DataFrame, embargo_days: int = 5, val_fraction: float = 0.25) -> dict | None:
    """Fit the deployable Path A model: balanced LR + Platt calibration on a held-out tail."""
    if not HAS_SKLEARN:
        return None
    cols = [c for c in MARKET_FEATURES if c in mkt.columns and mkt[c].notna().sum() >= 20]
    data = mkt[mkt["y_stress"].notna()].sort_values("date").reset_index(drop=True)
    if not cols or len(data) < 60 or data["y_stress"].nunique() < 2:
        return None

    fit_dates, cal_dates = inner_validation_dates(data["date"].to_numpy(), embargo_days, val_fraction)
    fit_rows = data[data["date"].isin(fit_dates)]
    cal_rows = data[data["date"].isin(cal_dates)]
    if len(fit_rows) < 40 or fit_rows["y_stress"].nunique() < 2:
        return None

    scaler = FoldScaler().fit(fit_rows[cols].to_numpy())
    clf = _make_logistic()
    clf.fit(scaler.transform(fit_rows[cols].to_numpy(), include_mask=False), fit_rows["y_stress"].to_numpy())

    platt = {"a": 1.0, "b": 0.0}
    if len(cal_rows) >= 20 and cal_rows["y_stress"].nunique() > 1:
        p_cal = clf.predict_proba(scaler.transform(cal_rows[cols].to_numpy(), include_mask=False))[:, 1]
        _, info = platt_calibrate(p_cal, cal_rows["y_stress"].to_numpy(dtype=np.float64), p_cal)
        if info.get("status") == "ok":
            platt = {"a": info["slope"], "b": info["intercept"]}

    return {
        "cols": cols,
        "scaler": scaler,
        "clf": clf,
        "platt": platt,
        "fit_rows": int(len(fit_rows)),
        "calibration_rows": int(len(cal_rows)),
        "stress_base_rate": round(float(fit_rows["y_stress"].mean()), 4),
    }


def make_synthetic_smoke_dataset(seed: int = 42) -> tuple[pd.DataFrame, list[str]]:
    """Generate an explicitly SYNTHETIC panel solely to smoke-test pipeline math.

    Never used to claim real TSE model performance.
    """
    rng = np.random.default_rng(seed)
    n_days, n_syms = 240, 60
    dates = pd.bdate_range("2025-12-01", periods=n_days).strftime("%Y-%m-%d").tolist()
    feat_cols = [
        "rsi_14",
        "ppo_12_26",
        "mfi_14",
        "ma_cross_20_50",
        "close_to_vwap20_pct",
        "buyer_power_ratio",
        "censored_vol_60",
        "amihud_20",
        "limit_lock_count_20",
        "band_pct_at_t",
    ]
    rows = []
    prices = np.full(n_syms, 10000.0)
    # Plant a weak learnable signal so the smoke check verifies learning + ranking orientation.
    signal_prev = rng.normal(size=(n_syms,))
    for t_idx, dt in enumerate(dates):
        mkt_shock = rng.normal(0.0, 0.009)
        band = 0.03 if dt < "2026-12-22" else 0.05
        # Daily cross-sectional latent features.
        bp = np.exp(rng.normal(0.0, 0.35, size=n_syms))
        ma_x = rng.normal(0.0, 4.0, size=n_syms)
        rsi = np.clip(50.0 + 12.0 * rng.normal(size=n_syms), 10, 90)
        mfi = np.clip(50.0 + 15.0 * rng.normal(size=n_syms), 5, 95)
        ppo = rng.normal(0.0, 3.0, size=n_syms)
        vwap_d = rng.normal(0.0, 3.0, size=n_syms)
        cvol = np.abs(rng.normal(35.0, 12.0, size=n_syms))
        amihud = np.abs(rng.normal(1e-10, 5e-11, size=n_syms))
        locks = rng.integers(0, 6, size=n_syms).astype(float)

        # Latent true forward drift (nonlinear interaction on bp & ma_x & rsi).
        raw_sig = 0.012 * np.tanh(ma_x / 3.0) + 0.012 * np.tanh(np.log(bp) * 1.5) - 0.006 * ((rsi - 50.0) / 30.0)
        step_ret = np.clip(mkt_shock + signal_prev + rng.normal(0.0, 0.012, size=n_syms), -band, band)
        prev = prices.copy()
        prices = prev * (1.0 + step_ret)
        signal_prev = raw_sig

        # Randomly drop ~5% of features as NaN to test missingness handling.
        for s in range(n_syms):
            row = {
                "date": dt,
                "symbol": f"SYN{s:02d}",
                "ins_code": f"90000{s:02d}",
                "close": float(prices[s]),
                "yesterday_price": float(prev[s]),
                "volume": int(rng.integers(500_000, 5_000_000)),
                "value": float(prices[s] * rng.integers(500_000, 5_000_000)),
                "trades_count": int(rng.integers(100, 2000)),
                "band_pct_at_t": band,
                "is_upper_locked": int(step_ret[s] >= band - 0.002),
                "is_lower_locked": int(step_ret[s] <= -band + 0.002),
                "is_limit_locked": int(abs(step_ret[s]) >= band - 0.002),
                "gap_flag": 0,
                "has_client_type": 1,
                "ew_ret_1d": float(mkt_shock),
                "rsi_14": float(rsi[s]) if rng.random() > 0.05 else np.nan,
                "ppo_12_26": float(ppo[s]),
                "mfi_14": float(mfi[s]) if rng.random() > 0.05 else np.nan,
                "ma_cross_20_50": float(ma_x[s]),
                "close_to_vwap20_pct": float(vwap_d[s]),
                "buyer_power_ratio": float(bp[s]) if rng.random() > 0.05 else np.nan,
                "censored_vol_60": float(cvol[s]),
                "amihud_20": float(amihud[s]),
                "limit_lock_count_20": float(locks[s]),
            }
            rows.append(row)
    return pd.DataFrame(rows), feat_cols


def refit_final(
    df: pd.DataFrame,
    features: list[str],
    target_col: str,
    horizon: int,
    embargo: int,
    epochs: int,
    device: torch.device,
    seed: int = 42,
) -> dict:
    """Refit every candidate on the full labelled history for deployment inference."""
    full = df[df["label_valid"]].copy().sort_values(["date", "symbol"]).reset_index(drop=True)
    if full.empty:
        raise SystemExit("No labelled rows available for the final refit.")
    X_raw = full[features].to_numpy(dtype=np.float64)
    y = full[target_col].to_numpy(dtype=np.float64)
    d = full["date"].to_numpy()
    n_feat = len(features)

    scaler = FoldScaler().fit(X_raw)
    X = scaler.transform(X_raw, include_mask=True)
    Xn = X[:, :n_feat]

    _, mlp_model, mlp_ic, mlp_epochs = fit_predict_mlp(
        X, y, d, X[: min(50, len(X))], device=device, epochs=epochs, embargo_days=embargo, seed=seed
    )
    _, hgb_model, hgb_params, hgb_ic = fit_predict_hgb(X_raw, y, d, X_raw[: min(50, len(X_raw))], embargo_days=embargo, seed=seed)
    _, ridge_coef = fit_predict_ridge(Xn, y, Xn[: min(50, len(Xn))])

    return {
        "scaler": scaler,
        "mlp": mlp_model,
        "hgb": hgb_model,
        "ridge_coef": ridge_coef,
        "hgb_params": hgb_params,
        "X_raw": X_raw,
        "y": y,
        "train_start": str(full["date"].min()),
        "train_end": str(full["date"].max()),
        "inner_mlp_ic": round(float(mlp_ic), 5),
        "inner_mlp_epochs": mlp_epochs,
        "inner_hgb_ic": round(float(hgb_ic), 5),
        "rows": int(len(full)),
    }


def export_onnx(model: nn.Module, in_dim: int, path: Path) -> str:
    """Export the tiny MLP to ONNX for the single-binary (Go) inference path later."""
    try:
        was_training = model.training
        model_cpu = model.to("cpu").eval()
        dummy = torch.zeros(1, in_dim, dtype=torch.float32)
        with warnings.catch_warnings():
            warnings.simplefilter("ignore")
            torch.onnx.export(
                model_cpu,
                dummy,
                str(path),
                input_names=["features"],
                output_names=["score"],
                dynamic_axes={"features": {0: "batch"}, "score": {0: "batch"}},
                opset_version=17,
                dynamo=False,
            )
        if was_training:
            model_cpu.train()
        return "ok"
    except Exception as exc:  # pragma: no cover - exporter availability varies
        if path.exists():
            path.unlink()
        return f"failed: {type(exc).__name__}: {exc}"


def main() -> None:
    parser = argparse.ArgumentParser(description="Train Iran Market ML ranker with purged walk-forward validation.")
    parser.add_argument("--data", type=str, default="ml/data/features_daily.jsonl")
    parser.add_argument("--horizon", type=int, default=5)
    parser.add_argument("--train-days", type=int, default=120)
    parser.add_argument("--test-days", type=int, default=20)
    parser.add_argument("--step-days", type=int, default=20)
    parser.add_argument("--embargo", type=int, default=5)
    parser.add_argument("--epochs", type=int, default=60)
    parser.add_argument("--min-trade-value", type=float, default=0.0)
    parser.add_argument("--out", type=str, default="ml/artifacts")
    parser.add_argument("--no-rf", dest="rf", action="store_false", help="skip the RandomForest sanity-check model")
    parser.add_argument("--no-importance", dest="importance", action="store_false", help="skip permutation importance")
    parser.add_argument("--no-onnx", dest="onnx", action="store_false", help="skip ONNX export of the MLP")
    parser.add_argument("--smoke", action="store_true", help="Run on SYNTHETIC fixture data only to verify pipeline.")
    args = parser.parse_args()

    if args.embargo < args.horizon:
        raise SystemExit(f"embargo ({args.embargo}) must be >= horizon ({args.horizon}) to prevent label overlap leakage")

    seed_everything(42)
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    out_dir = Path(args.out)
    out_dir.mkdir(parents=True, exist_ok=True)

    if args.smoke:
        print("[MODE] SYNTHETIC SMOKE TEST (results are pipeline verification only, NOT real TSE metrics)")
        raw_df, feat_cols = make_synthetic_smoke_dataset()
        model_id = "tse_ranker_smoke_synthetic"
    else:
        raw_df, feat_cols = load_dataset(args.data)
        model_id = f"tse_ranker_h{args.horizon}_v1"

    df = build_labels(raw_df, horizon_days=args.horizon)
    target_col = f"y_rank_{args.horizon}d"

    # Drop features that are completely missing or constant across the dataset.
    usable_feats = [
        c for c in feat_cols
        if c in df.columns and df[c].notna().mean() >= 0.10 and df[c].nunique(dropna=True) > 1
    ]
    if not usable_feats:
        raise SystemExit("No usable features found after filtering empty/constant columns.")

    dates = sorted(df.loc[df["label_valid"], "date"].unique().tolist())
    splits = purged_walk_forward_splits(
        dates,
        train_days=args.train_days,
        test_days=args.test_days,
        step_days=args.step_days,
        embargo_days=args.embargo,
    )
    if not splits:
        raise SystemExit(
            f"Not enough trading dates ({len(dates)}) for train={args.train_days}, "
            f"embargo={args.embargo}, test={args.test_days}."
        )

    print(
        f"device={device} | rows={len(df)} | valid_rows={int(df['label_valid'].sum())} "
        f"| dates={len(dates)} | features={len(usable_feats)} | folds={len(splits)}"
    )

    # Fixed-seed random baseline + deterministic multifactor baseline.
    rng = np.random.default_rng(42)
    df["pred_random"] = rng.random(len(df))
    df["pred_multifactor"] = score_multifactor(df)

    oof_frames = []
    fold_reports = []
    fold_params = []

    for sp in splits:
        tr = df[df["date"].isin(sp.train_dates) & df["label_valid"]].copy()
        te = df[df["date"].isin(sp.test_dates) & df["label_valid"]].copy()
        if len(tr) < 100 or len(te) < 20:
            continue

        scaler = FoldScaler().fit(tr[usable_feats].to_numpy())
        X_tr = scaler.transform(tr[usable_feats].to_numpy(), include_mask=True)
        X_te = scaler.transform(te[usable_feats].to_numpy(), include_mask=True)
        X_tr_raw = tr[usable_feats].to_numpy(dtype=np.float64)
        X_te_raw = te[usable_feats].to_numpy(dtype=np.float64)
        n_feat = len(usable_feats)
        y_tr = tr[target_col].to_numpy(dtype=np.float64)
        d_tr = tr["date"].to_numpy()
        fold_seed = 42 + sp.window_index

        # Ridge baseline (on normalized values without extra mask noise for compactness).
        ridge_preds, _ = fit_predict_ridge(X_tr[:, :n_feat], y_tr, X_te[:, :n_feat])
        mlp_preds, mlp_model, val_ic, best_epoch = fit_predict_mlp(
            X_tr, y_tr, d_tr, X_te, device=device, epochs=args.epochs,
            embargo_days=args.embargo, seed=fold_seed,
        )
        hgb_preds, hgb_model, hgb_params, hgb_inner_ic = fit_predict_hgb(
            X_tr_raw, y_tr, d_tr, X_te_raw, embargo_days=args.embargo, seed=fold_seed,
        )
        if args.rf:
            rf_preds, _ = fit_predict_rf(X_tr[:, :n_feat], y_tr, X_te[:, :n_feat], seed=fold_seed)
        else:
            rf_preds = np.full(len(te), np.nan)

        te["pred_ridge"] = ridge_preds
        te["pred_mlp"] = mlp_preds
        te["pred_hgb"] = hgb_preds
        te["pred_rf"] = rf_preds
        te["pred_blend"] = blend_ranks(te, ["pred_mlp", "pred_hgb"], [1.0, 1.0])
        oof_frames.append(te)

        f_mlp = evaluate_predictions(te, "pred_mlp", args.horizon, min_trade_value=args.min_trade_value)
        f_ridge = evaluate_predictions(te, "pred_ridge", args.horizon, min_trade_value=args.min_trade_value)
        f_mf = evaluate_predictions(te, "pred_multifactor", args.horizon, min_trade_value=args.min_trade_value)
        f_hgb = evaluate_predictions(te, "pred_hgb", args.horizon, min_trade_value=args.min_trade_value)
        f_rf = evaluate_predictions(te, "pred_rf", args.horizon, min_trade_value=args.min_trade_value)
        f_bl = evaluate_predictions(te, "pred_blend", args.horizon, min_trade_value=args.min_trade_value)
        fold_reports.append(
            {
                "window": sp.window_index,
                "train_range": [sp.train_start, sp.train_end],
                "test_range": [sp.test_start, sp.test_end],
                "inner_val_ic": round(val_ic, 5),
                "mlp_best_epoch": best_epoch,
                "hgb_params": hgb_params,
                "hgb_inner_val_ic": round(hgb_inner_ic, 5),
                "mlp_ic": f_mlp["mean_spearman_ic"],
                "hgb_ic": f_hgb["mean_spearman_ic"],
                "rf_ic": f_rf["mean_spearman_ic"],
                "blend_ic": f_bl["mean_spearman_ic"],
                "ridge_ic": f_ridge["mean_spearman_ic"],
                "multifactor_ic": f_mf["mean_spearman_ic"],
            }
        )
        fold_params.append(hgb_params)
        print(
            f"fold {sp.window_index:02d} [{sp.test_start}..{sp.test_end}] "
            f"IC -> MF={f_mf['mean_spearman_ic']:+.4f} | Ridge={f_ridge['mean_spearman_ic']:+.4f} "
            f"| HGB={f_hgb['mean_spearman_ic']:+.4f} | RF={f_rf['mean_spearman_ic']:+.4f} "
            f"| TinyMLP={f_mlp['mean_spearman_ic']:+.4f} | Blend={f_bl['mean_spearman_ic']:+.4f}"
        )

    if not oof_frames:
        raise SystemExit("Zero valid walk-forward folds completed.")

    oof = pd.concat(oof_frames, ignore_index=True)
    model_cols = {
        "random_control": "pred_random",
        "builtin_multifactor": "pred_multifactor",
        "linear_ridge": "pred_ridge",
        "tiny_rank_mlp": "pred_mlp",
        "hgb_rank": "pred_hgb",
        "random_forest_rank": "pred_rf",
        "mlp_hgb_blend": "pred_blend",
    }
    summary = {
        name: evaluate_predictions(oof, col, args.horizon, min_trade_value=args.min_trade_value)
        for name, col in model_cols.items()
        if col in oof.columns and oof[col].notna().any()
    }
    gates = {
        name: check_roadmap_gate(metrics, len(fold_reports), summary["random_control"])
        for name, metrics in summary.items()
        if name != "random_control"
    }

    # Champion = best OOS mean IC among deployable models that pass the roadmap
    # gate, else best raw IC. RandomForest stays a sanity check only (heavy artifact).
    deployable = ["linear_ridge", "tiny_rank_mlp", "hgb_rank", "mlp_hgb_blend"]
    candidates = [n for n in deployable if n in summary]
    passing = [n for n in candidates if gates.get(n, {}).get("passed")]
    ranked = passing or candidates
    champion = max(ranked, key=lambda n: summary[n]["mean_spearman_ic"]) if ranked else "tiny_rank_mlp"

    # Path A: regime stress classifier on aggregated market rows.
    mkt_daily = build_market_daily(df, horizon_days=args.horizon)
    regime_report = train_regime_stress_classifier(mkt_daily, splits, out_dir, embargo_days=args.embargo)
    final_regime = fit_final_regime(mkt_daily, embargo_days=args.embargo)

    # Refit every candidate on the full labelled history for deployment inference.
    final_bundle = refit_final(
        df, usable_feats, target_col, horizon=args.horizon, embargo=args.embargo,
        epochs=args.epochs, device=device,
    )
    last_scaler = final_bundle["scaler"]
    last_mlp = final_bundle["mlp"]

    importance = (
        top_feature_importance(final_bundle["hgb"], final_bundle["X_raw"], final_bundle["y"], usable_feats)
        if args.importance and final_bundle["hgb"] is not None
        else []
    )

    # Save PyTorch weights + scaler + sealed manifest.json.
    weights_path = out_dir / f"{model_id}.pt"
    torch.save(
        {
            "state_dict": last_mlp.state_dict(),
            "in_dim": len(usable_feats) * 2,
            "features": usable_feats,
            "scaler": last_scaler.to_dict(),
            "horizon_days": args.horizon,
            "is_synthetic_smoke": bool(args.smoke),
        },
        weights_path,
    )

    bundle_path = out_dir / f"{model_id}.pkl"
    with bundle_path.open("wb") as fh:
        pickle.dump(
            {
                "framework": champion,
                "features": usable_feats,
                "scaler": last_scaler.to_dict(),
                "hgb": final_bundle["hgb"],
                "ridge_coef": final_bundle["ridge_coef"],
                "regime": final_regime,
                "horizon_days": args.horizon,
                "is_synthetic_smoke": bool(args.smoke),
            },
            fh,
        )

    onnx_path = out_dir / f"{model_id}.onnx"
    onnx_status = export_onnx(last_mlp, len(usable_feats) * 2, onnx_path) if args.onnx else "disabled"

    artifacts = {
        "pt": {"file": weights_path.name, "sha256": compute_sha256(weights_path)},
        "pkl": {"file": bundle_path.name, "sha256": compute_sha256(bundle_path)},
    }
    if onnx_path.exists():
        artifacts["onnx"] = {"file": onnx_path.name, "sha256": compute_sha256(onnx_path)}

    manifest = {
        "model_id": model_id,
        "task": "cross_sectional_rank",
        "framework": champion,
        "available_frameworks": sorted(summary.keys()),
        "horizon_days": args.horizon,
        "feature_schema_version": "1.0",
        "features": usable_feats,
        "includes_missingness_mask": True,
        "train_range": {"start": final_bundle["train_start"], "end": final_bundle["train_end"]},
        "embargo_days": args.embargo,
        "is_synthetic_smoke": bool(args.smoke),
        "cv_windows": len(fold_reports),
        "cv_summary": summary,
        "promotion_gates": gates,
        "champion_selection": {
            "model": champion,
            "rule": "highest OOS mean Spearman IC among roadmap-gate passers, else highest IC",
            "gate_passers": passing,
        },
        "hgb_params_last_fold": fold_params[-1] if fold_params else {},
        "top_permutation_importance": importance,
        "regime_stress_path_a": regime_report,
        "regime_model": {
            "status": "ok" if final_regime else "skipped",
            "features": (final_regime or {}).get("cols", []),
            "platt": (final_regime or {}).get("platt", {}),
            "fit_rows": (final_regime or {}).get("fit_rows", 0),
            "calibration_rows": (final_regime or {}).get("calibration_rows", 0),
        },
        "folds": fold_reports,
        "artifact_file": weights_path.name,
        "artifact_sha256": artifacts["pt"]["sha256"],
        "artifacts": artifacts,
        "onnx_export": onnx_status,
        "is_shadow_mode": True,
        "statutory_disclaimer": DISCLAIMER,
    }
    manifest_path = out_dir / f"{model_id}.manifest.json"
    manifest_path.write_text(json.dumps(manifest, indent=2, ensure_ascii=False), encoding="utf-8")

    print("\n=== OOS SUMMARY ===")
    for name, m in summary.items():
        print(
            f"{name:20s} | IC={m['mean_spearman_ic']:+.4f} (pos={m['positive_ic_ratio']:.2f}) "
            f"| TopGross={m['top_decile_gross_pct']:+.2f}% | TopNet={m['top_decile_net_pct']:+.2f}% "
            f"| Spread={m['long_short_spread_pct']:+.2f}% | EW={m['ew_benchmark_pct']:+.2f}% "
            f"| gate={'PASS' if gates.get(name, {}).get('passed') else 'fail'}"
        )
    print(f"Champion: {champion} (gate passers: {passing or 'none'})")
    print(f"Path A regime stress: {regime_report}")
    print(f"ONNX export: {onnx_status}")
    print(f"Saved artifact: {weights_path}")
    print(f"Saved bundle: {bundle_path}")
    print(f"Saved manifest: {manifest_path}")
    print(f"Artifact SHA-256: {manifest['artifact_sha256']}")

    if args.smoke:
        assert manifest["cv_windows"] >= 4, "expected >= 4 smoke windows"
        assert summary["tiny_rank_mlp"]["mean_spearman_ic"] > 0.05, (
            f"smoke MLP failed to learn planted synthetic signal: {summary['tiny_rank_mlp']}"
        )
        if "hgb_rank" in summary:
            assert summary["hgb_rank"]["mean_spearman_ic"] > 0.05, (
                f"smoke HGB failed to learn planted synthetic signal: {summary['hgb_rank']}"
            )
        assert onnx_path.exists() or not args.onnx, "ONNX artifact missing"
        print("SMOKE ASSERTIONS PASSED.")


if __name__ == "__main__":
    main()
