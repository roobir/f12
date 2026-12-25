// Helping someone decide what the attack filter should allow, and what comes of their choices.
import type { Exclusion, Site } from "@/api/model";
import type { Finding, LearningReport } from "@/api/report";

export type Choice = "allow" | "block";
export type Hint = "normal" | "attack" | "unclear";
export type Choices = Record<string, Choice>;

const many = 3; // visitors; a single attacker rarely has more addresses, but scanners do

export const keyOf = ({ ruleId, target, pathKind, path }: Exclusion): string =>
  [ruleId, target, pathKind, path].join("\n");

/**
 * A hint and never a decision. Many visitors from the internet prove nothing: scanners try the same pages
 * from many addresses for months.
 */
export function hintFor(f: Finding): Hint {
  if (f.fixed) return "attack";
  if (f.local) return "normal";
  const page = f.target === "REQUEST_FILENAME"; // it asks for something that no page links to
  return f.severity === "critical" && (page || f.visitors < many) ? "attack" : "unclear";
}

export const hintWords: Record<Hint, string> = {
  normal: "Looks like normal use",
  attack: "Looks like an attack",
  unclear: "Hard to tell",
};

export function reasonFor(f: Finding): string {
  if (f.fixed) return "F12 cannot make an exception for this one.";
  if (f.local) return "It came from inside your network. If that was you using the site, allow it.";
  if (f.visitors === 1) return "A single visitor from the internet did this.";
  if (f.target === "REQUEST_FILENAME") return "Scanners try such pages everywhere.";
  return "Look at the example. Is it something that your visitors would send?";
}

/** Whether the site already has an exception for this. */
export const isCovered = (site: Site, f: Finding): boolean =>
  (site.waf.exclusions ?? []).some(
    (e) =>
      e.ruleId === f.ruleId &&
      (!e.target || e.target === f.target) &&
      (!e.pathKind || (e.pathKind === "exact" ? f.path === e.path : f.path?.startsWith(e.path ?? ""))),
  );

/** How many of the requests seen would still be blocked. A request is let through once nothing in it counts. */
export function stillBlocked(report: LearningReport, allowed: (f: Finding) => boolean): number {
  const open = report.groups.map(allowed);
  return report.kinds.filter((k) => !k.groups.every((i) => open[i])).reduce((sum, k) => sum + k.requests, 0);
}

/** The site with the exceptions that were chosen. */
export function decide(site: Site, findings: Finding[], choices: Choices, mode: Site["waf"]["mode"]): Site {
  const added = findings
    .filter((f) => choices[keyOf(f)] === "allow" && !f.fixed && !isCovered(site, f))
    .map(
      ({ ruleId, target, pathKind, path, message }): Exclusion => ({
        ruleId,
        ...(target && { target }),
        pathKind,
        path,
        note: `${message}, allowed in the learning report`,
      }),
    );
  return { ...site, waf: { ...site.waf, mode, exclusions: [...(site.waf.exclusions ?? []), ...added] } };
}

/** The report as a table for a spreadsheet. A leading quote keeps it from running what an attacker sent. */
export function toCSV(findings: Finding[], choices: Choices): string {
  const cell = (value: unknown): string => {
    const text = String(value ?? "");
    return `"${(/^[=+\-@\t\r]/.test(text) ? `'${text}` : text).replaceAll('"', '""')}"`;
  };
  const time = (at: number) => new Date(at).toISOString();
  const rows = findings.map((f) => [
    choices[keyOf(f)] ?? "undecided",
    f.ruleId,
    f.message,
    f.target,
    f.path,
    f.requests,
    f.visitors,
    time(f.first),
    time(f.last),
    f.value,
  ]);
  const head = ["Decision", "Rule", "Finding", "Place", "Path", "Requests", "Visitors", "First", "Last", "Example"];
  return [head, ...rows].map((row) => row.map(cell).join(",")).join("\r\n");
}
