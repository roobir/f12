// Things an administrator should know on any page: the engine, the last publish and updates.
import { call, sentence } from "@/api/client";
import { useAction, useStatus } from "@/api/queries";
import type { Status } from "@/api/types";
import { useAllowed } from "@/lib/roles";
import { State } from "./state";
import { Button } from "./ui/button";

function hostProblems({ localEngine, engineUp, hostsDown = [], hostsFailed = [] }: Status): string[] {
  const out: string[] = [];
  if (!engineUp && localEngine)
    out.push("The proxy engine is not running, so this host serves no site. F12 is starting it again.");
  if (!engineUp && !localEngine && hostsDown.length === 0)
    out.push("No host carries traffic yet, so no site is reachable. Add one on the Hosts page.");
  if (hostsDown.length > 0)
    out.push(`No contact with ${hostsDown.join(", ")}. A host without contact keeps serving its last settings.`);
  if (hostsFailed.length > 0)
    out.push(`These hosts need attention: ${hostsFailed.join(", ")}. The Hosts page says why.`);
  return out;
}

export function Notices() {
  const { data: status, error } = useStatus();
  const operator = useAllowed("operator");
  const dismiss = useAction(() => call("DELETE", "update/alert"));
  const alert = status?.launcher?.alert;
  const messages: string[] = [];
  if (error) messages.push("F12 does not answer. What you see may be out of date. Traffic is not affected by this.");
  if (status) messages.push(...hostProblems(status));
  if (status?.crowdSecProblem)
    messages.push(`No news from CrowdSec, so new attackers are not blocked: ${sentence(status.crowdSecProblem)}`);
  if (status?.problem) messages.push(`The running configuration has a problem: ${sentence(status.problem)}`);
  return (
    <div className="grid gap-2 empty:hidden" role="status">
      {messages.map((text) => (
        <div key={text} className="alarm rounded-lg px-4 py-3 font-medium">
          <State state="failed">{text}</State>
        </div>
      ))}
      {alert && (
        <div className="flex flex-wrap items-center justify-between gap-3 caution rounded-lg px-4 py-3">
          <State state="draining">
            The update to <code>{alert.version}</code> was undone and <code>{alert.instead}</code> is running. Reason:{" "}
            {sentence(alert.reason)}
          </State>
          {operator && (
            <Button onClick={() => dismiss.mutate()} disabled={dismiss.isPending}>
              Dismiss
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
