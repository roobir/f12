// What the Hosts page says about one host: its settings, whether visitors come to it, and its connection.
import { sentence } from "@/api/client";
import type { Host } from "@/api/types";
import { engineName } from "@/lib/engine";
import { cn, count, when } from "@/lib/utils";
import { State } from "./state";

const late = 10; // seconds without a report, which should come every 5

export function HostState({ host }: { host: Host }) {
  if (!host.online) return <span className="text-muted">Unknown</span>;
  if (host.state === "rejected")
    return <State state="failed">Refused the newest settings: {sentence(host.problem ?? "")}</State>;
  if (host.state === "behind") return <State state="draining">Waiting for the newest settings</State>;
  return <State state="healthy">Has the newest settings</State>;
}

/** What a host is there for now. "Standby" only means that it waits for its turn, not that somebody took it out. */
export function HostRole({ host: { online, standby, away, shared, lastSeen, activeSince } }: { host: Host }) {
  if (!online) return <State state="failed">Away since {when(lastSeen)}</State>;
  if (standby || away) {
    return (
      <State state="offline">
        {standby === away ? "Out of service" : standby ? "Going out of service" : "Coming back"}
      </State>
    );
  }
  if (!shared) return <State state="healthy">Serving</State>;
  return (
    <>
      <State state={shared.here ? "healthy" : "unknown"}>{shared.here ? "Active" : "Standby"}</State>
      <span className="block text-[13px] text-muted">
        {shared.here ? `Has ${shared.address}` : `Takes over ${shared.address}`}
        {shared.here && activeSince && `, since ${when(activeSince)}`}
      </span>
    </>
  );
}

/** The versions of a host. One that is behind this control host, or has another engine, stands out. */
export function HostVersion({ host, own }: { host: Host; own?: { version: string; engine?: string } }) {
  const waiting = own && host.version !== own.version;
  const other = own?.engine && host.engine && host.engine !== own.engine;
  return (
    <>
      <code>{host.version}</code>
      {waiting && <span className="block text-pending">{own.version} is waiting</span>}
      <span className={cn("block text-[13px]", other ? "text-pending" : "text-muted")}>
        {engineName(host.engine)}
        {other && ". This control host has another one"}
      </span>
      {host.online && !host.engineUp && (
        <span className="block">
          <State state="failed">Its proxy engine is not running</State>
        </span>
      )}
    </>
  );
}

/** How well this control host and another one hear each other. Reports come every few seconds. */
export function HostLink({ host: { local, online, link } }: { host: Host }) {
  if (local) return <span className="text-muted">This host: control and traffic</span>;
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
