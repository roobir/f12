// Blocking addresses with a bad reputation: how it is going, and its settings.

import { sentence } from "@/api/client";
import type { CrowdSecStatus } from "@/api/crowdsec";
import { useListedCounts } from "@/api/listed";
import { useLive } from "@/api/live";
import type { Settings } from "@/api/model";
import { useCrowdSec, useDraft } from "@/api/queries";
import { CrowdSecForm } from "@/components/crowdsec-form";
import { Failure } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { ListedVisitors } from "@/components/listed-visitors";
import { State } from "@/components/state";
import { defaults } from "@/lib/defaults";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";

export function CrowdSecPage() {
  const { data: draft, error } = useDraft();
  const status = useCrowdSec();
  const auditor = useAllowed("auditor"); // the list has addresses of visitors
  const past = (useListedCounts().data?.sites.length ?? 0) > 0; // also after it was switched off
  if (!draft || !status.data) {
    const failed = error ?? status.error;
    return failed ? <Failure error={failed} /> : <Loading />;
  }
  const stored = draft.settings[0] ?? {
    kind: "settings",
    id: "settings",
    version: 0,
    body: defaults().settings as Settings,
  };
  return (
    <Page title="CrowdSec">
      <Now status={status.data} />
      {auditor && (status.data.on || past) && <ListedVisitors sites={draft.sites} on={status.data.on} />}
      <CrowdSecForm key={stored.version} stored={stored} keyStored={status.data.keyStored} />
    </Page>
  );
}

function Now({ status }: { status: CrowdSecStatus }) {
  const listed = useLive()?.listed ?? 0;
  if (!status.on)
    return (
      <Card title="Now">
        <p className="text-muted">Off. Save the settings below, then publish them.</p>
      </Card>
    );
  return (
    <Card title="Now">
      {status.problem ? (
        <State state="failed">
          {sentence(status.problem)} Sites stay open, and known blocks stay until they end.{" "}
          {status.lastNews > 0 && `Last news: ${when(status.lastNews)}.`}
        </State>
      ) : (
        <State state={status.connected ? "healthy" : "unknown"}>{status.connected ? "Connected" : "Connecting"}</State>
      )}
      {status.full && (
        <p className="mt-2">CrowdSec has more blocks than F12 takes, so some are missing. Subscribe to fewer lists.</p>
      )}
      {!!status.wide && (
        <p className="mt-2">
          {status.wide === 1 ? "1 network is" : `${status.wide.toLocaleString("en")} networks are`} so large that F12
          leaves them out. Otherwise most visitors could lose your sites.
        </p>
      )}
      <dl className="mt-4 grid gap-4 sm:grid-cols-2">
        <Figure label="Listed addresses and networks" value={status.addresses} />
        <Figure label="Requests from them since the proxy started" value={listed} />
      </dl>
    </Card>
  );
}

const Figure = ({ label, value }: { label: string; value: number }) => (
  <div className="flex flex-col-reverse">
    <dt className="text-muted">{label}</dt>
    <dd className="text-lg font-semibold">{value.toLocaleString("en")}</dd>
  </div>
);
