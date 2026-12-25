// The frame of every form: labels, help, and problems shown at the field they belong to.
import { createContext, type FormEvent, type ReactNode, useContext, useId } from "react";
import { ApiError } from "@/api/client";
import type { Problem } from "@/api/types";
import { cn } from "@/lib/utils";

const Problems = createContext<Problem[]>([]);

type FormProps = { onSubmit: () => void; error: Error | null; children: ReactNode; className?: string };

export function Form({ onSubmit, error, children, className }: FormProps) {
  const submit = (event: FormEvent) => {
    event.preventDefault();
    event.stopPropagation(); // a dialog's form must not submit the form of the page it was opened from
    onSubmit();
  };
  return (
    <Problems value={error instanceof ApiError ? error.problems : []}>
      <form onSubmit={submit} className={cn("grid grid-cols-[minmax(0,1fr)] gap-5", className)} noValidate>
        {children}
        <Failure error={error} />
      </form>
    </Problems>
  );
}

/** Says what went wrong. Problems are listed too, as their fields may not be on screen. */
export function Failure({ error }: { error: Error | null }) {
  if (!error) return null;
  const problems = error instanceof ApiError ? error.problems : [];
  return (
    <div role="alert" className="rounded-md border border-stop px-3 py-2">
      <p className="font-medium text-stop">{error.message}</p>
      {problems.length > 0 && (
        <ul className="mt-1 list-disc pl-5">
          {problems.map((p) => (
            <li key={`${p.id} ${p.field} ${p.message}`}>{p.message}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

type Control = { id: string; "aria-describedby": string | undefined; "aria-invalid": boolean | undefined };
type FieldProps = {
  label: string;
  /** The field name the API uses in its problems. */
  name?: string;
  help?: ReactNode;
  children: (control: Control) => ReactNode;
  className?: string;
};

export function Field({ label, name, help, children, className }: FieldProps) {
  const id = useId();
  const mine = useContext(Problems).filter((p) => p.field === name && name !== undefined);
  const described = mine.length > 0 || help ? `${id}-help` : undefined;
  return (
    <div className={className}>
      <label htmlFor={id} className="mb-1.5 block font-medium">
        {label}
      </label>
      {children({ id, "aria-describedby": described, "aria-invalid": mine.length > 0 || undefined })}
      {described && (
        <div id={described} className="mt-1 text-[13px] text-muted">
          {mine.map((p) => (
            <p key={p.message} className="text-stop">
              {p.message}
            </p>
          ))}
          {help}
        </div>
      )}
    </div>
  );
}
