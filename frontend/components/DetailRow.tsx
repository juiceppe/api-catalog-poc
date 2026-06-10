interface DetailRowProps {
  label: string;
  value?: string;
  mono?: boolean;
  children?: React.ReactNode;
}

export function DetailRow({ label, value, mono, children }: DetailRowProps) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-slate-500 font-medium">
        {label}
      </dt>
      <dd
        className={
          mono
            ? "mt-1 text-sm font-mono text-slate-900"
            : "mt-1 text-sm text-slate-900"
        }
      >
        {children ?? value}
      </dd>
    </div>
  );
}
