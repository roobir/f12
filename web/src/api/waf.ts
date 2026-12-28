// The attack filter in the configuration, as in internal/model/waf.go.
/** Keeps one firewall rule from looking at something that is fine on this site. */
export type Exclusion = {
  ruleId: number;
  /** What the rule must ignore, such as ARGS:comment; without it the rule is off. */
  target?: string;
  /** "exact" or "prefix"; without it the exception applies to every page. */
  pathKind?: string;
  path?: string;
  note?: string;
};
export type SiteWAF = {
  mode: "" | "learn" | "block";
  profileId?: string;
  exclusions?: Exclusion[];
  /** Apps whose normal requests look like attacks. */
  app?: "webdav" | "git";
};

export type WAFProfile = {
  id: string;
  name: string;
  paranoia: number;
  threshold: number;
  bodyKb: number;
  rejectLarger: boolean;
};
