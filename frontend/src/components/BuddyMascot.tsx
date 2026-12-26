import React from 'react';
import { Sparkles, Zap } from 'lucide-react';
import { TelemetrySnapshot } from '../types';

interface BuddyMascotProps {
  telemetry: TelemetrySnapshot | null;
  gameBoostActive: boolean;
  activeGameName?: string;
  onQuickPurge?: () => Promise<void>;
  compact?: boolean;
}

export const BuddyMascot: React.FC<BuddyMascotProps> = ({
  telemetry,
  gameBoostActive,
  activeGameName,
  compact = false,
}) => {
  // Memory trimming is unavailable. This card reports status only.
  const title = activeGameName || 'Companion';
  const subtitle = gameBoostActive ? 'Game Boost active' : telemetry ? 'Live monitoring' : 'Telemetry unavailable';

  if (compact) {
    return (
      <span className="flex items-center justify-center p-1 rounded-lg" title="Memory trimming unavailable">
        <Zap className="w-3.5 h-3.5 text-textSecondary" />
      </span>
    );
  }

  return (
    <div
      className="group relative w-full bg-surface/60 hover:bg-surface border border-white/[0.04] rounded-xl p-2.5 transition-all duration-150 select-none"
      title="Live monitoring; memory trimming is unavailable"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center space-x-2 min-w-0">
          <div className="w-5 h-5 rounded-md bg-surfaceSubtle flex items-center justify-center shrink-0">
            <Sparkles className="w-3 h-3 text-textSecondary" />
          </div>
          <span className="font-medium text-xs text-textPrimary truncate leading-tight">
            {title}
          </span>
        </div>

        <span className="text-[10px] font-mono text-textTertiary px-1.5 py-0.5 rounded bg-surfaceSubtle shrink-0">
          {telemetry ? 'LIVE' : 'UNKNOWN'}
        </span>
      </div>

      <div className="mt-1.5 flex items-center justify-between text-[11px] text-textTertiary">
        <span className="truncate">{subtitle}</span>
        {telemetry && (
          <span className="font-mono text-[10px] text-textTertiary shrink-0 ml-1">
            {telemetry.ramUsedGb.toFixed(1)}GB
          </span>
        )}
      </div>
    </div>
  );
};
