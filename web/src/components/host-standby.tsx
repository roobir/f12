// Takes a host out of service without stopping it, for example before an update.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { Host } from "@/api/types";
import { useAllowed } from "@/lib/roles";
import { Failure } from "./form";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export function HostStandby({ host }: { host: Host }) {
  const [asked, setAsked] = useState(false);
  const set = useAction((on: boolean) => call("PUT", `hosts/${host.id}/standby`, { on }));
  const name = host.local ? "this host" : host.name;
  if (!useAllowed("operator")) return null;
  if (host.standby) {
    return (
      <>
        <Button onClick={() => set.mutate(false)} disabled={set.isPending}>
          Back in service
        </Button>
        <Failure error={set.error} />
      </>
    );
  }
  return (
    <>
      <Button look="quiet" onClick={() => setAsked(true)}>
        Take out of service
      </Button>
      <Dialog open={asked} onClose={() => setAsked(false)} title={`Take ${name} out of service`}>
        <p>
          {host.shared
            ? `If it has ${host.shared.address}, the other host takes it over within a few seconds.`
            : "Its health check on port 8183 fails, so a load balancer that asks there sends visitors to another host. Without one, nothing changes for visitors."}
        </p>
        <p className="mt-3 text-muted">It keeps serving who still comes, and it still gets new settings.</p>
        <Failure error={set.error} />
        <div className="mt-5 flex gap-2">
          <Button
            look="go"
            disabled={set.isPending}
            onClick={() => set.mutate(true, { onSuccess: () => setAsked(false) })}
          >
            Take out of service
          </Button>
          <Button onClick={() => setAsked(false)}>Cancel</Button>
        </div>
      </Dialog>
    </>
  );
}
