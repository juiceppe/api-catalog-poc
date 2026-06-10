import type { API, APIType } from "./types";
import type { CreateAPIInput } from "./createApi";

// ParsedSpec mirrors the backend's lib/spec.ParsedSpec JSON. The browser never
// parses specs itself — it asks the backend, which is the single source of
// truth for spec metadata (see POST /spec/parse).
export interface ParsedSpec {
  apiType: APIType;
  fileFormat: "yaml" | "json" | "graphql" | "proto";
  title: string;
  version: string;
  description?: string;
  endpointCount: number;
  endpointLabel: string;
  raw: string;
}

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE?.replace(/\/+$/, "") ??
  "http://localhost:8080";

interface Envelope<T> {
  success: boolean;
  data?: T;
  error?: string;
  details?: Record<string, string>;
}

export class DuplicateAPIError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "DuplicateAPIError";
  }
}

export class ValidationFailedError extends Error {
  fields: Record<string, string>;
  constructor(message: string, fields: Record<string, string>) {
    super(message);
    this.name = "ValidationFailedError";
    this.fields = fields;
  }
}

function endpoint(path: string): string {
  return `${API_BASE}${path}`;
}

async function readJson<T>(res: Response): Promise<Envelope<T>> {
  try {
    return (await res.json()) as Envelope<T>;
  } catch {
    return { success: false, error: `HTTP ${res.status}` };
  }
}

async function raise(res: Response): Promise<never> {
  const body = await readJson<unknown>(res);
  const msg = body.error ?? `HTTP ${res.status}`;
  if (res.status === 409) throw new DuplicateAPIError(msg);
  if (res.status === 400 && body.details) {
    throw new ValidationFailedError(msg, body.details);
  }
  throw new Error(msg);
}

function unwrap<T>(body: Envelope<T>): T {
  if (!body.success || body.data === undefined) {
    throw new Error(body.error ?? "Unexpected response");
  }
  return body.data;
}

export async function list(): Promise<API[]> {
  const res = await fetch(endpoint("/apis"), {
    cache: "no-store",
    headers: { Accept: "application/json" },
  });
  if (!res.ok) return raise(res);
  return unwrap(await readJson<API[]>(res));
}

export async function get(id: string): Promise<API | null> {
  const res = await fetch(endpoint(`/apis/${encodeURIComponent(id)}`), {
    cache: "no-store",
    headers: { Accept: "application/json" },
  });
  if (res.status === 404) return null;
  if (!res.ok) return raise(res);
  return unwrap(await readJson<API>(res));
}

export async function create(input: CreateAPIInput): Promise<API> {
  const res = await fetch(endpoint("/apis"), {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Accept: "application/json",
    },
    body: JSON.stringify(input),
  });
  if (!res.ok) return raise(res);
  return unwrap(await readJson<API>(res));
}

export async function parseSpec(
  raw: string,
  filename: string,
): Promise<ParsedSpec> {
  const res = await fetch(endpoint("/spec/parse"), {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Accept: "application/json",
    },
    body: JSON.stringify({ raw, filename }),
  });
  if (!res.ok) return raise(res);
  return unwrap(await readJson<ParsedSpec>(res));
}

export async function fetchCatalogInfo(id: string): Promise<string> {
  const res = await fetch(
    endpoint(`/apis/${encodeURIComponent(id)}/catalog-info`),
    {
      cache: "no-store",
      headers: { Accept: "text/yaml" },
    },
  );
  if (!res.ok) {
    throw new Error(`Failed to fetch catalog-info (HTTP ${res.status})`);
  }
  return res.text();
}
