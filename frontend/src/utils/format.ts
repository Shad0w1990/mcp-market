// Unified formatting functions following strict IranMarketMCP data quality rules:
// - null/undefined is NEVER converted to 0 or "" and is always rendered as " — "
// - Real 0 is rendered as "0" (never masked as null)
// - ins_code is strictly treated as a 17-digit string (never cast to float/number)

export interface FormatMetricOptions {
  decimals?: number;
  unit?: string;
  showSign?: boolean;
}

/**
 * Formats numeric metrics safely according to Universal Envelope specifications.
 */
export function formatMetric(
  val: number | null | undefined,
  options: FormatMetricOptions = {}
): string {
  if (val === null || val === undefined) {
    return ' — ';
  }

  if (typeof val !== 'number' || !Number.isFinite(val)) {
    return ' — ';
  }

  const { decimals, unit, showSign = false } = options;

  let formattedNumber: string;
  if (typeof decimals === 'number' && decimals >= 0) {
    const fixed = Math.abs(val).toFixed(decimals);
    const parts = fixed.split('.');
    parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    formattedNumber = parts.join('.');
  } else {
    // Default formatting: separate thousands, keep natural decimals up to 2
    const rounded = Math.round(Math.abs(val) * 100) / 100;
    const parts = rounded.toString().split('.');
    parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    formattedNumber = parts.join('.');
  }

  let sign = '';
  if (val < 0) {
    sign = '-';
  } else if (val > 0 && showSign) {
    sign = '+';
  }

  const result = `${sign}${formattedNumber}`;
  return unit ? `${result} ${unit}` : result;
}

/**
 * Formats instrument code ensuring it remains an unmutated 17-digit string.
 */
export function formatInsCode(insCode: string | null | undefined): string {
  if (!insCode || typeof insCode !== 'string' || insCode.trim() === '') {
    return ' — ';
  }
  return insCode.trim();
}

/**
 * Formats percentage changes with color hint and sign.
 */
export function formatPercent(val: number | null | undefined, decimals = 2): string {
  return formatMetric(val, { decimals, unit: '%', showSign: true });
}
