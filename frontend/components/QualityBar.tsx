interface QualityBarProps {
  score: number;
  showLabel?: boolean;
}

export function QualityBar({ score, showLabel = true }: QualityBarProps) {
  const clamped = Math.max(0, Math.min(100, Math.round(score)));
  return (
    <div className="flex items-center gap-2 min-w-[100px]">
      <div
        className="flex-1 h-1.5 bg-slate-100 rounded-full overflow-hidden"
        role="progressbar"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={clamped}
      >
        <div
          className="h-full bg-slate-700 rounded-full"
          style={{ width: `${clamped}%` }}
        />
      </div>
      {showLabel && (
        <span className="text-xs tabular-nums text-slate-500 min-w-[28px] text-right">
          {clamped}
        </span>
      )}
    </div>
  );
}
