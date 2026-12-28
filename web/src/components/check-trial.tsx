// Asks the servers of a pool once with the check as it is on the page, saved or not.
import { useState } from "react";
import { type CheckResult, tryCheck } from "@/api/checks";
import { sentence } from "@/api/client";
import type { Monitor } from "@/api/model";
import { type Draft, useAction } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { Failure, Field } from "./form";
import { Card } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

export function CheckTrial({ id, monitor, draft }: { id: string; monitor: Monitor; draft: Draft }) {
  const [chosen, setChosen] = useState("");
  const allowed = useAllowed("operator");
  const users = draft.pools.filter((p) => p.body.monitorId === id);
  const pool = draft.pools.find((p) => p.id === chosen) ?? users[0] ?? draft.pools[0];
  const asked = JSON.stringify([pool?.id, monitor]);
  const trial = useAction(async () => ({ asked, results: await tryCheck(pool?.id ?? "", monitor) }));
  if (!allowed || !pool) return null;
  const current = trial.data?.asked === asked ? trial.data.results : undefined; // not of what was there before
  return (
    <Card title="Try it now">
      <p className="mb-4 text-muted">
        F12 asks every server once, from the control host. Nothing is saved, and no visitor notices it.
      </p>
      <div className="flex flex-wrap items-end gap-3">
        <Field label="Pool" className="w-full sm:w-72">
          {(c) => (
            <Select {...c} options={draft.pools.map((p) => [p.id, p.body.name])} value={pool.id} onChange={setChosen} />
          )}
        </Field>
        <Button onClick={() => trial.mutate()} disabled={trial.isPending}>
          {trial.isPending ? "Asking…" : "Ask the servers"}
        </Button>
      </div>
      <div className="mt-4" aria-live="polite">
        <Failure error={trial.error} />
        {current && <Results results={current} />}
      </div>
    </Card>
  );
}

function Results({ results }: { results: CheckResult[] }) {
  if (results.length === 0) return <p className="text-muted">This pool has no server that is turned on.</p>;
  return (
    <ul className="grid gap-1.5">
      {results.map((r) => (
        <li key={r.server}>
          <State state={r.problem ? "failed" : "healthy"}>
            <code>{r.server}</code>{" "}
            <span className="text-muted">
              {r.problem
                ? sentence(r.problem)
                : `Works${r.status ? `, it answered ${r.status}` : ""} in ${r.millis} ms.`}
            </span>
          </State>
        </li>
      ))}
    </ul>
  );
}
