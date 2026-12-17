import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import { WarningsBanner } from './WarningsBanner';
import { MacroView } from './MacroView';
import { IdeaMinerView } from './IdeaMinerView';
import { GoldenView } from './GoldenView';
import App from '../App';

describe('WarningsBanner', () => {
  it('renders nothing when warnings are empty or null', () => {
    expect(renderToStaticMarkup(<WarningsBanner warnings={[]} />)).toBe('');
    expect(renderToStaticMarkup(<WarningsBanner warnings={null} />)).toBe('');
  });

  it('renders warning badges and severity classes accurately', () => {
    const html = renderToStaticMarkup(
      <WarningsBanner
        warnings={[
          { code: 'PARTIAL_LIVE_FALLBACK', message: 'فید پشتیبان فعال است', severity: 'info' },
          { code: 'DEMO_STATIC_DATA', message: 'داده نمونه آفلاین', severity: 'warning' },
        ]}
      />
    );
    expect(html).toContain('PARTIAL_LIVE_FALLBACK');
    expect(html).toContain('severity-info');
    expect(html).toContain('DEMO_STATIC_DATA');
    expect(html).toContain('severity-warning');
  });
});

describe('Core Views SSR render sanity', () => {
  it('renders MacroView in RTL with macro categories', () => {
    const html = renderToStaticMarkup(<MacroView />);
    expect(html).toContain('dir="rtl"');
    expect(html).toContain('شاخص‌های کلان اقتصادی');
    expect(html).toContain('ارز و دلار');
    expect(html).toContain('نفت و انرژی');
  });

  it('renders IdeaMinerView in RTL with anti-injection banner', () => {
    const html = renderToStaticMarkup(<IdeaMinerView />);
    expect(html).toContain('dir="rtl"');
    expect(html).toContain('Idea Miner');
    expect(html).toContain('سپر ضد تزریق پرامپت فعال');
  });

  it('renders GoldenView with screener filters, 7-factor toggle, and sub-tabs', () => {
    const html = renderToStaticMarkup(<GoldenView />);
    expect(html).toContain('موتور گزینش طلایی (Golden Selector)');
    expect(html).toContain('غربالگری و رتبه‌بندی ۷ عاملی');
    expect(html).toContain('حذف عرضه آبشاری حقوقی در سقف');
    expect(html).toContain('تنظیم وزن‌های ۷ عامل');
    expect(html).toContain('بک‌تست و بهینه‌سازی پارامترها');
  });

  it('renders App shell with header and primary navigation categories', () => {
    const html = renderToStaticMarkup(<App />);
    expect(html).toContain('IranMarketMCP ExpertApp');
    expect(html).toContain('app-header');
    expect(html).toContain('app-footer');
  });
});
