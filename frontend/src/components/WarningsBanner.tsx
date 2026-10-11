import React from 'react';
import { EnvelopeWarning } from '../types/envelope';

interface WarningsBannerProps {
  warnings?: EnvelopeWarning[] | null;
}

export const WarningsBanner: React.FC<WarningsBannerProps> = ({ warnings }) => {
  if (!warnings || warnings.length === 0) {
    return null;
  }

  return (
    <div className="warnings-container">
      {warnings.map((w, idx) => (
        <div key={`${w.code}-${idx}`} className={`warning-item severity-${w.severity || 'info'}`}>
          <span className="warning-badge">{w.code}</span>
          <span className="warning-text">{w.message}</span>
        </div>
      ))}
    </div>
  );
};
