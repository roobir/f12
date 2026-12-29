// Combines a site's configuration with live figures: which way its traffic takes, and how it is doing.
import type { Member, Site, SiteWAF, Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { LiveMember, LiveSite, Sample } from "@/api/types";
import type { StateName } from "@/components/state";

const wildcard = "*.";

export type MemberState = Exclude<StateName, "blocked">;

/** What to call the state of a server. */
export const stateNames: Record<MemberState, string> = {
  healthy: "healthy",
  unchecked: "not checked",
  draining: "draining",
  offline: "offline",
  failed: "failed",
  unknown: "not in use yet",
};

/** What a request to a site passes, and the servers at the end. */
export type SitePath = {
  secure: boolean;
  filter: SiteWAF["mode"];
  signIn: boolean;
  rewriteTo?: string;
  pool: string;
  members: { name: string; state: MemberState; why?: string }[];
  traffic?: LiveSite;
};

export function pathOf(site: Site, draft: Draft, live: Sample | null): SitePath {
  const pool = draft.pools.find((p) => p.id === site.poolId)?.body;
  const rewrite = draft.rewrites.find((r) => r.id === site.rewriteId)?.body;
  const reported = live?.pools?.[site.poolId] ?? [];
  return {
    secure: site.kind !== "tcp",
    rewriteTo: rewrite && (rewrite.regex ? "by expression" : rewrite.to.replace(wildcard, "…")),
    filter: site.waf.mode,
    signIn: site.signIn !== undefined,
    pool: pool?.name ?? "",
    members: (pool?.members ?? []).map((m) => {
      const now = liveMember(m, reported);
      return { name: `${m.address}:${m.port}`, state: memberState(m.state, now), why: whyFailed(now) };
    }),
    traffic: live?.sites?.[site.id],
  };
}

/** Whether at least one server is known to answer for a site. No news from the proxy is not good news. */
export const isUp = (site: Site, draft: Draft, live: Sample | null): boolean =>
  pathOf(site, draft, live).members.some((m) => m.state === "healthy" || m.state === "draining");

/** Whether a site that should answer cannot: no proxy runs, its servers are gone, or its visitors only get errors. */
export function isDown(site: Site, draft: Draft, live: Sample | null): boolean {
  if (!site.enabled || site.maintenance) return false;
  if (live && !live.engineUp) return true;
  const { members, traffic } = pathOf(site, draft, live);
  if (traffic?.failing) return true; // visitors only get errors, whatever a health check says
  return members.length > 0 && members.every((m) => m.state === "failed" || m.state === "offline");
}

/** The states of a site, the ones that need somebody first. */
export const conditions = {
  down: ["failed", "Down"],
  maintenance: ["draining", "Maintenance"],
  up: ["healthy", "Healthy"],
  unchecked: ["unchecked", "Not checked"],
  unknown: ["unknown", "No news yet"],
  off: ["offline", "Turned off"],
} as const satisfies Record<string, readonly [StateName, string]>;
export type Condition = keyof typeof conditions;

export function conditionOf(site: Site, draft: Draft, live: Sample | null): Condition {
  if (!site.enabled) return "off";
  if (site.maintenance) return "maintenance";
  if (isDown(site, draft, live)) return "down";
  if (isUp(site, draft, live)) return "up";
  return pathOf(site, draft, live).members.some((m) => m.state === "unchecked") ? "unchecked" : "unknown";
}

/** Sites that need somebody come first, so that they are seen even if there are many. */
export function byNeed(sites: Stored<"sites">[], draft: Draft, live: Sample | null): Stored<"sites">[] {
  const order = Object.keys(conditions);
  const rank = new Map(sites.map((s) => [s.id, order.indexOf(conditionOf(s.body, draft, live))]));
  const at = (s: Stored) => rank.get(s.id) ?? 0;
  return sites.toSorted((a, b) => at(a) - at(b) || a.body.name.localeCompare(b.body.name));
}

/** What F12 knows about a member: live if Envoy has reported it, otherwise as configured. */
export function memberState(configured: string, live?: LiveMember): MemberState {
  if (configured === "offline") return "offline";
  if (live) return live.state;
  return configured === "drain" ? "draining" : "unknown";
}

/** Why a server fails, and for whom if not for all. Missing if it works or if nobody knows. */
export function whyFailed(live?: LiveMember): string | undefined {
  if (live?.state !== "failed") return undefined;
  const hosts = (live.failedOn ?? []).map((h) => h || "the control host").join(", ");
  const parts = [live.problem, hosts && `only from ${hosts}`].filter(Boolean);
  return parts.length > 0 ? parts.join(", ") : undefined;
}

/** Envoy reports the configured host next to the address it resolved to. */
export function liveMember(member: Member, reported: LiveMember[]): LiveMember | undefined {
  const port = `:${member.port}`;
  return reported.find(
    (r) =>
      r.address.endsWith(port) &&
      [r.host, r.address.slice(0, -port.length).replace(/^\[|\]$/g, "")].includes(member.address),
  );
}
