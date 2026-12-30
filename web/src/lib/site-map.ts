// The way of a request through one site, as the boxes of a picture. The order is the one of the proxy, see
// internal/compile/hcm.go. What a site does not use is only named.
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { Certificate, Sample } from "@/api/types";
import { covers } from "./hosts";
import { filterNames } from "./protection";
import { poolStop, type Server, type Stop, serversOf } from "./site-servers";
import { pathOf } from "./site-view";
import { count, daysUntil, perSecond } from "./utils";

export type SiteMapData = { stops: Stop[]; servers: Server[]; unused: Stop[]; perSecond: number };

export function mapOf(site: Site, draft: Draft, live: Sample | null, certificates: Certificate[]): SiteMapData {
  const path = pathOf(site, draft, live);
  const rate = path.traffic?.perSecond ?? 0;
  const http = site.kind === "http";
  const guards = [
    draft.settings[0]?.body.crowdSec?.mode && !site.anyReputation && "CrowdSec",
    site.allowFrom.length > 0 && count(site.allowFrom.length, "network"),
    site.limit && "Limit",
  ].filter(Boolean);
  const profile = draft.waf.find((w) => w.id === site.waf.profileId)?.body.name ?? "F12 default";
  const optional: [used: boolean, stop: Stop][] = [
    [
      http && site.rules.length > 0,
      {
        id: "rules",
        name: "Rules",
        about: count(site.rules.length, "rule"),
        detail: "Some addresses go another way, for example to another pool.",
        href: "#rules",
      },
    ],
    [
      guards.length > 0,
      {
        id: "access",
        name: "Access",
        about: guards.join(", "),
        detail: "Decides who may come in, and how often.",
        href: "#access",
      },
    ],
    [
      http && site.waf.mode !== "",
      {
        id: "filter",
        name: "Attack filter",
        about: filterNames[site.waf.mode],
        detail: `Checks every request before it reaches the app. Its profile is ${profile}.`,
        href: "#filter",
      },
    ],
    [
      http && path.signIn,
      {
        id: "sign-in",
        name: "Sign-in",
        about: "Required",
        detail: "People sign in here before they reach the app.",
        href: "#sign-in",
      },
    ],
    [
      http && Boolean(site.scriptIds?.length),
      {
        id: "scripts",
        name: "Scripts",
        about: count(site.scriptIds?.length ?? 0, "script"),
        detail: "Your own scripts can change the request.",
        href: "#scripts",
      },
    ],
    [
      Boolean(path.rewriteTo),
      {
        id: "rewrite",
        name: "Host rewrite",
        about: path.rewriteTo ?? "",
        detail: "The app gets this name in place of the public one. Names in its answers are changed back.",
        href: `/rewrites/${site.rewriteId}`,
      },
    ],
  ];
  const possible = optional.filter(([, s]) => http || s.id === "access");
  const stops = [
    {
      id: "visitors",
      name: "Visitors",
      about: path.traffic ? `${perSecond(rate)} requests/s` : "No figures yet",
      detail: site.hostnames.join(", ") || `Port ${site.port}`,
    },
    certificateStop(site, certificates),
    ...possible.filter(([used]) => used).map(([, s]) => s),
  ];
  const unused = possible.filter(([used]) => !used).map(([, s]) => s);
  if (site.maintenance) {
    stops.push({
      id: "maintenance",
      name: "Maintenance page",
      about: "Answers everybody",
      detail: "While this is on, no request reaches the servers.",
    });
    return { stops, servers: [], unused, perSecond: rate };
  }
  return { stops: [...stops, poolStop(site, draft)], servers: serversOf(site, draft, live), unused, perSecond: rate };
}

function certificateStop(site: Site, certificates: Certificate[]): Stop {
  const stop = { id: "certificate", name: "Certificate", href: "/certificates" };
  if (site.kind !== "http") {
    const about = site.kind === "tcp" ? "None" : "Of the app";
    return {
      ...stop,
      name: "Encryption",
      about,
      detail: "F12 passes the connection on without looking into it.",
      href: undefined,
    };
  }
  const host = site.hostnames[0] ?? "";
  const ready = certificates.filter((c) => c.status === "ready" && c.names.some((n) => covers(n, host)));
  const best = ready.toSorted((a, b) => b.notAfter - a.notAfter)[0];
  if (!best)
    return { ...stop, about: "None yet", detail: `No certificate covers ${host}, so browsers warn.`, bad: true };
  const days = daysUntil(best.notAfter);
  return {
    ...stop,
    about: days < 0 ? "Expired" : `${count(days, "day")} left`,
    detail: `F12 decrypts here, with the certificate for ${best.names.join(", ")}.`,
    bad: days < 0,
  };
}
