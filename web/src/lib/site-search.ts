// Finding sites in a long list: words, filters and order. All of it is kept in the address of the page.
import type { Site, Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { Sample } from "@/api/types";
import type { StateName } from "@/components/state";
import { defaultGroup } from "./groups";
import { conditionOf, isDown } from "./site-view";

type Row = Stored<"sites">;
type Test = (site: Site, draft: Draft, live: Sample | null) => boolean;
export type Facet = { id: string; set: "state" | "filter" | "access"; label: string; shape?: StateName; test: Test };

const http = (s: Site): boolean => s.kind === "http";

/** Filters of one set add up; those of different sets narrow down. */
export const facets: readonly Facet[] = [
  { id: "down", set: "state", label: "Down", shape: "failed", test: isDown },
  {
    id: "unchecked",
    set: "state",
    label: "Not checked",
    shape: "unchecked",
    test: (s, draft, live) => conditionOf(s, draft, live) === "unchecked",
  },
  { id: "maintenance", set: "state", label: "Maintenance", shape: "draining", test: (s) => s.enabled && s.maintenance },
  { id: "off", set: "state", label: "Off", shape: "unknown", test: (s) => !s.enabled },
  { id: "blocking", set: "filter", label: "Blocking", shape: "blocked", test: (s) => s.waf.mode === "block" },
  { id: "learning", set: "filter", label: "Learning", shape: "unknown", test: (s) => s.waf.mode === "learn" },
  { id: "unfiltered", set: "filter", label: "No filter", shape: "unknown", test: (s) => http(s) && s.waf.mode === "" },
  { id: "signin", set: "access", label: "Sign-in", test: (s) => s.signIn !== undefined },
];

export const orders = [
  ["", "Problems first"],
  ["name", "Name"],
  ["traffic", "Busiest first"],
  ["errors", "Most errors first"],
] as const;

export type Search = { words: string; facets: string[]; group: string; order: string };

export const readSearch = (params: URLSearchParams): Search => ({
  words: params.get("q") ?? "",
  facets: (params.get("show") ?? "").split(",").filter(Boolean),
  group: params.get("group") ?? "",
  order: params.get("order") ?? "",
});

export const writeSearch = ({ words, facets: chosen, group, order }: Search): Record<string, string> => ({
  ...(words && { q: words }),
  ...(chosen.length > 0 && { show: chosen.join(",") }),
  ...(group && { group }),
  ...(order && { order }),
});

/** Everything about a site that people may search for. */
function textOf({ body: s }: Row, draft: Draft): string {
  const pools = new Set([s.poolId, ...s.rules.flatMap((r) => [r.poolId, r.canaryPoolId])]);
  const used = draft.pools.filter((p) => pools.has(p.id));
  const rewrite = draft.rewrites.find((r) => r.id === s.rewriteId)?.body;
  return [
    s.name,
    ...s.hostnames,
    s.kind === "tcp" ? s.port : "",
    rewrite?.to,
    ...(s.groups ?? []),
    ...used.flatMap((p) => [p.body.name, ...p.body.members.map((m) => `${m.address}:${m.port}`)]),
  ]
    .join(" ")
    .toLowerCase();
}

const groupsOf = (s: Site): string[] => (s.groups?.length ? s.groups : [defaultGroup]);

export function findSites(draft: Draft, live: Sample | null, search: Search): Row[] {
  const words = search.words.toLowerCase().split(/\s+/).filter(Boolean);
  const chosen = facets.filter((f) => search.facets.includes(f.id));
  const sets = [...new Set(chosen.map((f) => f.set))].map((set) => chosen.filter((f) => f.set === set));
  return draft.sites
    .filter((row) => {
      if (search.group && !groupsOf(row.body).includes(search.group)) return false;
      if (!sets.every((set) => set.some((f) => f.test(row.body, draft, live)))) return false;
      const text = words.length > 0 ? textOf(row, draft) : "";
      return words.every((word) => text.includes(word));
    })
    .toSorted(compare(draft, live, search.order));
}

function compare(draft: Draft, live: Sample | null, order: string): (a: Row, b: Row) => number {
  const figures = (s: Row) => live?.sites?.[s.id];
  const rank: Record<string, (s: Row) => number> = {
    "": (s) => (isDown(s.body, draft, live) ? 2 : s.body.maintenance && s.body.enabled ? 1 : 0),
    traffic: (s) => figures(s)?.perSecond ?? 0,
    errors: (s) => figures(s)?.errorsPerSecond ?? 0,
  };
  const value = rank[order] ?? (() => 0);
  return (a, b) => value(b) - value(a) || a.body.name.localeCompare(b.body.name);
}
