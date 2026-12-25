// The last minutes of live figures, kept in the browser for the chart. F12 itself does not store them.
import type { LiveSite, Sample } from "./types";

/** All sites together, at one moment, and each of them. */
export type Point = {
  at: number;
  requests: number;
  errors: number;
  millis: number;
  sites: Record<string, LiveSite>;
};

export const historyMillis = 5 * 60_000;
const shortest = 60_000;
const clockChange = 5_000;

export function total({ at, sites }: Sample): Point {
  const all = Object.values(sites ?? {});
  const requests = all.reduce((sum, s) => sum + s.perSecond, 0);
  return {
    at,
    requests,
    errors: all.reduce((sum, s) => sum + s.errorsPerSecond, 0),
    // Weighed by traffic: a slow site that nobody visits says little.
    millis: requests > 0 ? all.reduce((sum, s) => sum + s.millis * s.perSecond, 0) / requests : 0,
    sites: sites ?? {},
  };
}

/** The same moments for one site only. Moments before it was live are left out. */
export const ofSite = (points: Point[], id: string): Point[] =>
  points.flatMap((p) => {
    const site = p.sites[id];
    return site ? [{ ...p, requests: site.perSecond, errors: site.errorsPerSecond, millis: site.millis }] : [];
  });

/** Adds a sample and drops what is too old. A repeated one changes nothing; if the clock of F12 went back, it starts over. */
export function remember(points: Point[], sample: Sample): Point[] {
  const behind = (points.at(-1)?.at ?? 0) - sample.at;
  if (behind > clockChange) return [total(sample)];
  if (behind >= 0) return points;
  return [...points.filter((p) => p.at > sample.at - historyMillis), total(sample)];
}

/** How much time the chart shows. It grows with what is known, so that a page just opened is not empty. */
export function shownMillis(points: Point[]): number {
  const known = (points.at(-1)?.at ?? 0) - (points[0]?.at ?? 0);
  return Math.min(historyMillis, Math.max(shortest, known));
}
