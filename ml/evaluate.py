"""TSE-constrained out-of-sample evaluation matching backtest/engine.go fees."""

from __future__ import annotations

import numpy as np
import pandas as pd

from dataset import spearman_ic

# Mirrors internal/analysis/backtest/types.go DefaultFeeModel().
BUY_FEE_RATE = 0.003712   # 0.3712% buy commission
SELL_FEE_RATE = 0.008800  # 0.8800% sell commission + 0.5% flat sale tax
SLIPPAGE_RATE = 0.001000  # 0.1000% per side (applied on buy and sell in engine.go)


def apply_tse_round_trip_cost(gross_ret: float | np.ndarray) -> float | np.ndarray:
    """Exact multiplicative round-trip cost matching internal/analysis/backtest/engine.go."""
    return ((1.0 + gross_ret) * (1.0 - SLIPPAGE_RATE) * (1.0 - SELL_FEE_RATE)) / (
        (1.0 + SLIPPAGE_RATE) * (1.0 + BUY_FEE_RATE)
    ) - 1.0


def evaluate_predictions(
    df: pd.DataFrame,
    score_col: str,
    horizon_days: int = 5,
    enforce_limit_locks: bool = True,
    min_trade_value: float = 0.0,
) -> dict:
    """Evaluate cross-sectional ranking predictions across trading dates."""
    ret_col = f"y_ret_{horizon_days}d"
    sub = df[df["label_valid"] & df[score_col].notna()].copy()
    if min_trade_value > 0 and "value" in sub.columns:
        sub = sub[sub["value"] >= min_trade_value]

    ics: list[float] = []
    top_gross: list[float] = []
    bot_gross: list[float] = []
    ew_list: list[float] = []
    skipped_locked = 0

    for _, grp in sub.groupby("date", sort=True):
        if len(grp) < 10:
            continue
        ic = spearman_ic(grp[score_col].to_numpy(), grp[ret_col].to_numpy())
        if np.isfinite(ic):
            ics.append(ic)

        if enforce_limit_locks and "next_upper_locked" in grp.columns:
            tradable = grp[grp["next_upper_locked"] == 0]
            skipped_locked += int((grp["next_upper_locked"] == 1).sum())
        else:
            tradable = grp

        if len(tradable) < 5:
            continue
        n_dec = max(1, len(tradable) // 10)
        ordered = tradable.sort_values(score_col, ascending=False)
        top_gross.append(float(ordered.head(n_dec)[ret_col].mean()))
        bot_gross.append(float(ordered.tail(n_dec)[ret_col].mean()))
        ew_list.append(float(grp[ret_col].mean()))

    if not ics or not top_gross:
        return {
            "days_evaluated": 0,
            "mean_spearman_ic": float("nan"),
            "std_spearman_ic": float("nan"),
            "ic_ir": float("nan"),
            "positive_ic_ratio": float("nan"),
            "top_decile_gross_pct": float("nan"),
            "top_decile_net_pct": float("nan"),
            "bottom_decile_gross_pct": float("nan"),
            "long_short_spread_pct": float("nan"),
            "ew_benchmark_pct": float("nan"),
            "excess_over_ew_gross_pct": float("nan"),
            "excess_over_ew_net_pct": float("nan"),
            "skipped_upper_locked": skipped_locked,
        }

    ic_arr = np.asarray(ics, dtype=np.float64)
    tg = float(np.mean(top_gross))
    bg = float(np.mean(bot_gross))
    ew = float(np.mean(ew_list))
    tn = float(np.mean(apply_tse_round_trip_cost(np.asarray(top_gross, dtype=np.float64))))
    ic_std = float(ic_arr.std(ddof=1)) if len(ic_arr) > 1 else 0.0

    return {
        "days_evaluated": int(len(ic_arr)),
        "mean_spearman_ic": round(float(ic_arr.mean()), 5),
        "std_spearman_ic": round(ic_std, 5),
        "ic_ir": round(float(ic_arr.mean() / ic_std), 4) if ic_std > 1e-9 else 0.0,
        "positive_ic_ratio": round(float((ic_arr > 0).mean()), 4),
        "top_decile_gross_pct": round(tg * 100.0, 4),
        "top_decile_net_pct": round(tn * 100.0, 4),
        "bottom_decile_gross_pct": round(bg * 100.0, 4),
        "long_short_spread_pct": round((tg - bg) * 100.0, 4),
        "ew_benchmark_pct": round(ew * 100.0, 4),
        "excess_over_ew_gross_pct": round((tg - ew) * 100.0, 4),
        "excess_over_ew_net_pct": round((tn - ew) * 100.0, 4),
        "skipped_upper_locked": skipped_locked,
    }


def check_roadmap_gate(summary: dict, n_windows: int, random_summary: dict | None = None) -> dict:
    """Phase 4 promotion gate from ml_model_roadmap.md."""
    mean_ic = summary.get("mean_spearman_ic", float("nan"))
    pos_ratio = summary.get("positive_ic_ratio", float("nan"))
    excess_gross = summary.get("excess_over_ew_gross_pct", float("nan"))
    rand_top = random_summary.get("top_decile_net_pct", float("-inf")) if random_summary else float("-inf")
    beats_rand = summary.get("top_decile_net_pct", float("-inf")) > rand_top

    checks = {
        "min_6_windows": n_windows >= 6,
        "mean_ic_gt_0.02": bool(np.isfinite(mean_ic) and mean_ic > 0.02),
        "positive_excess_over_ew": bool(np.isfinite(excess_gross) and excess_gross > 0.0),
        "beats_random_control_net": bool(beats_rand),
        "positive_ic_majority": bool(np.isfinite(pos_ratio) and pos_ratio > 0.50),
    }
    return {"passed": all(checks.values()), "checks": checks}
