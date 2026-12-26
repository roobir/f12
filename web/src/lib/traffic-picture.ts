// What the picture of the traffic shows: who gets it, and how much.
import type { Host, Sample } from "@/api/types";

export type Role = "away" | "stopped" | "out" | "active" | "standby" | "serving";
export type Stop = { id: string; name: string; role: Role; perSecond?: number };
export type Picture = { stops: Stop[]; shared?: string; perSecond?: number };

export const roleNames: Record<Role, string> = {
  away: "Away",
  stopped: "Proxy not running",
  out: "Out of service",
  active: "Active",
  standby: "Standby",
  serving: "Serving",
};

function roleOf(h: Host): Role {
  if (!h.online) return "away";
  if (!h.engineUp) return "stopped";
  if (h.standby || h.away) return "out";
  if (!h.shared) return "serving";
  return h.shared.here ? "active" : "standby";
}

export function pictureOf(hosts: Host[], live: Sample | null): Picture {
  const rates = new Map<string, number>();
  for (const [id, site] of Object.entries(live?.sites ?? {})) {
    // A single host does not say its name, because there is nobody to tell it apart from.
    for (const share of live?.hosts?.[id] ?? [{ host: "", perSecond: site.perSecond }])
      rates.set(share.host, (rates.get(share.host) ?? 0) + share.perSecond);
  }
  const only = hosts.length === 1;
  const stops = hosts.map((h) => ({
    id: h.id,
    name: h.local ? "This host" : h.name,
    role: roleOf(h),
    perSecond: live ? (rates.get(h.local ? "" : h.name) ?? (only ? rates.get("") : undefined) ?? 0) : undefined,
  }));
  const addresses = new Set(hosts.map((h) => h.shared?.address));
  const [shared] = addresses;
  return {
    stops,
    shared: addresses.size === 1 ? shared : undefined, // otherwise there is more than one way in
    perSecond: live ? stops.reduce((sum, s) => sum + (s.perSecond ?? 0), 0) : undefined,
  };
}

/** Bits in reverse order: sorted by it, the first few slots are far apart from each other. */
function turn(slot: number): number {
  let out = 0;
  for (let n = slot, part = 0.5; n > 0; n >>= 1, part /= 2) if (n & 1) out += part;
  return out;
}

const busiest = 3; // 10 to this power requests per second fill the way

/** The slots of a way that show a dot. The number grows slowly, as a busy host would otherwise be a solid line. */
export function dotsOf(slots: number, perSecond: number): Set<number> {
  if (perSecond <= 0) return new Set();
  const shown = Math.max(1, Math.round(slots * Math.min(1, Math.log10(1 + perSecond) / busiest)));
  const all = Array.from({ length: slots }, (_, i) => i);
  return new Set(all.toSorted((a, b) => turn(a) - turn(b)).slice(0, shown));
}
