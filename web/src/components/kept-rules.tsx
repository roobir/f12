// Other versions of the filter rules, to go back to at once or to try again.
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { RulePack } from "@/api/rules";
import { missing } from "@/lib/filter-rules";
import { count } from "@/lib/utils";
import { Failure } from "./form";
import { Button } from "./ui/button";

export function KeptRules({ packs }: { packs: RulePack[] }) {
  const use = useAction((p: RulePack) => call("POST", `rules/pack/${p.version}/use`, { gone: missing(p) }));
  const test = useAction((p: RulePack) => call("POST", `rules/pack/${p.version}/trial`));
  const busy = use.isPending || test.isPending;
  return (
    <details>
      <summary className="cursor-pointer text-muted">Other versions on this host</summary>
      <ul className="mt-2 rounded-md border">
        {packs.map((p) => (
          <li
            key={p.version}
            className="flex flex-wrap items-center justify-between gap-3 border-t px-3 py-2 first:border-t-0"
          >
            <div>
              <code>{p.version}</code>
              {p.gone.length > 0 && (
                <p className="text-muted">
                  {count(p.gone.length, "exception does", "exceptions do")} nothing with these rules:{" "}
                  {p.gone.map((g) => `${g.site}, rule ${g.ruleId}`).join("; ")}
                </p>
              )}
            </div>
            <div className="flex gap-2">
              <Button disabled={busy} onClick={() => test.mutate(p)}>
                Try
              </Button>
              <Button disabled={busy} onClick={() => use.mutate(p)}>
                Use now
              </Button>
            </div>
          </li>
        ))}
      </ul>
      <Failure error={use.error ?? test.error} />
    </details>
  );
}
