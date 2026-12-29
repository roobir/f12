// Updates, the proxy engine, traffic settings, and the own password and one-time codes.
import { useState } from "react";
import { Link } from "wouter";
import { call } from "@/api/client";
import { useAction, useMe, useStatus } from "@/api/queries";
import { BaseSystem } from "@/components/base-system";
import { Failure } from "@/components/form";
import { HostVersions } from "@/components/host-versions";
import { Card, Loading, Page } from "@/components/layout";
import { PasswordForm } from "@/components/password-form";
import { SecondFactor } from "@/components/second-factor";
import { State } from "@/components/state";
import { TrafficSettings } from "@/components/traffic-settings";
import { Transfer } from "@/components/transfer";
import { Button } from "@/components/ui/button";
import { Updates } from "@/components/updates";
import { useAllowed } from "@/lib/roles";

export const System = () => (
  <Page title="System">
    <div className="grid grid-cols-[minmax(0,1fr)] gap-5 lg:grid-cols-2">
      <Updates />
      <div className="grid content-start gap-5">
        <Engine />
        <HostVersions />
        <BaseSystem />
      </div>
    </div>
    <TrafficSettings />
    <OwnAccount />
    <Transfer />
    <QuickLinks />
  </Page>
);

function OwnAccount() {
  if (useMe().data?.external) return null; // the provider has their password and codes
  return (
    <>
      <Card title="Your password">
        <PasswordForm />
      </Card>
      <SecondFactor />
    </>
  );
}

function Engine() {
  const { data: status, error } = useStatus();
  const admin = useAllowed("admin");
  const [asked, setAsked] = useState(false);
  const restart = useAction(() => call("POST", "engine/restart"));
  if (!status) return error ? <Failure error={error} /> : <Loading />;
  return (
    <Card title="Proxy engine">
      {status.localEngine ? (
        <State state={status.engineUp ? "healthy" : "failed"}>{status.engineUp ? "Running" : "Not running"}</State>
      ) : (
        <p>This control host carries no traffic. The proxy engine runs on your other hosts.</p>
      )}
      <p className="mt-2 text-muted">
        Version <code>{status.launcher?.engine ?? "unknown"}</code>. It changes with the container image, not with
        updates from this page.
      </p>
      {admin && status.localEngine && status.launcher && (
        <Button
          className="mt-4"
          disabled={restart.isPending}
          onClick={() => (asked ? restart.mutate(undefined, { onSettled: () => setAsked(false) }) : setAsked(true))}
        >
          {asked ? "Yes, interrupt all traffic and restart" : "Restart engine"}
        </Button>
      )}
      <Failure error={restart.error} />
    </Card>
  );
}

/** Quick mode has no menu entries for users and hosts, as most homes have only one of each. */
function QuickLinks() {
  const { data: me } = useMe();
  if (me?.role !== "admin" || me.view !== "quick") return null;
  return (
    <div className="grid gap-5 @3xl:grid-cols-3">
      <Card title="Users">
        <p className="mb-4 text-muted">Give other people their own account and decide what they may do.</p>
        <Button asChild>
          <Link href="/users">Manage users</Link>
        </Button>
      </Card>
      <Card title="CrowdSec">
        <p className="mb-4 text-muted">Block addresses that are known to attack others.</p>
        <Button asChild>
          <Link href="/crowdsec">Set up CrowdSec</Link>
        </Button>
      </Card>
      <Card title="Hosts">
        <p className="mb-4 text-muted">Let more machines carry traffic, with the settings from this one.</p>
        <Button asChild>
          <Link href="/hosts">Manage hosts</Link>
        </Button>
      </Card>
    </div>
  );
}
