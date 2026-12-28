// Which name a health check asks for if its field is empty. The proxy uses internal/model/checks.go; this follows it.
import type { Pool, Site, Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import { toApp } from "./rewrite";

const shown = 3; // names in the help

export type CheckHost = { host: string; site?: string };

const poolsOf = (s: Site): (string | undefined)[] => [s.poolId, ...s.rules.flatMap((r) => [r.poolId, r.canaryPoolId])];

/** The site is missing if no site with a plain name uses the pool: then it is the address of the first server. */
export function checkHost(pool: Stored<"pools">, draft: Draft): CheckHost {
  for (const { body: site } of draft.sites) {
    const host = site.hostnames.find((h) => !h.startsWith("*."));
    if (!host || !site.enabled || site.kind !== "http" || !poolsOf(site).includes(pool.id)) continue;
    const rewrite = draft.rewrites.find((r) => r.id === site.rewriteId)?.body;
    return { host: (rewrite && toApp(rewrite, host)) ?? host, site: site.name };
  }
  return { host: firstServer(pool.body) };
}

function firstServer({ members: [first] }: Pool): string {
  if (!first) return "";
  return first.address.includes(":") ? `[${first.address}]:${first.port}` : first.address;
}

/** For the help at the field: what the pools that use a check will be asked for. */
export function hostHelp(monitorId: string, draft: Draft): string {
  const hosts = draft.pools.filter((p) => p.body.monitorId === monitorId).map((p) => checkHost(p, draft).host);
  const names = [...new Set(hosts.filter(Boolean))];
  const more = names.length > shown ? ` and ${names.length - shown} more` : "";
  const now = names.length > 0 ? ` Now that is ${names.slice(0, shown).join(", ")}${more}.` : "";
  return `Leave empty to ask for the name of the site that uses the pool.${now}`;
}
