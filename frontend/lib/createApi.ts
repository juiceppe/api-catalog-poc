import type {
  APISpec,
  APIType,
  DataType,
  Environment,
  Lifecycle,
} from "./types";

export const NAME_REGEX = /^[a-z][a-z0-9-]*[a-z0-9]$/;

export interface CreateAPIInput {
  name: string;
  type: APIType;
  owner: string;
  dataType: DataType;
  environment: Environment;
  description: string;
  lifecycle: Lifecycle;
  spec?: APISpec;
}

export type ValidationErrors = Partial<Record<keyof CreateAPIInput, string>>;

export function validate(input: CreateAPIInput): ValidationErrors {
  const errors: ValidationErrors = {};
  if (!input.name) {
    errors.name = "Required";
  } else if (!NAME_REGEX.test(input.name)) {
    errors.name =
      "Use kebab-case: lowercase letters, digits, hyphens (no leading/trailing dash, min 2 chars).";
  }
  if (!input.owner.trim()) errors.owner = "Required";
  if (!input.dataType) errors.dataType = "Required";
  if (!input.environment) errors.environment = "Required";
  if (!input.description.trim()) errors.description = "Required";
  return errors;
}

// kebabCaseSuggestion derives a kebab-case name from a spec title to pre-fill
// the catalog-name field. Pure string transform — no spec parsing.
export function kebabCaseSuggestion(input: string): string {
  return input
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 63);
}
