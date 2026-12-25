// What the Hosts page says about one host: its settings, whether visitors come to it, and its connection.
import { sentence } from "@/api/client";
import type { Host } from "@/api/types";
import { count, when } from "@/lib/utils";
import { State } from "./state";

const late = 10; // seconds without a report, which should come every 5

export function HostState({ host }: { host: Host }) {
  if (!host.online) return <State state="failed">Away since {when(host.lastSeen)}</State>;
  if (!host.engineUp) return <State state="failed">Its proxy engine is not running</State>;
  if (host.state === "rejected")
    return <State state="failed">Refused the newest settings: {sentence(host.problem ?? "")}</State>;
  if (host.state === "behind") return <State state="draining">Waiting for the newest settings</State>;
  return <State state="healthy">Up to date</State>;
}

/** Whether visitors come to this host. Only known where hosts share an address, or one is on standby. */
export function Service({ host: { online, standby, away, shared } }: { host: Host }) {
  if (!online) return null;
  return (
    <>
      {(standby || away) && (
        <span className="block">
          <State state="offline">
            {standby === away ? "On standby" : standby ? "Going on standby" : "Coming back"}
          </State>
        </span>
      )}
      {shared && (
        <span className="block text-[13px] text-muted">
          {shared.here ? `Active, has ${shared.address}` : `Waiting, does not have ${shared.address}`}
        </span>
      )}
    </>
  );
}

/** How well this control host and another one hear each other. Reports come every few seconds. */
export function HostLink({ host: { local, online, link } }: { host: Host }) {
  if (local) return <span className="text-muted">Not needed</span>;
  if (!link) return online ? <State state="unknown">Connecting</State> : <State state="failed">Not connected</State>;
  const { since, silent, millis, missed } = link;
  return (
    <>
      <State state={missed > 0 || silent > late ? "draining" : "healthy"}>
        {millis > 0 ? `Answers in ${millis.toFixed(millis < 10 ? 1 : 0)} ms` : "Connected"}
      </State>
      {missed > 0 && (
        <span className="block text-pending">{count(missed, "report")} without an answer in the last 10 minutes</span>
      )}
      <span className="block text-[13px] text-muted">
        Since {when(since)}, last report {silent === 0 ? "just now" : `${silent} s ago`}
      </span>
    </>
  );
}
