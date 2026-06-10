"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  create,
  parseSpec,
  ValidationFailedError,
  type ParsedSpec,
} from "@/lib/storage";
import {
  validate,
  kebabCaseSuggestion,
  type CreateAPIInput,
  type ValidationErrors,
} from "@/lib/createApi";
import {
  API_TYPE_LABELS,
  DATA_TYPE_OPTIONS,
  ENVIRONMENT_OPTIONS,
  LIFECYCLE_OPTIONS,
  type DataType,
  type Environment,
  type Lifecycle,
} from "@/lib/types";
import { PageHeader } from "@/components/PageHeader";
import { DetailRow } from "@/components/DetailRow";
import { SelectField, TextField } from "@/components/FormField";

interface UploadedFile {
  filename: string;
  parsed: ParsedSpec;
}

export default function UploadSpecPage() {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [uploaded, setUploaded] = useState<UploadedFile | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [errors, setErrors] = useState<ValidationErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function handleFile(file: File): Promise<void> {
    setError(null);
    setFormError(null);
    try {
      const content = await file.text();
      const parsed = await parseSpec(content, file.name);
      setUploaded({ filename: file.name, parsed });
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Unknown error");
      setUploaded(null);
    }
  }

  function reset(): void {
    setUploaded(null);
    setError(null);
    setErrors({});
    setFormError(null);
  }

  async function handleConfirm(
    event: React.FormEvent<HTMLFormElement>,
  ): Promise<void> {
    event.preventDefault();
    if (!uploaded) return;

    const formData = new FormData(event.currentTarget);
    const input: CreateAPIInput = {
      name: String(formData.get("name") ?? "").trim(),
      type: uploaded.parsed.apiType,
      owner: String(formData.get("owner") ?? "").trim(),
      dataType: formData.get("dataType") as DataType,
      environment: formData.get("environment") as Environment,
      description: uploaded.parsed.description ?? uploaded.parsed.title,
      lifecycle: formData.get("lifecycle") as Lifecycle,
      // Only the raw bytes + format travel back; the backend re-parses and is
      // the authority on title / version / endpoints / type.
      spec: {
        raw: uploaded.parsed.raw,
        format: uploaded.parsed.fileFormat,
      },
    };
    const validationErrors = validate(input);
    if (Object.keys(validationErrors).length > 0) {
      setErrors(validationErrors);
      setFormError(null);
      return;
    }
    setErrors({});
    setFormError(null);
    setSubmitting(true);
    try {
      const api = await create(input);
      router.push(`/apis/${encodeURIComponent(api.id)}`);
    } catch (err: unknown) {
      if (err instanceof ValidationFailedError) {
        setErrors(err.fields as ValidationErrors);
        setFormError(err.message);
      } else {
        setFormError(
          err instanceof Error ? err.message : "Failed to add to catalog.",
        );
      }
      setSubmitting(false);
    }
  }

  if (!uploaded) {
    return (
      <div className="max-w-5xl mx-auto px-6 py-10">
        <PageHeader
          title="Upload legacy spec"
          subtitle="Add an existing API specification to the catalogue. OpenAPI 3.x, Swagger 2.0, AsyncAPI 2.x, GraphQL SDL, or Protobuf."
        />
        <label
          htmlFor="spec-file"
          className="border border-dashed border-slate-300 rounded-md p-10 text-center bg-white cursor-pointer hover:bg-slate-50 block focus-within:ring-2 focus-within:ring-blue-600 focus-within:border-blue-600"
        >
          <span className="text-sm text-slate-700 block">
            Choose a spec file
          </span>
          <span className="text-xs text-slate-500 block mt-1">
            .yaml, .yml, .json, .graphql, .graphqls, .gql, or .proto — parsed by
            the catalog backend
          </span>
          <span className="mt-4 inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700">
            Browse files
          </span>
          <input
            id="spec-file"
            type="file"
            accept=".yaml,.yml,.json,.graphql,.graphqls,.gql,.proto,application/json,application/x-yaml,text/yaml,text/plain"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) void handleFile(file);
            }}
            className="sr-only"
          />
        </label>
        {error && (
          <p className="mt-4 text-sm text-red-600" role="alert">
            {error}
          </p>
        )}
      </div>
    );
  }

  return (
    <div className="max-w-5xl mx-auto px-6 py-10">
      <PageHeader
        title="Confirm import"
        subtitle={`Parsed ${uploaded.filename} as ${API_TYPE_LABELS[uploaded.parsed.apiType]}. Add the missing metadata to register it.`}
        action={
          <button
            type="button"
            onClick={reset}
            className="text-sm text-slate-600 hover:text-slate-900"
          >
            Choose a different file
          </button>
        }
      />

      <div className="border border-slate-200 rounded-md p-6 bg-white mb-6">
        <div className="text-xs uppercase tracking-wide text-slate-500 font-medium mb-3">
          Parsed from spec
        </div>
        <dl className="grid grid-cols-2 sm:grid-cols-4 gap-4">
          <DetailRow
            label="Format"
            value={API_TYPE_LABELS[uploaded.parsed.apiType]}
          />
          <DetailRow label="Title" value={uploaded.parsed.title} mono />
          <DetailRow label="Version" value={uploaded.parsed.version} />
          <DetailRow
            label={uploaded.parsed.endpointLabel}
            value={String(uploaded.parsed.endpointCount)}
          />
        </dl>
        {uploaded.parsed.description && (
          <div className="mt-4">
            <div className="text-xs uppercase tracking-wide text-slate-500 font-medium">
              Description
            </div>
            <p className="mt-1 text-sm text-slate-700">
              {uploaded.parsed.description}
            </p>
          </div>
        )}
      </div>

      <form onSubmit={handleConfirm} className="space-y-6 max-w-2xl" noValidate>
        <TextField
          id="upload-name"
          name="name"
          label="Catalog name"
          mono
          defaultValue={kebabCaseSuggestion(uploaded.parsed.title)}
          hint="Kebab-case identifier. We suggested one from the spec title."
          error={errors.name}
        />

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
          <TextField
            id="upload-owner"
            name="owner"
            label="Owner"
            placeholder="team-orders"
            hint="Team taking ownership."
            error={errors.owner}
          />
          <SelectField
            id="upload-dataType"
            name="dataType"
            label="Data type"
            defaultValue="internal"
            options={DATA_TYPE_OPTIONS}
            hint="Sensitivity classification."
            error={errors.dataType}
          />
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
          <SelectField
            id="upload-environment"
            name="environment"
            label="Environment"
            defaultValue="development"
            options={ENVIRONMENT_OPTIONS}
            hint="Deployment target. Part of the API ID."
            error={errors.environment}
          />
          <SelectField
            id="upload-lifecycle"
            name="lifecycle"
            label="Lifecycle (readiness)"
            defaultValue="experimental"
            options={LIFECYCLE_OPTIONS}
            hint="Legacy imports usually start at experimental until the CLI crawl updates them."
          />
        </div>

        {formError && (
          <p className="text-sm text-red-600" role="alert">
            {formError}
          </p>
        )}

        <div className="flex items-center gap-3 pt-2">
          <button
            type="submit"
            disabled={submitting}
            className="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {submitting ? "Adding…" : "Add to catalog"}
          </button>
          <Link
            href="/"
            className="text-sm text-slate-600 hover:text-slate-900"
          >
            Cancel
          </Link>
        </div>
      </form>
    </div>
  );
}
