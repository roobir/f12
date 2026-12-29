// One suggested endpoint, with everything it would take.
import type { Parameter, Suggestion } from "@/api/endpoints";
import { fieldTypes, places } from "@/lib/endpoints";
import { count, when } from "@/lib/utils";

type Props = { suggestion: Suggestion; chosen: boolean; onChoose?: (on: boolean) => void };

export function SuggestionRow({ suggestion: s, chosen, onChoose }: Props) {
  const e = s.endpoint;
  const name = `${e.methods.join(" ")} ${e.path}`;
  return (
    <li className="flex items-start gap-3 border-t px-5 py-3 first:border-t-0">
      {onChoose && (
        <input
          type="checkbox"
          className="mt-1"
          aria-label={`Add ${name}`}
          checked={chosen}
          onChange={(x) => onChoose(x.target.checked)}
        />
      )}
      <div className="min-w-0 flex-1">
        <p>
          <code className="break-all">{name}</code>
          {s.replaces && <span className="text-muted"> is in the list, and gets more</span>}
        </p>
        <p className="text-[13px] text-muted">
          Seen at least {count(s.requests, "time")}, last {when(s.last / 1000)}
        </p>
        <ul className="mt-1 flex flex-wrap gap-x-4 gap-y-0.5 text-[13px]">
          {[...(e.parameters ?? []), ...(e.body?.fields ?? [])].map((p) => (
            <li key={`${p.in} ${p.name}`}>
              <code className="break-all">{p.name}</code> <span className="text-muted">{words(p)}</span>
            </li>
          ))}
        </ul>
        {e.body && <p className="text-[13px] text-muted">Content: {e.body.types.join(", ")}</p>}
        {s.schema !== undefined && (
          <details className="mt-1 text-[13px]">
            <summary className="cursor-pointer text-muted">Schema of the content</summary>
            <pre className="mt-1 max-h-72 overflow-auto rounded-md border bg-panel/40 p-3 font-mono">
              {JSON.stringify(s.schema, null, 2)}
            </pre>
          </details>
        )}
      </div>
    </li>
  );
}

const words = (p: Parameter): string =>
  [
    places.find(([v]) => v === p.in)?.[1] ?? "Form",
    fieldTypes.find(([v]) => v === p.type)?.[1],
    p.max !== undefined && p.type === "text" ? `up to ${p.max}` : "",
  ]
    .filter(Boolean)
    .join(", ")
    .toLowerCase();
