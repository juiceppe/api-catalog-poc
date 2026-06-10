"use client";

import { Suspense, useState } from "react";
import { useSearchParams } from "next/navigation";
import Link from "next/link";
import { get, fetchCatalogInfo } from "@/lib/storage";
import { useLoad } from "@/lib/useLoad";
import { PageHeader } from "@/components/PageHeader";

function SuccessContent() {
  const searchParams = useSearchParams();
  const id = searchParams.get("id");
  const [copied, setCopied] = useState(false);
  const { data, error } = useLoad(async () => {
    if (!id) return undefined;
    const [api, yaml] = await Promise.all([get(id), fetchCatalogInfo(id)]);
    if (!api) throw new Error("API not found");
    return { api, yaml };
  }, [id]);

  if (!id) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Missing identifier"
          subtitle="No ?id parameter in the URL — there's nothing to show."
        />
        <Link href="/new" className="text-sm text-blue-600 hover:underline">
          Back to the form
        </Link>
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader title="Failed to load" subtitle={error} />
        <Link href="/" className="text-sm text-blue-600 hover:underline">
          Back to catalog
        </Link>
      </div>
    );
  }

  if (data === undefined) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader title="Loading…" />
      </div>
    );
  }

  const { api, yaml } = data;
  const repoUrl = `github.com/${api.owner}/${api.name}`;

  async function copyRepoUrl() {
    try {
      await navigator.clipboard.writeText(repoUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // clipboard API may be unavailable in some browsers
    }
  }

  return (
    <div className="max-w-5xl mx-auto px-6 py-10">
      <PageHeader
        title="Repo scaffold queued"
        subtitle={`${api.name} has been registered. In production, the Go CLI would now create the repo and commit catalog-info.yaml.`}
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
        <div className="text-xs uppercase tracking-wide text-slate-500 font-medium mb-2">
          Repository (stub)
        </div>
        <div className="flex items-center gap-3 flex-wrap">
          <code className="font-mono text-sm text-slate-900">{repoUrl}</code>
          <button
            type="button"
            onClick={copyRepoUrl}
            className="text-xs px-2.5 py-1 border border-slate-300 rounded hover:bg-slate-50"
          >
            {copied ? "Copied" : "Copy"}
          </button>
        </div>
        <p className="text-xs text-slate-500 mt-3">
          The CLI will scaffold this repo with the catalog-info.yaml below and
          register a webhook to recompute readiness on push.
        </p>
      </div>

      <div className="border border-slate-200 rounded-md p-6 bg-white mb-6">
        <div className="text-xs uppercase tracking-wide text-slate-500 font-medium mb-3">
          catalog-info.yaml
        </div>
        <pre className="font-mono text-xs text-slate-900 bg-slate-50 border border-slate-200 p-4 rounded-md overflow-x-auto whitespace-pre">
          {yaml}
        </pre>
      </div>

      <div className="flex items-center gap-4 text-sm">
        <Link
          href={`/apis/${api.id}`}
          className="text-blue-600 hover:underline"
        >
          View {api.name} in catalog
        </Link>
        <span className="text-slate-300">·</span>
        <Link href="/new" className="text-slate-600 hover:text-slate-900">
          Register another
        </Link>
      </div>
    </div>
  );
}

export default function NewApiSuccessPage() {
  return (
    <Suspense
      fallback={
        <div className="max-w-5xl mx-auto px-6 py-10">
          <PageHeader title="Loading…" />
        </div>
      }
    >
      <SuccessContent />
    </Suspense>
  );
}
