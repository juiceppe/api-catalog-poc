import type { Lifecycle } from "@/lib/types";

const STYLES: Record<Lifecycle, string> = {
  experimental: "bg-slate-100 text-slate-700 border-slate-200",
  beta: "bg-blue-50 text-blue-700 border-blue-200",
  live: "bg-emerald-50 text-emerald-700 border-emerald-200",
  deprecated: "bg-amber-50 text-amber-700 border-amber-200",
};

interface LifecycleBadgeProps {
  lifecycle: Lifecycle;
}

export function LifecycleBadge({ lifecycle }: LifecycleBadgeProps) {
  return (
    <span
      className={`inline-flex items-center px-2 py-0.5 text-xs font-medium rounded-full border ${STYLES[lifecycle]}`}
    >
      {lifecycle}
    </span>
  );
}
