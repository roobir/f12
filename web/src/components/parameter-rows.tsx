// Parameters of an address, or fields of a form.
import { useState } from "react";
import type { Parameter } from "@/api/endpoints";
import { ParameterFields } from "./parameter-fields";
import { Button } from "./ui/button";

export type Options = readonly (readonly [string, string])[];
type Props = {
  title: string;
  add: string;
  types: Options;
  /** Where a parameter can be; a form has no choice. */
  places?: Options;
  list: Parameter[];
  make: () => Parameter;
  onChange: (list: Parameter[]) => void;
};

export function ParameterRows({ title, add, types, places, list, make, onChange }: Props) {
  const [open, setOpen] = useState<number | null>(null);
  // Fields keep what was typed, so rows that move to another place have to start again.
  const [round, setRound] = useState(0);
  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-3">
        <h3 className="font-medium">{title}</h3>
        <Button
          onClick={() => {
            onChange([...list, make()]);
            setOpen(list.length);
          }}
        >
          {add}
        </Button>
      </div>
      {list.length === 0 && <p className="mb-2 text-[13px] text-muted">None.</p>}
      <ul className="mb-2 grid gap-2">
        {list.map((p, i) => (
          // Parameters have no ID of their own; round changes when one of them moves.
          // biome-ignore lint/suspicious/noArrayIndexKey: see above
          <li key={`${round} ${i}`} className="rounded-md border">
            <div className="flex items-center gap-2 px-3 py-1.5">
              <button
                type="button"
                aria-expanded={open === i}
                onClick={() => setOpen(open === i ? null : i)}
                className="mr-auto min-w-0 text-left"
              >
                <code className="break-all">{p.name || "Unnamed"}</code>{" "}
                <span className="text-[13px] text-muted">{describe(p, types, places)}</span>
              </button>
              <Button
                look="quiet"
                aria-label={`Remove ${p.name}`}
                onClick={() => {
                  onChange(list.toSpliced(i, 1));
                  setOpen(null);
                  setRound(round + 1);
                }}
              >
                Remove
              </Button>
            </div>
            {open === i && (
              <ParameterFields
                p={p}
                types={types}
                places={places}
                change={(more) => onChange(list.with(i, { ...p, ...more }))}
                id={`${title}-${i}`}
              />
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

const label = (options: Options | undefined, value: string | undefined): string =>
  options?.find(([v]) => v === value)?.[1] ?? "";

const describe = (p: Parameter, types: Options, places?: Options): string =>
  [label(places, p.in), p.values?.length ? p.values.join(" or ") : label(types, p.type), p.required ? "required" : ""]
    .filter(Boolean)
    .join(", ");
