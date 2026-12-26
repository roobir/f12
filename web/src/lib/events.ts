// Reading the event log.
import type { FlowEvent } from "@/api/health";
import type { StateName } from "@/components/state";

export const shapeOf = (e: FlowEvent): StateName =>
  e.severity === "info" ? "unknown" : e.endedAt > 0 ? "healthy" : e.severity === "critical" ? "failed" : "draining";

export const wordOf = (e: FlowEvent): string =>
  e.severity === "info" ? "News" : e.endedAt > 0 ? "Solved" : e.severity === "critical" ? "Critical" : "Warning";

/** The page where something can be done about it. */
export function pageOf(e: FlowEvent): string | undefined {
  if (e.kind === "sites") return `/sites/${e.object}`;
  if (e.kind === "pools") return `/pools/${e.object.split(" ")[0]}`;
  if (e.kind === "rules") return "/attacks#rules";
  if (e.kind === "settings") return "/history";
  const pages = ["hosts", "certificates", "attacks", "crowdsec", "system"];
  return pages.includes(e.kind) ? `/${e.kind}` : undefined;
}

/** A length of time in its two largest units. */
export function lasting(seconds: number): string {
  const units = [
    [86_400, "d"],
    [3600, "h"],
    [60, "min"],
  ] as const;
  const at = units.findIndex(([size]) => seconds >= size);
  if (at < 0) return "less than a minute";
  let rest = seconds;
  return units
    .slice(at, at + 2)
    .map(([size, unit]) => {
      const n = Math.floor(rest / size);
      rest -= n * size;
      return n > 0 ? `${n} ${unit}` : "";
    })
    .filter(Boolean)
    .join(" ");
}

export type EventFilter = { words: string; open: boolean };

export const findEvents = (events: FlowEvent[], { words, open }: EventFilter): FlowEvent[] => {
  const wanted = words.toLowerCase().split(/\s+/).filter(Boolean);
  return events.filter((e) => {
    const text = `${e.code} ${e.name} ${e.message}`.toLowerCase();
    return (!open || e.endedAt === 0) && wanted.every((w) => text.includes(w));
  });
};

/** One line for each event, as many tools read logs. */
export const toLines = (events: FlowEvent[]): string =>
  events
    .map(({ startedAt, endedAt, kind, object, ...e }) =>
      JSON.stringify({
        started: new Date(startedAt * 1000).toISOString(),
        ended: endedAt > 0 ? new Date(endedAt * 1000).toISOString() : null,
        ...e,
        object: `${kind}/${object}`,
      }),
    )
    .join("\n");
