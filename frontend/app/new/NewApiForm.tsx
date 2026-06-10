"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { create, ValidationFailedError } from "@/lib/storage";
import {
  validate,
  type CreateAPIInput,
  type ValidationErrors,
} from "@/lib/createApi";
import {
  API_TYPE_OPTIONS,
  DATA_TYPE_OPTIONS,
  ENVIRONMENT_OPTIONS,
  LIFECYCLE_OPTIONS,
  type APIType,
  type DataType,
  type Environment,
  type Lifecycle,
} from "@/lib/types";
import { SelectField, TextAreaField, TextField } from "@/components/FormField";

export function NewApiForm() {
  const router = useRouter();
  const [pending, setPending] = useState(false);
  const [errors, setErrors] = useState<ValidationErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formData = new FormData(event.currentTarget);
    const input: CreateAPIInput = {
      name: String(formData.get("name") ?? "").trim(),
      type: formData.get("type") as APIType,
      owner: String(formData.get("owner") ?? "").trim(),
      dataType: formData.get("dataType") as DataType,
      environment: formData.get("environment") as Environment,
      description: String(formData.get("description") ?? "").trim(),
      lifecycle: formData.get("lifecycle") as Lifecycle,
    };
    const validationErrors = validate(input);
    if (Object.keys(validationErrors).length > 0) {
      setErrors(validationErrors);
      setFormError(null);
      return;
    }
    setErrors({});
    setFormError(null);
    setPending(true);
    try {
      const api = await create(input);
      router.push(`/new/success?id=${encodeURIComponent(api.id)}`);
    } catch (err: unknown) {
      if (err instanceof ValidationFailedError) {
        setErrors(err.fields as ValidationErrors);
        setFormError(err.message);
      } else {
        setFormError(
          err instanceof Error ? err.message : "Failed to register the API.",
        );
      }
      setPending(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-6 max-w-2xl" noValidate>
      <TextField
        id="field-name"
        name="name"
        label="Name"
        placeholder="orders-api"
        mono
        hint="Kebab-case identifier. Becomes the repo name and part of the API ID."
        error={errors.name}
      />

      <SelectField
        id="field-type"
        name="type"
        label="Type"
        defaultValue="openapi"
        options={API_TYPE_OPTIONS}
        hint={
          <>
            Determines the catalog-info{" "}
            <code className="font-mono">spec.type</code>.
          </>
        }
      />

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
        <TextField
          id="field-owner"
          name="owner"
          label="Owner"
          placeholder="team-orders"
          hint="Team identifier. Part of the API ID."
          error={errors.owner}
        />
        <SelectField
          id="field-dataType"
          name="dataType"
          label="Data type"
          defaultValue="internal"
          options={DATA_TYPE_OPTIONS}
          hint="Sensitivity classification. Maps to spec.tags in catalog-info."
          error={errors.dataType}
        />
      </div>

      <TextAreaField
        id="field-description"
        name="description"
        label="Description"
        placeholder="Customer-facing order lifecycle: create, query, cancel."
        error={errors.description}
      />

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
        <SelectField
          id="field-environment"
          name="environment"
          label="Environment"
          defaultValue="development"
          options={ENVIRONMENT_OPTIONS}
          hint="Deployment target. Part of the API ID; uniqueness is per environment."
          error={errors.environment}
        />
        <SelectField
          id="field-lifecycle"
          name="lifecycle"
          label="Lifecycle (readiness)"
          defaultValue="experimental"
          options={LIFECYCLE_OPTIONS}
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
          disabled={pending}
          className="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {pending ? "Registering…" : "Register API"}
        </button>
        <Link href="/" className="text-sm text-slate-600 hover:text-slate-900">
          Cancel
        </Link>
      </div>
    </form>
  );
}
