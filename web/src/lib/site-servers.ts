// The pool and its servers at the end of the way through a site, and which of them get requests now.
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { Sample } from "@/api/types";
import { algorithms, persistence, persistenceChoice } from "@/pages/pool-options";
import { type MemberState, pathOf, stateNames } from "./site-view";

export type Stop = {
  id: string;
  name: string;
  about: string;
  /** What the box says once somebody chooses it. */
  detail: string;
  href?: string;
  bad?: boolean;
};
export type Server = Stop & { state: MemberState; used: boolean; why?: string };
/** Servers of a later group only get requests when too few of the groups before them work. */
export function poolStop(site: Site, draft: Draft): Stop {
  const pool = draft.pools.find((p) => p.id === site.poolId)?.body;
  if (!pool) return { id: "pool", name: "Pool", about: "None", detail: "This site has no pool.", bad: true };
  const groups = new Set(pool.members.map((m) => m.group)).size;
  const method = algorithms.find(([id]) => id === pool.algorithm)?.[1] ?? pool.algorithm;
  const about = pool.members.length === 1 ? "One server" : groups > 1 ? "Active and standby" : method;
  const stays = persistence.find(([kind]) => kind === persistenceChoice(pool.persistence))?.[1];
  const balanced = pool.members.length > 1 ? `Chooses a server: ${method.toLowerCase()}. ` : "";
  const waits = groups > 1 ? "Standby servers take over when too few active ones work. " : "";
  const sticks = pool.persistence.kind
    ? `Visitors stay on their server, by ${stays?.toLowerCase()}.`
    : "Visitors do not stay on one server.";
  return {
    id: "pool",
    name: `Pool ${pool.name}`,
    about,
    detail: balanced + waits + (pool.members.length > 1 ? sticks : ""),
    href: `/pools/${pool.id}`,
  };
}

export function serversOf(site: Site, draft: Draft, live: Sample | null): Server[] {
  const pool = draft.pools.find((p) => p.id === site.poolId)?.body;
  if (!pool) return [];
  const states = pathOf(site, draft, live).members;
  const works = (state: MemberState | undefined) =>
    state === "healthy" || state === "unchecked" || state === "draining";
  const groups = [...new Set(pool.members.map((m) => m.group))].toSorted((a, b) => a - b);
  const alive = (group: number) => pool.members.filter((m, i) => m.group === group && works(states[i]?.state)).length;
  // Like the proxy, see internal/compile/endpoints.go: the next group helps while the ones before it have too few.
  const using = new Set<number>();
  for (const [i, group] of groups.entries()) {
    if (alive(group) > 0) using.add(group);
    if (alive(group) >= (i === 0 ? Math.max(1, pool.minActive) : 1)) break;
  }
  return pool.members.map((m, i) => {
    const { name = `${m.address}:${m.port}`, state = "unknown", why } = states[i] ?? {};
    const used = works(state) && using.has(m.group);
    const role = groups.length > 1 ? (m.group === groups[0] ? "Active, " : "Standby, ") : "";
    const word = role + stateNames[state];
    return {
      id: `server ${i}`,
      name,
      about: word.charAt(0).toUpperCase() + word.slice(1),
      detail: why ?? "F12 sends requests here.",
      href: `/pools/${pool.id}`,
      state,
      used,
      why,
      bad: state === "failed",
    };
  });
}
