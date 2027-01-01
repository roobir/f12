// Words for what the attack filter found, and the exceptions that can be made for it.
import type { Exclusion, Site } from "@/api/model";
import type { Attack, AttackRule } from "@/api/types";

const places: Record<string, string> = {
  ARGS: "parameter",
  ARGS_GET: "parameter",
  ARGS_POST: "form field",
  ARGS_NAMES: "name of a parameter",
  ARGS_GET_NAMES: "name of a parameter",
  ARGS_POST_NAMES: "name of a form field",
  REQUEST_COOKIES: "cookie",
  REQUEST_COOKIES_NAMES: "name of a cookie",
  REQUEST_HEADERS: "header",
  REQUEST_FILENAME: "path",
  REQUEST_URI: "address",
  REQUEST_BODY: "request body",
  FILES: "name of an uploaded file",
  XML: "XML document",
};

/** "ARGS_POST:comment" reads: form field "comment". */
export function describeTarget(target: string): string {
  const [collection = "", ...name] = target.split(":");
  const place = places[collection] ?? collection;
  return name.length > 0 ? `${place} "${name.join(":")}"` : place;
}

export function describeExclusion({ ruleId, target, pathKind, path }: Exclusion): string {
  const what = target ? `ignores the ${describeTarget(target)}` : "is off";
  const where = pathKind === "exact" ? ` on ${path}` : pathKind === "prefix" ? ` below ${path}` : " on every page";
  return `Rule ${ruleId} ${what}${where}`;
}

/** Virtual patches have these numbers, see internal/patch. They can only be switched off as a whole. */
export const isPatch = (id: number): boolean => id >= 500000 && id < 600000;

/** What a list of endpoints found, see internal/waf/endpoint_rules.go. The list decides, so there is no exception for it. */
export const isEndpoint = (id: number): boolean => id >= 600000 && id < 896000;

/** Rules that only add up the score of the others cannot be excluded: that would stop the filter. */
export const canAllow = ({ id }: AttackRule): boolean =>
  isPatch(id) ||
  (id >= 200002 && id <= 200009) ||
  id === 200014 ||
  id === 200015 ||
  id === 200016 ||
  (id >= 200030 && id <= 200041) ||
  (id >= 910000 && id < 949000);

/** What decided: the first rule that says something about the request itself. */
export const headline = ({ rules }: Attack): string =>
  (rules.find((r) => canAllow(r) || isEndpoint(r.id)) ?? rules[0])?.message ?? "Blocked";

const same = (a: Exclusion, b: Exclusion): boolean =>
  (["ruleId", "target", "pathKind", "path"] as const).every((key) => (a[key] || undefined) === (b[key] || undefined));

/** Whether the site already has an exception for what this rule found in this request. */
export const isAllowed = (site: Site, event: Attack, rule: AttackRule): boolean =>
  (site.waf.exclusions ?? []).some(
    (e) =>
      e.ruleId === rule.id &&
      (!e.target || e.target === rule.target) &&
      (!e.pathKind || (e.pathKind === "exact" ? event.path === e.path : event.path.startsWith(e.path ?? ""))),
  );

/** The site with one more exception. */
export function withExclusion(site: Site, added: Exclusion): Site {
  const kept = (site.waf.exclusions ?? []).filter((e) => !same(e, added));
  return { ...site, waf: { ...site.waf, exclusions: [...kept, added] } };
}
