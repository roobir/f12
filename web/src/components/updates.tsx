// Versions of F12 itself: what runs, what is available, and installing it.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useOffer, useStatus } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";
import { Switch } from "./ui/controls";
import { LastUpdate, UpdateOffer, useInstall } from "./update-offer";

export function Updates() {
  const { data: status, error } = useStatus();
  const operator = useAllowed("operator");
  const [checking, setChecking] = useState(false);
  const admin = useAllowed("admin");
  const asked = useOffer(checking);
  const install = useInstall(); // here, as the offer goes away while F12 looks again
  const look = useAction((on: boolean) => call("PUT", "update/look", { on }));
  if (!status) return error ? <Failure error={error} /> : <Loading />;
  const { launcher, version } = status;
  const offer = asked.data ?? status.offer;
  return (
    <Card title="F12">
      <p>
        Version <code>{version}</code>
        {launcher && !launcher.fromImage && (
          <span className="text-muted">
            , installed as an update. F12 was installed as <code>{launcher.image}</code>.
          </span>
        )}
      </p>
      {launcher?.onTrial && (
        <p className="mt-2">
          <State state="draining">On trial for ten minutes. If it fails, F12 goes back by itself.</State>
        </p>
      )}
      {launcher?.updatesOff && <p className="mt-2 text-muted">{launcher.updatesOff}</p>}
      {operator && launcher && !launcher.updatesOff && (
        <div className="mt-4 grid gap-3">
          {!install.begun && (
            <div>
              <Button disabled={asked.isFetching} onClick={() => (checking ? asked.refetch() : setChecking(true))}>
                {asked.isFetching ? "Checking..." : "Check for updates"}
              </Button>
            </div>
          )}
          {!install.begun && <Failure error={asked.error} />}
          {offer && (install.begun || !asked.isFetching) && (
            <UpdateOffer offer={offer} running={version} install={install} />
          )}
          {offer && <p className="text-[13px] text-muted">Last looked {when(offer.checkedAt)}.</p>}
        </div>
      )}
      <LastUpdate />
      {admin && (
        <div className="mt-4 border-t pt-1">
          <Switch
            id="look"
            label="Look for new versions once a day"
            checked={status.looksForUpdates}
            onChange={(on) => look.mutate(on)}
          >
            F12 says so here, on the dashboard and in the event log. It never installs one by itself.
          </Switch>
          <Failure error={look.error} />
        </div>
      )}
    </Card>
  );
}
