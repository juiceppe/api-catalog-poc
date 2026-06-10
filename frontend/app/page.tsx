"use client";

import Link from "next/link";
import { API_TYPE_LABELS, ENVIRONMENT_LABELS } from "@/lib/types";
import { list } from "@/lib/storage";
import { useLoad } from "@/lib/useLoad";
import { LifecycleBadge } from "@/components/LifecycleBadge";
import { QualityBar } from "@/components/QualityBar";
import { PageHeader } from "@/components/PageHeader";
import { EmptyState } from "@/components/EmptyState";

export default function CatalogPage() {
  const { data: apis, error } = useLoad(list, []);

  if (error) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Catalog"
          subtitle="Browse registered APIs across teams."
        />
        <p className="text-sm text-red-600" role="alert">
          Failed to load catalog: {error}
        </p>
        <p className="text-xs text-slate-500 mt-2">
          Check that the API is running at{" "}
          <code className="font-mono">
            {process.env.NEXT_PUBLIC_API_BASE ?? "http://localhost:8080"}
          </code>
          .
        </p>
      </div>
    );
  }

  if (apis === undefined) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Catalog"
          subtitle="Browse registered APIs across teams."
        />
        <p className="text-sm text-slate-400">Loading…</p>
      </div>
    );
  }

  if (apis.length === 0) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Catalog"
          subtitle="Browse registered APIs across teams."
        />
        <EmptyState
          title="No APIs registered yet"
          description="Start by registering one or uploading a legacy spec."
          ctaHref="/new"
          ctaLabel="Register an API"
        />
      </div>
    );
  }

  return (
    <div className="max-w-5xl mx-auto px-6 py-10">
      <PageHeader
        title="Catalog"
        subtitle={`${apis.length} ${apis.length === 1 ? "API" : "APIs"} registered.`}
        action={
          <Link
            href="/new"
            className="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700"
          >
            New API
          </Link>
        }
      />

      <div className="border border-slate-200 rounded-md overflow-hidden bg-white">
        <table className="w-full text-sm">
          <thead className="bg-slate-50 text-slate-600 text-xs uppercase tracking-wide">
            <tr>
              <th className="text-left font-medium px-4 py-3">Name</th>
              <th className="text-left font-medium px-4 py-3">Type</th>
              <th className="text-left font-medium px-4 py-3">Owner</th>
              <th className="text-left font-medium px-4 py-3">Env</th>
              <th className="text-left font-medium px-4 py-3">Lifecycle</th>
              <th className="text-left font-medium px-4 py-3 w-[160px]">
                Quality
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200">
            {apis.map((api) => (
              <tr key={api.id} className="hover:bg-slate-50">
                <td className="px-4 py-3">
                  <Link
                    href={`/apis/${api.id}`}
                    className="font-mono text-blue-600 hover:underline"
                  >
                    {api.name}
                  </Link>
                </td>
                <td className="px-4 py-3 text-slate-700">
                  {API_TYPE_LABELS[api.type]}
                </td>
                <td className="px-4 py-3 text-slate-700">{api.owner}</td>
                <td className="px-4 py-3 text-slate-700">
                  {ENVIRONMENT_LABELS[api.environment]}
                </td>
                <td className="px-4 py-3">
                  <LifecycleBadge lifecycle={api.lifecycle} />
                </td>
                <td className="px-4 py-3">
                  <QualityBar score={api.quality} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
