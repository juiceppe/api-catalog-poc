import Link from "next/link";

interface EmptyStateProps {
  title: string;
  description?: string;
  ctaHref?: string;
  ctaLabel?: string;
}

export function EmptyState({
  title,
  description,
  ctaHref,
  ctaLabel,
}: EmptyStateProps) {
  return (
    <div className="border border-dashed border-slate-300 rounded-md p-10 text-center">
      <h2 className="text-sm font-semibold text-slate-900">{title}</h2>
      {description && (
        <p className="mt-1 text-sm text-slate-600">{description}</p>
      )}
      {ctaHref && ctaLabel && (
        <Link
          href={ctaHref}
          className="mt-5 inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700"
        >
          {ctaLabel}
        </Link>
      )}
    </div>
  );
}
