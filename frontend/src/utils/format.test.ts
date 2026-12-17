import { describe, it, expect } from 'vitest';
import { formatMetric, formatInsCode, formatPercent } from './format';

describe('formatMetric - Universal formatting rules', () => {
  it('formats null and undefined as " — " without converting to 0 or empty string', () => {
    expect(formatMetric(null)).toBe(' — ');
    expect(formatMetric(undefined)).toBe(' — ');
    expect(formatMetric(NaN)).toBe(' — ');
    expect(formatMetric(Infinity)).toBe(' — ');
    expect(formatMetric(-Infinity)).toBe(' — ');
  });

  it('preserves real zero as "0" and never masks it as null or " — "', () => {
    expect(formatMetric(0)).toBe('0');
    expect(formatMetric(-0)).toBe('0');
    expect(formatMetric(0, { decimals: 2 })).toBe('0.00');
    expect(formatMetric(0, { unit: 'ریال' })).toBe('0 ریال');
    expect(formatMetric(0, { showSign: true })).toBe('0');
  });

  it('supports explicit showSign and zero decimals rounding', () => {
    expect(formatMetric(1500, { showSign: true })).toBe('+1,500');
    expect(formatMetric(-1500, { showSign: true })).toBe('-1,500');
    expect(formatMetric(1234.56, { decimals: 0 })).toBe('1,235');
  });

  it('formats large numbers with thousands separators and optional decimals', () => {
    expect(formatMetric(1234567890)).toBe('1,234,567,890');
    expect(formatMetric(35038504504210, { unit: 'IRR' })).toBe('35,038,504,504,210 IRR');
    expect(formatMetric(4180.5, { decimals: 2 })).toBe('4,180.50');
    expect(formatMetric(-179330921)).toBe('-179,330,921');
  });

  it('formats percentage with sign and symbol', () => {
    expect(formatPercent(2.93)).toBe('+2.93 %');
    expect(formatPercent(-1.45)).toBe('-1.45 %');
    expect(formatPercent(0)).toBe('0.00 %');
    expect(formatPercent(null)).toBe(' — ');
  });
});

describe('formatInsCode - 17-digit safety', () => {
  it('strictly preserves 17-digit string without numeric parsing or float precision loss', () => {
    const rawInsCode = '46348559193224090';
    const formatted = formatInsCode(rawInsCode);
    expect(formatted).toBe('46348559193224090');
    expect(typeof formatted).toBe('string');
    expect(formatted.length).toBe(17);
  });

  it('returns " — " for empty or invalid ins_code', () => {
    expect(formatInsCode('')).toBe(' — ');
    expect(formatInsCode('   ')).toBe(' — ');
    expect(formatInsCode(null)).toBe(' — ');
    expect(formatInsCode(undefined)).toBe(' — ');
  });
});
