const inputClass =
  "border border-slate-300 rounded-md px-3 py-2 text-sm w-full bg-white focus:outline-none focus:ring-2 focus:ring-blue-600 focus:border-blue-600";
const labelClass = "block text-sm font-medium text-slate-800";
const hintClass = "mt-1 text-xs text-slate-500";
const errorClass = "mt-1 text-xs text-red-600";

interface FieldProps {
  id: string;
  name: string;
  label: string;
  hint?: React.ReactNode;
  error?: string;
}

interface TextFieldProps extends FieldProps {
  placeholder?: string;
  defaultValue?: string;
  mono?: boolean;
}

export function TextField({
  id,
  name,
  label,
  hint,
  error,
  placeholder,
  defaultValue,
  mono,
}: TextFieldProps) {
  return (
    <div>
      <label htmlFor={id} className={labelClass}>
        {label}
      </label>
      <input
        id={id}
        name={name}
        type="text"
        autoComplete="off"
        required
        placeholder={placeholder}
        defaultValue={defaultValue}
        aria-invalid={error ? "true" : undefined}
        className={mono ? `${inputClass} font-mono` : inputClass}
      />
      {hint && <p className={hintClass}>{hint}</p>}
      {error && <p className={errorClass}>{error}</p>}
    </div>
  );
}

interface TextAreaFieldProps extends FieldProps {
  placeholder?: string;
  rows?: number;
}

export function TextAreaField({
  id,
  name,
  label,
  hint,
  error,
  placeholder,
  rows = 3,
}: TextAreaFieldProps) {
  return (
    <div>
      <label htmlFor={id} className={labelClass}>
        {label}
      </label>
      <textarea
        id={id}
        name={name}
        required
        rows={rows}
        placeholder={placeholder}
        aria-invalid={error ? "true" : undefined}
        className={inputClass}
      />
      {hint && <p className={hintClass}>{hint}</p>}
      {error && <p className={errorClass}>{error}</p>}
    </div>
  );
}

interface SelectFieldProps extends FieldProps {
  defaultValue: string;
  options: ReadonlyArray<{ value: string; label: string; hint: string }>;
}

export function SelectField({
  id,
  name,
  label,
  hint,
  error,
  defaultValue,
  options,
}: SelectFieldProps) {
  return (
    <div>
      <label htmlFor={id} className={labelClass}>
        {label}
      </label>
      <select
        id={id}
        name={name}
        defaultValue={defaultValue}
        required
        aria-invalid={error ? "true" : undefined}
        className={inputClass}
      >
        {options.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label} {opt.hint}
          </option>
        ))}
      </select>
      {hint && <p className={hintClass}>{hint}</p>}
      {error && <p className={errorClass}>{error}</p>}
    </div>
  );
}
