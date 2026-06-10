export type APIType = "openapi" | "graphql" | "grpc" | "asyncapi";

export type Lifecycle = "experimental" | "beta" | "live" | "deprecated";

export type DataType = "public" | "internal" | "restricted" | "secret";

export type Environment = "development" | "staging" | "production";

export type APISource = "self-service" | "legacy-upload";

export interface APISpec {
  raw: string;
  format: "yaml" | "json" | "graphql" | "proto";
  title?: string;
  version?: string;
  description?: string;
  endpointCount?: number;
  endpointLabel?: string;
}

export interface API {
  id: string;
  name: string;
  type: APIType;
  owner: string;
  dataType: DataType;
  environment: Environment;
  description: string;
  lifecycle: Lifecycle;
  quality: number;
  source: APISource;
  spec?: APISpec;
  createdAt: string;
}

export const API_TYPE_LABELS: Record<APIType, string> = {
  openapi: "REST",
  graphql: "GraphQL",
  grpc: "gRPC",
  asyncapi: "Event",
};

export const DATA_TYPE_LABELS: Record<DataType, string> = {
  public: "Public",
  internal: "Internal",
  restricted: "Restricted",
  secret: "Secret",
};

export const ENVIRONMENT_LABELS: Record<Environment, string> = {
  development: "Development",
  staging: "Staging",
  production: "Production",
};

export interface Option<T extends string> {
  value: T;
  label: string;
  hint: string;
}

export const API_TYPE_OPTIONS: ReadonlyArray<Option<APIType>> = [
  { value: "openapi", label: "REST", hint: "OpenAPI 3.x" },
  { value: "graphql", label: "GraphQL", hint: "SDL schema" },
  { value: "grpc", label: "gRPC", hint: "Protobuf service" },
  { value: "asyncapi", label: "Event", hint: "AsyncAPI 2.x" },
];

export const LIFECYCLE_OPTIONS: ReadonlyArray<Option<Lifecycle>> = [
  { value: "experimental", label: "Experimental", hint: "Draft / WIP" },
  { value: "beta", label: "Beta", hint: "Early access" },
  { value: "live", label: "Live", hint: "Ongoing" },
  { value: "deprecated", label: "Deprecated", hint: "Sunset planned" },
];

export const DATA_TYPE_OPTIONS: ReadonlyArray<Option<DataType>> = [
  { value: "public", label: "Public", hint: "Open to everyone" },
  { value: "internal", label: "Internal", hint: "Employees only" },
  { value: "restricted", label: "Restricted", hint: "Approved teams only" },
  { value: "secret", label: "Secret", hint: "Strictly controlled" },
];

export const ENVIRONMENT_OPTIONS: ReadonlyArray<Option<Environment>> = [
  { value: "development", label: "Development", hint: "Dev" },
  { value: "staging", label: "Staging", hint: "Staging" },
  { value: "production", label: "Production", hint: "Production" },
];
