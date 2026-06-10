"use client";

import { useParams } from "next/navigation";
import Link from "next/link";
import {
  API_TYPE_LABELS,
  DATA_TYPE_LABELS,
  ENVIRONMENT_LABELS,
} from "@/lib/types";
import { get } from "@/lib/storage";
import { useLoad } from "@/lib/useLoad";
import { PageHeader } from "@/components/PageHeader";
import { DetailRow } from "@/components/DetailRow";
import { LifecycleBadge } from "@/components/LifecycleBadge";
import { QualityBar } from "@/components/QualityBar";

function formatDate(iso: string): string {
  const d = new Date(iso);
  const day = d.getDate();
  const month = String(d.getMonth() + 1).padStart(2, "0");
  return `${day}-${month}-${d.getFullYear()}`;
}

export default function ApiDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id;
  const { data: api, error } = useLoad(
    async () => (id ? get(id) : undefined),
    [id],
  );

  if (error) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Failed to load API"
          subtitle={error}
        />
        <Link href="/" className="text-sm text-blue-600 hover:underline">
          Back to catalog
        </Link>
      </div>
    );
  }

  if (api === undefined) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader title="Loading…" />
      </div>
    );
  }

  if (api === null) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="API not found"
          subtitle="No catalogue entry matches this ID."
        />
        <Link href="/" className="text-sm text-blue-600 hover:underline">
          Back to catalog
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-5xl mx-auto px-6 py-10">
      <PageHeader
        title={api.name}
        subtitle={api.description}
        action={
          <Link
            href="/"
            className="text-sm text-slate-600 hover:text-slate-900"
          >
            Back to catalog
          </Link>
        }
      />

      <div className="border border-slate-200 rounded-md p-6 bg-white mb-6">
        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-y-5 gap-x-8">
          <DetailRow label="Type" value={API_TYPE_LABELS[api.type]} />
          <DetailRow label="Owner" value={api.owner} mono />
          <DetailRow
            label="Environment"
            value={ENVIRONMENT_LABELS[api.environment]}
          />
          <DetailRow
            label="Data type"
            value={DATA_TYPE_LABELS[api.dataType]}
          />
          <DetailRow label="Lifecycle">
            <LifecycleBadge lifecycle={api.lifecycle} />
          </DetailRow>
          <DetailRow label="Quality">
            <QualityBar score={api.quality} />
          </DetailRow>
          <DetailRow label="Source" value={api.source} />
          <DetailRow label="Registered" value={formatDate(api.createdAt)} />
          <DetailRow label="ID" value={api.id} mono />
        </dl>
      </div>

      {api.spec ? (
        <div className="border border-slate-200 rounded-md p-6 bg-white">
          <div className="text-xs uppercase tracking-wide text-slate-500 font-medium mb-3">
            Uploaded specification
          </div>
          <dl className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-4">
            <DetailRow
              label="Title"
              value={api.spec.title ?? "unknown"}
              mono
            />
            <DetailRow
              label="Version"
              value={api.spec.version ?? "unknown"}
            />
            <DetailRow
              label={api.spec.endpointLabel ?? "Endpoints"}
              value={String(api.spec.endpointCount ?? 0)}
            />
          </dl>
          <details>
            <summary className="cursor-pointer text-sm text-blue-600 hover:underline select-none">
              Show raw spec ({api.spec.format.toUpperCase()})
            </summary>
            <pre className="mt-3 font-mono text-xs text-slate-900 bg-slate-50 border border-slate-200 p-4 rounded-md overflow-x-auto whitespace-pre max-h-96">
              {api.spec.raw}
            </pre>
          </details>
        </div>
      ) : (
        <div className="border border-dashed border-slate-200 rounded-md p-6 bg-white text-center">
          <p className="text-sm text-slate-600">
            No spec uploaded. The Go CLI will discover and attach one on its
            first crawl.
          </p>
        </div>
      )}
    </div>
  );
}
