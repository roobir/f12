// The version of F12 on every host, and how those behind get the one of this control host.
import { call } from "@/api/client";
import type { Host } from "@/api/host";
import { useAction, useHosts, useStatus } from "@/api/queries";
import { engineName } from "@/lib/engine";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";
import { Failure } from "./form";
import { Card } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";
import { ImageCommands } from "./update-offer";

export function HostVersions() {
  const hosts = useHosts().data?.hosts ?? [];
  const status = useStatus().data;
  const admin = useAllowed("admin");
  const update = useAction((ids: string[]) => call("POST", "hosts/update", { ids }));
  if (!status || hosts.every((h) => h.local)) return null;
  const able = hosts.filter((h) => h.update === "ready" || h.update === "failed");
  const byImage = hosts.filter((h) => h.update === "image");
  const button = admin && able.length > 0 && (
    <Button look="go" disabled={update.isPending} onClick={() => update.mutate(able.map((h) => h.id))}>
      Update {able.length === 1 ? able[0]?.name : count(able.length, "host")}
    </Button>
  );
  return (
    <Card title="Versions of the hosts" action={button}>
      <ul className="rounded-md border">
        {hosts.map((h) => (
          <li key={h.id} className="flex flex-wrap justify-between gap-x-4 gap-y-1 border-t px-3 py-2 first:border-t-0">
            <span>
              <span className="font-medium">{h.local ? "This host" : h.name}</span>
              <span className="block text-[13px] text-muted">{engineName(h.engine)}</span>
            </span>
            <span>
              <code>{h.version}</code>
              <Progress host={h} own={status.version} />
            </span>
          </li>
        ))}
      </ul>
      {able.length > 0 && (
        <p className="mt-2 text-[13px] text-muted">
          The hosts get F12 {status.version} from this one, one after the other. Each checks the signature itself,
          traffic keeps flowing, and a version that fails is undone.
        </p>
      )}
      <Failure error={update.error} />
      {byImage.length > 0 && (
        <div className="mt-4">
          <p>
            Update {byImage.map((h) => h.name).join(", ")} there. With several hosts, take one out of service first.
          </p>
          <ImageCommands />
        </div>
      )}
    </Card>
  );
}

function Progress({ host: { update, updateProblem }, own }: { host: Host; own: string }) {
  if (update === "running") return <State state="draining">Getting {own}</State>;
  if (update === "waiting") return <State state="unknown">Waits for its turn</State>;
  if (update === "failed") return <State state="failed">Not updated: {updateProblem}</State>;
  if (update) return <span className="block text-[13px] text-pending">{own} is waiting</span>;
  return null;
}
