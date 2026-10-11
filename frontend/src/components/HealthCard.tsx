import React from 'react';
import { EnvelopeResponse, HealthData } from '../types/envelope';
import { formatMetric } from '../utils/format';

interface HealthCardProps {
  health: EnvelopeResponse<HealthData> | null;
  loading: boolean;
  onRefresh: () => void;
}

export const HealthCard: React.FC<HealthCardProps> = ({ health, loading, onRefresh }) => {
  const data = health?.data;

  return (
    <div className="card health-card">
      <div className="card-header">
        <div className="card-title">
          <span className="indicator-dot online"></span>
          <h3>وضعیت سرویس محلی دسکتاپ (Offline-First)</h3>
        </div>
        <button className="btn btn-secondary" onClick={onRefresh} disabled={loading}>
          {loading ? 'در حال دریافت...' : 'بروزرسانی وضعیت'}
        </button>
      </div>

      <div className="grid grid-4">
        <div className="metric-box">
          <div className="metric-label">وضعیت سلامت</div>
          <div className="metric-value status-badge ok">
            {data?.status === 'healthy' ? 'سالم و فعال' : 'نامشخص'}
          </div>
        </div>

        <div className="metric-box">
          <div className="metric-label">مصرف حافظه رم</div>
          <div className="metric-value">
            {formatMetric(data?.memory_alloc_mb, { decimals: 2, unit: 'MB' })}
          </div>
        </div>

        <div className="metric-box">
          <div className="metric-label">مدت فعالیت (Uptime)</div>
          <div className="metric-value">
            {formatMetric(data?.uptime_seconds, { decimals: 0, unit: 'ثانیه' })}
          </div>
        </div>

        <div className="metric-box">
          <div className="metric-label">آمادگی آفلاین</div>
          <div className="metric-value">
            {data?.offline_ready ? 'بله (مستقل از اینترنت)' : 'خیر'}
          </div>
        </div>
      </div>

      <div className="health-footer">
        <span>محیط اجرا: {data?.app_environment || 'Windows Desktop'}</span>
        <span>حالت شبکه: {data?.network_mode === 'on_demand' ? 'فراخوانی بر اساس تقاضا (بدون پولینگ خودکار)' : data?.network_mode || '—'}</span>
        <span>منبع داده: {health?.meta?.source || '—'}</span>
      </div>
    </div>
  );
};
