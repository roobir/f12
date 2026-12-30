// Figures over time, which F12 stores, and how the computers of its hosts are doing now.
import { useQuery } from "@tanstack/react-query";
import type { Health } from "./health";
import type { Point } from "./history";
import { get } from "./queries";

export const ranges = [
  ["live", "5 minutes"],
  ["hour", "Hour"],
  ["day", "Day"],
  ["week", "Week"],
  ["quarter", "90 days"],
] as const;
export type RangeName = (typeof ranges)[number][0];

/** A name such as "requests" or "proxy.cpu", see internal/history. What is missing was zero. */
export type Figures = { at: number } & Record<string, number | undefined>;
/** In milliseconds. Times without a point are times without F12. */
export type Series = { from: number; to: number; step: number; points: Figures[] };

export function useFigures(range: RangeName, of: { site?: string; host?: string } = {}, enabled = true) {
  const query = new URLSearchParams({ range, ...of });
  return useQuery(get<Series>(`history?${query}`, { every: 60_000, enabled: enabled && range !== "live" })).data;
}

export const pointsOf = (series: Series | undefined): Point[] =>
  (series?.points ?? []).map((p) => ({
    at: p.at,
    requests: p.requests ?? 0,
    errors: p.errors ?? 0,
    millis: p.millis ?? 0,
    sites: {},
  }));

/** Host "local" is the control host itself. */
export type Machine = Omit<Health, "database" | "saveProblem" | "problems"> & { host: string };
export const useMachines = () => useQuery(get<Machine[]>("machines", { every: 5_000 }));
