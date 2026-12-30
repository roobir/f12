// The door for programs that collect figures, such as Prometheus. It opens with a token of its own.

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { call } from "@/api/client";
import { get, useAction } from "@/api/queries";
import { CopyButton } from "./copy-button";
import { Failure } from "./form";
import { Card } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";

export function MetricsAccess() {
  const { data, error } = useQuery(get<{ on: boolean }>("metrics-access"));
  const [asked, setAsked] = useState(false);
  const make = useAction(() => call<{ token: string }>("POST", "metrics-access"));
  const off = useAction(() => call("DELETE", "metrics-access"));
  const token = make.data?.token;
  if (!data) return error ? <Failure error={error} /> : null;
  const example = `scrape_configs:
  - job_name: f12
    scheme: https
    authorization:
      credentials: ${token ?? "TOKEN"}
    static_configs:
      - targets: ["${window.location.host}"]`;
  const turnOff = () => off.mutate(undefined, { onSuccess: () => make.reset(), onSettled: () => setAsked(false) });
  return (
    <Card title="Figures for Prometheus and Grafana">
      <State state={data.on ? "healthy" : "unknown"}>{data.on ? "On" : "Off"}</State>
      <p className="mt-2 mb-4 max-w-prose text-muted">
        F12 keeps figures for 90 days. To keep them longer, let Prometheus or VictoriaMetrics read <code>/metrics</code>{" "}
        with a token that opens nothing else.
      </p>
      {token && (
        <div className="mb-4">
          <p className="mb-2">Copy this now. F12 does not show the token again.</p>
          <pre className="overflow-x-auto rounded-md border bg-input p-3 font-mono text-[13px]">{example}</pre>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        {token && <CopyButton text={example} label="Copy" />}
        <Button look={data.on ? undefined : "go"} disabled={make.isPending} onClick={() => make.mutate(undefined)}>
          {data.on ? "Make a new token, which ends the old one" : "Turn on"}
        </Button>
        {data.on && (
          <Button look="quiet" disabled={off.isPending} onClick={() => (asked ? turnOff() : setAsked(true))}>
            {asked ? "Yes, turn it off" : "Turn off"}
          </Button>
        )}
      </div>
      <Failure error={make.error ?? off.error} />
    </Card>
  );
}
