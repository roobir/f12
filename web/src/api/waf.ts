// The attack filter in the configuration, as in internal/model/waf.go.
import type { PatchMode } from "./patches";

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
  mode: "" | "learn" | "block" | "patches";
  profileId?: string;
  exclusions?: Exclusion[];
  /** The ID of an app whose normal requests look like attacks. */
  app?: string;
  /** What virtual patches do on this site. Without it, the same as on all sites. */
  patches?: PatchMode;
  /** The list of what the app answers to, and what happens to everything else. */
  endpointsId?: string;
  endpoints?: "watch" | "block";
  /** Networks whose requests F12 writes down, without values, to suggest endpoints. */
  recordFrom?: string[];
};

export type WAFProfile = {
  id: string;
  name: string;
  paranoia: number;
  threshold: number;
  bodyKb: number;
  rejectLarger: boolean;
  /** What happens to attacks in base64; without it they are only reported. */
  decode?: "block" | "off";
};

/** What is normal for an app, as in internal/model/apps.go. */
export type App = {
  id: string;
  name: string;
  about?: string;
  /** The built-in app that this one is a copy of. */
  base?: string;
  methods?: string[];
  types?: string[];
  headers?: string[];
  parts: AppPart[];
};

/** Requests that get less searching. */
export type AppPart = {
  name: string;
  pathKind: "prefix" | "exact" | "regex";
  path: string;
  methods?: string[];
  types?: string[];
  headers?: string[];
  fileNames?: boolean;
  body?: boolean;
  fields?: string[];
  parameters?: string[];
  rules?: number[];
};
