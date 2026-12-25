// The rules of the attack filter: which ones protect, and how newer ones are doing on trial.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useFilterRules, useStatus } from "@/api/queries";
import type { RulesOnTrial } from "@/api/rules";
import { difference, missing } from "@/lib/filter-rules";
import { useAllowed } from "@/lib/roles";
import { count, when } from "@/lib/utils";
import { Failure } from "./form";
import { KeptRules } from "./kept-rules";
import { Card } from "./layout";
import { NewRules, UploadRules } from "./new-rules";
import { State } from "./state";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export function FilterRules({ onShowTrial }: { onShowTrial: () => void }) {
  const available = useStatus().data?.attackFilter === true;
  const { data, error } = useFilterRules(available);
  const admin = useAllowed("admin");
  const operator = useAllowed("operator");
  const [uploading, setUploading] = useState(false);
  if (!available) return null;
  return (
    <Card title="Filter rules" action={admin && <Button onClick={() => setUploading(true)}>Load from file</Button>}>
      <Failure error={error} />
      {data && (
        <div className="grid gap-4">
          <p>
            <State state="healthy">
              OWASP Core Rule Set <code>{data.active.version}</code> protects your sites.
            </State>
          </p>
          {data.problem && (
            <p>
              <State state="failed">{data.problem}</State>
            </p>
          )}
          {data.staged && <Trial trial={data.staged} active={data.active.version} onShow={onShowTrial} />}
          {operator && <NewRules />}
          {admin && data.kept.length > 0 && <KeptRules packs={data.kept} />}
        </div>
      )}
      <Dialog title="Load rules from a file" open={uploading} onClose={() => setUploading(false)}>
        <UploadRules onDone={() => setUploading(false)} />
      </Dialog>
    </Card>
  );
}

type TrialProps = { trial: RulesOnTrial; active: string; onShow: () => void };

function Trial({ trial, active, onShow }: TrialProps) {
  const admin = useAllowed("admin");
  const auditor = useAllowed("auditor");
  const lost = missing(trial).filter((id) => !trial.accepted?.includes(id));
  const accept = useAction(() => call("PUT", "rules/trial/accepted", { gone: missing(trial) }));
  const use = useAction(() => call("POST", `rules/pack/${trial.version}/use`, { gone: [] }));
  const stop = useAction(() => call("DELETE", "rules/trial"));
  const busy = use.isPending || stop.isPending || accept.isPending;
  return (
    <div className="grid gap-3 rounded-md border bg-panel/40 px-4 py-3">
      <p>
        <State state="draining">
          <code>{trial.version}</code> is on trial. It reports what it would block, and{" "}
          {lost.length > 0 ? "waits for your decision below." : `takes over on ${when(trial.enforceAt)}.`}
        </State>
      </p>
      {trial.urgent && (
        <p>
          <State state="failed">These rules close a serious gap. Consider using them now.</State>
        </p>
      )}
      <p>
        {trial.findings === 0
          ? `So far it would not have blocked anything that ${active} lets through.`
          : `It would have blocked ${count(trial.findings, "request")} that ${active} lets through.`}
        <span className="text-muted"> {difference(trial)}</span>
      </p>
      {lost.length > 0 && (
        <div>
          <p>These exceptions are for rules that no longer exist in {trial.version}, so they would do nothing:</p>
          <ul className="mt-1 list-disc pl-5">
            {trial.gone.map((g) => (
              <li key={`${g.site} ${g.ruleId}`}>
                {g.site}: rule <code>{g.ruleId}</code>
              </li>
            ))}
          </ul>
        </div>
      )}
      <div className="flex flex-wrap gap-2 empty:hidden">
        {auditor && trial.findings > 0 && <Button onClick={onShow}>Show these requests</Button>}
        {admin && lost.length > 0 && (
          <Button look="go" disabled={busy} onClick={() => accept.mutate()}>
            Continue without these exceptions
          </Button>
        )}
        {admin && lost.length === 0 && (
          <Button look="go" disabled={busy} onClick={() => use.mutate()}>
            {use.isPending ? "Switching..." : "Use now"}
          </Button>
        )}
        {admin && (
          <Button disabled={busy} onClick={() => stop.mutate()}>
            End trial
          </Button>
        )}
      </div>
      <Failure error={accept.error ?? use.error ?? stop.error} />
    </div>
  );
}
