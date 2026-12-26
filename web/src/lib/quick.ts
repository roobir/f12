// Quick mode: one form for a site, its pool and its rewrite. This translates in both directions,
// and recognises sites that need the full editor because they use more than the form can show.
import type { Kind, Pool, Rewrite, Site, SiteWAF, Stored } from "@/api/model";
import { create } from "./defaults";
import { simpleCheck } from "./health-check";
import { isAddress } from "./hosts";

export type QuickSite = {
  host: string;
  target: string; // http(s)://host[:port]
  rewrite: boolean;
  verify: boolean; // check the certificate of an https target
  allowHttp: boolean;
  enabled: boolean;
  filter: SiteWAF["mode"];
};

export type Parts = { site: Stored<"sites">; pool: Stored<"pools">; rewrite?: Stored<"rewrites"> };
type Saving = { save: Stored[]; remove: Stored[] };

export type Target = { secure: boolean; host: string; port: number };

/** Reads a target; a missing scheme means http. Returns null if it is not an address of a server. */
export function parseTarget(text: string): Target | null {
  const full = /^[a-z][a-z0-9+.-]*:\/\//i.test(text.trim()) ? text.trim() : `http://${text.trim()}`;
  let url: URL;
  try {
    url = new URL(full);
  } catch {
    return null;
  }
  const secure = url.protocol === "https:";
  if ((!secure && url.protocol !== "http:") || url.username || url.pathname !== "/" || url.search || url.hash)
    return null;
  if (url.port === "0") return null;
  return { secure, host: url.hostname.replace(/^\[|\]$/g, ""), port: Number(url.port) || (secure ? 443 : 80) };
}

export function formatTarget({ secure, host, port }: Target): string {
  const shown = host.includes(":") ? `[${host}]` : host;
  return `${secure ? "https" : "http"}://${shown}${port === (secure ? 443 : 80) ? "" : `:${port}`}`;
}

/** Whether the app probably expects its own name: container names and IP addresses do not. */
export function suggestsRewrite(host: string, target: Target | null): boolean {
  if (!target) return false;
  return target.host.includes(".") && !isAddress(target.host) && target.host !== host;
}

/** The objects to save for a form, and those that are no longer needed. A new pool gets a simple health check. */
export function toObjects(form: QuickSite, target: Target, monitors: Stored<"monitors">[], existing?: Parts): Saving {
  const check = existing ? undefined : simpleCheck(monitors);
  const pool = existing?.pool ?? create("pools", { name: form.host, monitorId: check?.monitor.id });
  const site = existing?.site ?? create("sites");
  const kept = existing?.rewrite;
  const rewrite = form.rewrite ? (kept ?? create("rewrites")) : undefined;
  const member = { address: target.host, port: target.port, weight: 1, group: 0, state: "enabled" as const };
  const save: Stored[] = [
    ...(check?.isNew ? [check.monitor] : []),
    {
      ...pool,
      body: {
        ...pool.body,
        members: [member],
        upstreamTls: { ...pool.body.upstreamTls, enabled: target.secure, verify: form.verify },
      },
    },
    {
      ...site,
      body: {
        ...site.body,
        name: existing ? site.body.name : form.host,
        hostnames: [form.host],
        poolId: pool.id,
        rewriteId: rewrite?.id,
        allowHttp: form.allowHttp,
        enabled: form.enabled,
        waf: { ...site.body.waf, mode: form.filter },
      },
    },
  ];
  if (rewrite) {
    const name = kept ? kept.body.name : form.host;
    save.push({ ...rewrite, body: { ...rewrite.body, name, match: form.host, to: target.host } });
  }
  return { save, remove: kept && !rewrite ? [kept] : [] };
}

type Draft = { [K in Kind]: Stored<K>[] };

/** The form for a stored site, or null if the site uses more than the form can show. */
export function fromObjects(site: Stored<"sites">, draft: Draft): { form: QuickSite; parts: Parts } | null {
  const pool = draft.pools.find((p) => p.id === site.body.poolId);
  const rewrite = draft.rewrites.find((r) => r.id === site.body.rewriteId);
  const [host, ...others] = site.body.hostnames;
  if (!pool || !host || others.length > 0 || !plainSite(site.body) || !plainPool(pool.body, draft)) return null;
  const shared = draft.sites.some(
    (s) => s.id !== site.id && (usesPool(s.body, pool.id) || (rewrite && s.body.rewriteId === rewrite.id)),
  );
  const member = pool.body.members[0];
  if (shared || !member || (rewrite && !plainRewrite(rewrite.body, host, member.address))) return null;
  const { enabled: secure, verify } = pool.body.upstreamTls;
  return {
    parts: { site, pool, rewrite },
    form: {
      host,
      target: formatTarget({ secure, host: member.address, port: member.port }),
      rewrite: rewrite !== undefined,
      verify,
      allowHttp: site.body.allowHttp,
      enabled: site.body.enabled,
      filter: site.body.waf.mode,
    },
  };
}

export const usesPool = (site: Site, id: string): boolean =>
  site.poolId === id || site.rules.some((r) => r.poolId === id || r.canaryPoolId === id);

const plainSite = (s: Site): boolean =>
  s.kind === "http" &&
  s.rules.length === 0 &&
  s.allowFrom.length === 0 &&
  !s.limit &&
  !s.signIn &&
  !s.scriptIds?.length &&
  !s.maintenance &&
  !s.tlsId;

const plainPool = (p: Pool, draft: Draft): boolean =>
  p.members.length === 1 &&
  p.members[0]?.state === "enabled" &&
  (!p.monitorId || draft.monitors.find((m) => m.id === p.monitorId)?.body.kind === "tcp") &&
  !p.persistence.kind &&
  !p.upstreamTls.sni;

const plainRewrite = (r: Rewrite, host: string, target: string): boolean =>
  !r.regex && r.match === host && r.to === target;
