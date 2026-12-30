// The pages in the sidebar: sections, and the pages of each.
import type { Role, View } from "@/api/types";
import { mayOpen } from "./roles";

export type NavPage = readonly [path: string, label: string];
export type Section = { label: string; pages: readonly NavPage[] };

const enterprise: readonly Section[] = [
  { label: "Dashboard", pages: [["/", "Dashboard"]] },
  {
    label: "Sites",
    pages: [
      ["/sites", "Sites"],
      ["/pools", "Pools"],
      ["/monitors", "Health monitors"],
      ["/rewrites", "Host rewrites"],
      ["/scripts", "Scripts"],
    ],
  },
  {
    label: "Protection",
    pages: [
      ["/protection", "Overview"],
      ["/attacks", "Attacks"],
      ["/waf", "Filter profiles"],
      ["/apps", "Apps"],
      ["/endpoints", "Endpoints"],
      ["/patches", "Virtual patches"],
      ["/crowdsec", "CrowdSec"],
      ["/identity", "Sign-in providers"],
    ],
  },
  {
    label: "Certificates",
    pages: [
      ["/certificates", "Certificates"],
      ["/tls", "TLS profiles"],
    ],
  },
  {
    label: "Operations",
    pages: [
      ["/hosts", "Hosts"],
      ["/container", "Container"],
      ["/events", "Event log"],
      ["/history", "Versions"],
      ["/audit", "Audit log"],
    ],
  },
  {
    label: "Administration",
    pages: [
      ["/users", "Users"],
      ["/system", "System"],
      ["/syslog", "Syslog"],
      ["/appearance", "Appearance"],
      ["/about", "About"],
    ],
  },
];

const quick: readonly Section[] = [
  { label: "Dashboard", pages: [["/", "Dashboard"]] },
  { label: "Sites", pages: [["/sites", "Sites"]] },
  {
    label: "Protection",
    pages: [
      ["/protection", "Overview"],
      ["/attacks", "Attacks"],
      ["/patches", "Virtual patches"],
      ["/apps", "Apps"],
      ["/endpoints", "Endpoints"],
    ],
  },
  { label: "Certificates", pages: [["/certificates", "Certificates"]] },
  {
    label: "System",
    pages: [
      ["/system", "System"],
      ["/container", "Container"],
      ["/appearance", "Appearance"],
      ["/about", "About"],
    ],
  },
];

/** What this person can open, without sections that would be empty. */
export const sections = (view: View | undefined, role: Role | undefined): Section[] =>
  (view === "enterprise" ? enterprise : quick)
    .map((s) => ({ ...s, pages: s.pages.filter(([path]) => mayOpen(path, role)) }))
    .filter((s) => s.pages.length > 0);

/** Whether a page, or something below it, is open. */
export const isAt = (path: string, location: string): boolean =>
  location === path || (path !== "/" && location.startsWith(`${path}/`));
