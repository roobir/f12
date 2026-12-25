// The last step of the learning report: what the choices mean, and saving them.

import { call } from "@/api/client";
import type { Stored } from "@/api/model";
import { saveDraft, useAction, useChanges } from "@/api/queries";
import type { LearningReport } from "@/api/report";
import { type Choices, decide, isCovered, keyOf, stillBlocked } from "@/lib/report";
import { count } from "@/lib/utils";
import { Failure } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

type Props = {
  site: Stored<"sites">;
  report: LearningReport;
  choices: Choices;
  mode: "learn" | "block";
  onDone: () => void;
  onClose: () => void;
};

export function StartBlocking({ site, report, choices, mode, onDone, onClose }: Props) {
  const others = useChanges().data?.length ?? 0;
  const next = decide(site.body, report.groups, choices, mode);
  const added = (next.waf.exclusions?.length ?? 0) - (site.body.waf.exclusions?.length ?? 0);
  const blocked = stillBlocked(report, (f) => choices[keyOf(f)] === "allow" || isCovered(site.body, f));
  const save = useAction(async (publish: boolean) => {
    await saveDraft({ save: [{ ...site, body: next }] });
    if (publish) await call("POST", "publish", { comment: `${site.body.name}: decisions from the learning report` });
  });
  const go = (publish: boolean) => save.mutate(publish, { onSuccess: onDone });
  return (
    <Dialog
      open
      onClose={onClose}
      title={mode === "block" ? `Start blocking on ${site.body.name}` : `Save exceptions for ${site.body.name}`}
      description={
        mode === "block"
          ? "Requests that look like an attack then get an error page and never reach the app."
          : "The site keeps learning, and no longer reports what you allowed."
      }
    >
      <ul className="mb-5 grid gap-2">
        <li>
          <State state="healthy">{count(added, "new exception")}</State>
        </li>
        {mode === "block" && (
          <li>
            <State state={blocked > 0 ? "blocked" : "healthy"}>
              {blocked > 0
                ? `Up to ${count(blocked, "request")} of the ${report.requests} in this report would have been blocked`
                : "Nothing in this report would have been blocked"}
            </State>
          </li>
        )}
      </ul>
      {mode === "block" && (
        <p className="mb-5 text-muted">
          If something stops working, open Attacks and choose “Allow this” on the request, or set the site back to
          learning.
        </p>
      )}
      <Failure error={save.error} />
      <div className="mt-4 flex flex-wrap gap-2">
        {others === 0 && (
          <Button look="go" disabled={save.isPending} onClick={() => go(true)}>
            {save.isPending ? "Working..." : "Save and publish"}
          </Button>
        )}
        <Button look={others > 0 ? "go" : undefined} disabled={save.isPending} onClick={() => go(false)}>
          Save, publish later
        </Button>
        <Button look="quiet" onClick={onClose}>
          Cancel
        </Button>
      </div>
      {others > 0 && (
        <p className="mt-3 text-[13px] text-muted">
          Other changes are waiting as well. Review and publish them together.
        </p>
      )}
    </Dialog>
  );
}
