// Versions of F12 itself: what runs, what is available, and installing it.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useOffer, useStatus } from "@/api/queries";
import type { Offer } from "@/api/types";
import { useAllowed } from "@/lib/roles";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";

export function Updates() {
  const { data: status, error } = useStatus();
  const operator = useAllowed("operator");
  const [checking, setChecking] = useState(false);
  const offer = useOffer(checking);
  if (!status) return error ? <Failure error={error} /> : <Loading />;
  const { launcher, version } = status;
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
          <div>
            <Button disabled={offer.isFetching} onClick={() => (checking ? offer.refetch() : setChecking(true))}>
              {offer.isFetching ? "Checking..." : "Check for updates"}
            </Button>
          </div>
          <Failure error={offer.error} />
          {offer.data && !offer.isFetching && <Available offer={offer.data} running={version} />}
        </div>
      )}
    </Card>
  );
}

function Available({ offer, running }: { offer: Offer; running: string }) {
  const admin = useAllowed("admin");
  const install = useAction((version: string) => call("POST", `update/${version}`));
  const next = offer.install;
  if (install.isSuccess) {
    const done = install.variables === running;
    return (
      <State state={done ? "healthy" : "draining"}>
        {done ? `F12 ${running} is running.` : `Starting F12 ${install.variables}. Traffic keeps flowing.`}
      </State>
    );
  }
  return (
    <>
      {!next && !offer.image && <State state="healthy">This is the latest version.</State>}
      {next && (
        <div>
          <p className="font-medium">F12 {next} is available</p>
          {offer.changelog && (
            <pre className="mt-2 max-h-52 overflow-auto rounded-md border bg-panel p-3 font-sans whitespace-pre-wrap">
              {offer.changelog}
            </pre>
          )}
          {admin && (
            <Button look="go" className="mt-3" disabled={install.isPending} onClick={() => install.mutate(next)}>
              {install.isPending ? "Installing..." : `Install ${next}`}
            </Button>
          )}
        </div>
      )}
      {offer.image && (
        <p className="text-muted">
          F12 <code>{offer.image}</code> is out too. It needs a new container image, or on Proxmox{" "}
          <code>f12-lxc.sh update</code>.
        </p>
      )}
      <Failure error={install.error} />
    </>
  );
}
