// The parts of an app that get less searching. Whatever no part names is searched as usual.
import { useState } from "react";
import type { AppPart } from "@/api/model";
import { newPart } from "@/lib/defaults";
import { count } from "@/lib/utils";
import { Card } from "./layout";
import { PartFields } from "./part-fields";
import { Button } from "./ui/button";

type Props = { parts: AppPart[]; onChange: (parts: AppPart[]) => void };

export function AppParts({ parts, onChange }: Props) {
  const [open, setOpen] = useState<number | null>(parts.length === 1 ? 0 : null);
  const add = () => {
    onChange([...parts, newPart()]);
    setOpen(parts.length);
  };
  return (
    <Card title="What the filter does not search" action={<Button onClick={add}>Add part</Button>}>
      <p className="mb-4 max-w-prose text-muted">
        Name the smallest part that works. A field is safer than a whole body, and a path is safer than the whole site.
      </p>
      <ol className="grid gap-2">
        {parts.map((part, i) => (
          // Parts have no ID of their own, and they are never reordered.
          // biome-ignore lint/suspicious/noArrayIndexKey: see above
          <li key={i} className="rounded-lg border">
            <div className="flex flex-wrap items-center gap-2 px-3 py-2">
              <button
                type="button"
                aria-expanded={open === i}
                onClick={() => setOpen(open === i ? null : i)}
                className="mr-auto min-w-0 text-left"
              >
                <span className="font-medium">{part.name || "Unnamed part"}</span>{" "}
                <span className="break-all text-muted">{summary(part)}</span>
              </button>
              <Button
                look="quiet"
                aria-label={`Remove part ${i + 1}`}
                onClick={() => {
                  onChange(parts.toSpliced(i, 1));
                  setOpen(null);
                }}
              >
                Remove
              </Button>
            </div>
            {open === i && (
              <div className="border-t p-4">
                <PartFields
                  id={`part-${i}`}
                  part={part}
                  change={(more) => onChange(parts.with(i, { ...part, ...more }))}
                />
              </div>
            )}
          </li>
        ))}
      </ol>
    </Card>
  );
}

function summary(p: AppPart): string {
  const open = [
    p.body && "whole body",
    p.fileNames && "names of files",
    p.fields?.length && count(p.fields.length, "field"),
    p.parameters?.length && count(p.parameters.length, "parameter"),
    p.rules?.length && count(p.rules.length, "rule"),
    p.headers?.length && count(p.headers.length, "header"),
  ].filter(Boolean);
  return `${p.path}: ${open.join(", ") || "nothing chosen yet"}`;
}
