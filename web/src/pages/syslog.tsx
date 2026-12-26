// Sending events to a syslog server or SIEM: how it is going, and the settings.
import { useState } from "react";
import { sentence } from "@/api/client";
import { useSyslog } from "@/api/queries";
import type { SyslogView } from "@/api/syslog";
import { Failure } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { State } from "@/components/state";
import { SyslogForm } from "@/components/syslog-form";
import { count, when } from "@/lib/utils";

export function SyslogPage() {
  const { data, error } = useSyslog();
  const [saved, setSaved] = useState(false); // here, as the form starts anew with what was stored
  if (!data) return error ? <Failure error={error} /> : <Loading />;
  return (
    <Page title="Syslog" about="Sends what happens here to a log server or SIEM.">
      <Now {...data} />
      <SyslogForm
        key={JSON.stringify(data.settings)}
        stored={data.settings}
        saved={saved}
        onSaved={() => setSaved(true)}
      />
    </Page>
  );
}

function Now({ settings, status }: SyslogView) {
  if (!settings.enabled)
    return (
      <Card title="Now">
        <p className="text-muted">Off. Nothing leaves this host.</p>
      </Card>
    );
  const server = `${settings.host}, port ${settings.port}, ${settings.protocol.toUpperCase()}`;
  return (
    <Card title="Now">
      {status.problem ? (
        <State state="failed">
          Nothing arrives since {when(status.since ?? 0)}: {sentence(status.problem)} F12 keeps trying, and then sends
          what waits.
        </State>
      ) : (
        <State state="healthy">Sending to {server}</State>
      )}
      <p className="mt-2 text-[13px] text-muted">
        {count(status.sent, "message")} sent since F12 started
        {status.lastAt ? `, the last one ${when(status.lastAt)}` : ""}.
        {status.dropped > 0 && ` ${count(status.dropped, "message")} dropped, because too many waited.`}
      </p>
    </Card>
  );
}
