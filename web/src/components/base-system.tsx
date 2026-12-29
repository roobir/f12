// The system below F12 on every host: what can be updated, and the window that shows how it goes.
import { useState } from "react";
import { type BaseStatus, type HostBase, useBase } from "@/api/base";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { count, when } from "@/lib/utils";
import { BaseJobView } from "./base-job";
import { BasePackages } from "./base-packages";
import { Failure } from "./form";
import { Card } from "./layout";
import { LooseHint, RefreshCommand } from "./proxmox-refresh";
import { State } from "./state";
import { Button } from "./ui/button";
import { Switch } from "./ui/controls";
import { Dialog } from "./ui/dialog";

export const hostName = (h: HostBase): string => (h.local ? "This host" : h.name);

export function BaseSystem() {
  const operator = useAllowed("operator");
  const [open, setOpen] = useState<string | null>(null);
  const { data: hosts } = useBase(open ? 1_000 : 15_000, operator);
  if (!operator || !hosts) return null;
  const chosen = hosts.find((h) => h.id === open);
  const loose = hosts.filter((h) => h.status?.loose);
  return (
    <Card title="Base system">
      <ul className="rounded-md border">
        {hosts.map((h) => (
          <li key={h.id} className="flex flex-wrap items-center gap-3 border-t px-3 py-2.5 first:border-t-0">
            <div className="min-w-0 flex-1 basis-56">
              <span className="font-medium">{hostName(h)}</span>
              {h.status && <span className="block text-[13px] text-muted">{h.status.system}</span>}
              <Summary host={h} />
            </div>
            {h.status && <Button onClick={() => setOpen(h.id)}>Updates</Button>}
          </li>
        ))}
      </ul>
      {loose.length > 0 && <LooseHint hosts={loose.map(hostName)} />}
      {hosts.some((h) => !h.status) && (
        <details className="mt-3 text-[13px]">
          <summary className="cursor-pointer">Hosts that F12 cannot update itself</summary>
          <p className="mt-1 text-muted">
            With Docker and Kubernetes, the system is part of the container image: a new image brings all updates. A
            container on Proxmox that was made before F12 0.1.5 needs the helper once. On the Proxmox host, as root:
          </p>
          <RefreshCommand />
        </details>
      )}
      <Dialog
        wide
        open={chosen !== undefined}
        onClose={() => setOpen(null)}
        title={chosen ? `Base system of ${chosen.local ? "this host" : chosen.name}` : ""}
        description="Installing updates does not interrupt traffic. You can close this window; the work goes on."
      >
        {chosen?.status && <Window host={chosen} status={chosen.status} />}
      </Dialog>
    </Card>
  );
}

function Summary({ host: h }: { host: HostBase }) {
  const s = h.status;
  if (!h.online) return <State state="offline">Away</State>;
  if (!s) return <span className="text-[13px] text-muted">Not updated by F12</span>;
  if (s.job && !s.job.ended) return <State state="draining">Working, {s.job.percent}%</State>;
  if (s.job?.problem) return <State state="failed">The last job failed</State>;
  const fixes = s.packages.filter((p) => p.security).length;
  if (fixes > 0) return <State state="failed">{count(fixes, "security fix", "security fixes")} waiting</State>;
  if (s.stale) return <State state="draining">Restart to finish the update</State>;
  if (s.packages.length > 0) return <State state="unknown">{count(s.packages.length, "update")} available</State>;
  return s.checkedAt ? <State state="healthy">Up to date</State> : <State state="unknown">Not checked yet</State>;
}

function Window({ host: h, status: s }: { host: HostBase; status: BaseStatus }) {
  const admin = useAllowed("admin");
  const [asked, setAsked] = useState(false);
  const run = useAction((command: string) => call("POST", `base/${h.id}/${command}`));
  const busy = run.isPending || (s.job !== undefined && !s.job.ended);
  // The log of a check that went well ends with "Reading package lists...", which looks as if it hangs.
  const quiet = s.job?.command === "check" && s.job.ended !== undefined && !s.job.problem;
  const current = !busy && !s.job?.problem && !s.stale && s.checkedAt !== undefined && s.packages.length === 0;
  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center gap-2">
        <p className="mr-auto">
          {s.system}
          <span className="text-muted">{s.checkedAt ? `, checked ${when(s.checkedAt)}` : ", not checked yet"}</span>
        </p>
        {admin && (
          <>
            <Button disabled={busy} onClick={() => run.mutate("check")}>
              Check for updates
            </Button>
            <Button look="go" disabled={busy || s.packages.length === 0} onClick={() => run.mutate("update")}>
              Install {s.packages.length > 0 ? count(s.packages.length, "update") : "updates"}
            </Button>
          </>
        )}
      </div>
      <Failure error={run.error} />
      {current && (
        <p role="status">
          <State state="healthy">Up to date. There is nothing to install.</State>
        </p>
      )}
      {s.job && !quiet && <BaseJobView job={s.job} />}
      {s.stale && !busy && (
        <div className="grid gap-2 rounded-md border bg-panel/40 px-4 py-3">
          <p>
            <State state="draining">A restart finishes the update.</State>
          </p>
          <p className="text-muted">
            These services still use the old files: {s.stale.join(", ")}.{" "}
            {h.shares
              ? "The other host takes over the shared address meanwhile."
              : "Sites on this host do not answer for about half a minute meanwhile."}
          </p>
          {admin && (
            <div>
              <Button
                look={asked ? "danger" : "plain"}
                onClick={() => (asked ? run.mutate("restart", { onSettled: () => setAsked(false) }) : setAsked(true))}
              >
                {asked ? "Yes, restart it now" : "Restart this host"}
              </Button>
            </div>
          )}
        </div>
      )}
      {s.packages.length > 0 && <BasePackages packages={s.packages} />}
      {admin && (
        <Switch
          id="automatic"
          label="Install security fixes every night"
          checked={s.automatic}
          onChange={(on) => run.mutate(on ? "automatic-on" : "automatic-off")}
        >
          Only security fixes from Debian, between 3 and 5 o'clock. F12 never restarts the host by itself, and says here
          when a restart is needed.
        </Switch>
      )}
    </div>
  );
}
