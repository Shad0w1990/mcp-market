import React, { useEffect, useState } from 'react';
import { fetchFeatures } from '../services/wailsBridge';
import { FeatureDef } from '../types/envelope';

export const FeatureLibrary: React.FC = () => {
  const [features, setFeatures] = useState<FeatureDef[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedCategory, setSelectedCategory] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState('');

  const loadFeatures = async () => {
    setLoading(true);
    try {
      const res = await fetchFeatures();
      if (res.data) {
        setFeatures(res.data);
      }
    } catch (e) {
      console.error('Failed to load features:', e);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadFeatures();
  }, []);

  const categories = [
    { key: 'all', label: 'همه ویژگی‌ها' },
    { key: 'trend', label: 'روند (Trend)' },
    { key: 'momentum', label: 'تکانه (Momentum)' },
    { key: 'volatility', label: 'نوسان (Volatility)' },
    { key: 'volume', label: 'حجم (Volume)' },
    { key: 'money_flow', label: 'جریان پول (Money Flow)' },
    { key: 'fundamental', label: 'بنیادی (Fundamental)' },
    { key: 'statistical', label: 'آماری (Statistical)' },
    { key: 'orderbook', label: 'مظنه‌ها (OrderBook)' },
  ];

  const filtered = features.filter((f) => {
    const matchesCat = selectedCategory === 'all' || f.category === selectedCategory;
    const matchesQuery =
      searchQuery === '' ||
      f.id.toLowerCase().includes(searchQuery.toLowerCase()) ||
      f.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      f.description.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCat && matchesQuery;
  });

  return (
    <div className="card">
      <div className="card-header">
        <div>
          <h2 className="card-title">📚 کتابخانه ویژگی‌ها (Feature Library - P5)</h2>
          <p className="card-description">
            مجموعه ویژگی‌های قطعی، فنی، آماری و بنیادی با مدیریت صریح Warm-up و Point-in-Time
          </p>
        </div>
        <button className="btn btn-outline" onClick={loadFeatures} disabled={loading}>
          {loading ? 'در حال بارگذاری...' : '🔄 به‌روزرسانی'}
        </button>
      </div>

      {/* Filter Tabs & Search */}
      <div style={{ display: 'flex', gap: '1rem', flexWrap: 'wrap', marginBottom: '1.25rem', alignItems: 'center' }}>
        <input
          type="text"
          className="search-input"
          style={{ maxWidth: '300px' }}
          placeholder="جستجو در شناسه، عنوان یا توضیحات..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
        />
        <div style={{ display: 'flex', gap: '0.4rem', flexWrap: 'wrap' }}>
          {categories.map((c) => (
            <button
              key={c.key}
              className={`badge ${selectedCategory === c.key ? 'badge-info' : 'badge-outline'}`}
              style={{ cursor: 'pointer', border: '1px solid var(--border-color)', padding: '0.4rem 0.75rem' }}
              onClick={() => setSelectedCategory(c.key)}
            >
              {c.label}
            </button>
          ))}
        </div>
      </div>

      {/* Features Grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: '1rem' }}>
        {filtered.map((f) => (
          <div
            key={f.id}
            style={{
              padding: '1rem',
              backgroundColor: 'var(--bg-elevated)',
              border: '1px solid var(--border-color)',
              borderRadius: '8px',
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'space-between',
            }}
          >
            <div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.5rem' }}>
                <span className="badge badge-info" style={{ fontFamily: 'monospace', fontWeight: 600 }}>
                  {f.id}
                </span>
                <span className="badge badge-outline">{f.category}</span>
              </div>
              <h4 style={{ margin: '0.25rem 0 0.5rem 0', color: 'var(--text-primary)', fontSize: '1rem' }}>{f.name}</h4>
              <p style={{ margin: 0, color: 'var(--text-secondary)', fontSize: '0.85rem', lineHeight: '1.4' }}>
                {f.description}
              </p>
            </div>

            <div
              style={{
                marginTop: '1rem',
                paddingTop: '0.75rem',
                borderTop: '1px solid var(--border-color)',
                display: 'flex',
                justifyContent: 'space-between',
                fontSize: '0.75rem',
                color: 'var(--text-secondary)',
              }}
            >
              <span>دوره گرما: {f.warmup_bars} بار</span>
              <span>واحد: {f.unit}</span>
              {f.forward_only && <span className="badge badge-warning">Forward-Only</span>}
            </div>
          </div>
        ))}
      </div>

      {filtered.length === 0 && !loading && (
        <div style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-secondary)' }}>
          هیچ ویژگی با فیلتر انتخاب‌شده مطابقت ندارد.
        </div>
      )}
    </div>
  );
};
