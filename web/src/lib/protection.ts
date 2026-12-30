// What protects each site, and which step would help it next.
import type { Site, SiteWAF } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { AttackCount } from "@/api/types";
import { patchModes } from "./patches";
import { count } from "./utils";

export const filterNames: Record<SiteWAF["mode"], string> = {
  "": "Off",
  learn: "Learning",
  block: "Blocking",
  patches: "Only virtual patches",
};

export type Shield = {
  /** F12 can only look into what it decrypts. */
  open: boolean;
  crowdSec: boolean;
  limits: boolean;
  filter: SiteWAF["mode"];
  patches: string;
  app?: string;
  endpoints?: string;
  signIn: boolean;
};

export function shieldOf(site: Site, draft: Draft): Shield {
  const { waf } = site;
  const settings = draft.settings[0]?.body;
  const everywhere = settings?.patches?.new ?? "watch";
  const patches = waf.mode === "" ? "off" : (waf.patches ?? everywhere);
  return {
    open: site.kind === "http",
    crowdSec: Boolean(settings?.crowdSec?.mode) && !site.anyReputation,
    limits: site.allowFrom.length > 0 || site.limit !== undefined,
    filter: waf.mode,
    patches: patchModes.find(([mode]) => mode === patches)?.[1] ?? "Off",
    app: waf.mode ? waf.app : undefined,
    endpoints: waf.mode ? draft.endpoints.find((l) => l.id === waf.endpointsId)?.body.name : undefined,
    signIn: site.signIn !== undefined,
  };
}

export type NextStep = { text: string; label?: string; href?: string };

/** The one thing that helps most. Counts are those of the last 24 hours. */
export function nextStep(site: Site, shield: Shield, counts: AttackCount | undefined): NextStep {
  if (!site.enabled) return { text: "Turned off" };
  if (!shield.open) return { text: "F12 does not decrypt it, so only the first two layers work" };
  if (shield.filter === "") {
    return { text: "Nothing checks its requests", label: "Open filter", href: `/sites/${site.id}#filter` };
  }
  if (shield.filter === "learn") {
    const found = counts?.learned ?? 0;
    const text =
      found > 0
        ? `${count(found, "report")} in 24 hours: decide what to allow`
        : "No reports in 24 hours: see whether it can start blocking";
    return { text, label: "Open report", href: `/attacks/${site.id}` };
  }
  if (!shield.endpoints && site.hostnames[0]?.startsWith("api.")) {
    return { text: "It looks like an API: list its endpoints", label: "Endpoints", href: "/endpoints" };
  }
  return { text: "Nothing to do" };
}
