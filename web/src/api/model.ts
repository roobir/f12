// The configuration objects, field for field as in internal/model.
import type { CrowdSec } from "./crowdsec";
import type { EndpointList } from "./endpoints";
import type { IdentityProvider, SiteSignIn } from "./identity";
import type { PatchChoices } from "./patches";
import type { App, SiteWAF, WAFProfile } from "./waf";

export type { Endpoint, EndpointBody, EndpointList, Parameter } from "./endpoints";
export type { App, AppPart, Exclusion, SiteWAF, WAFProfile } from "./waf";

export type MemberState = "enabled" | "drain" | "offline";
export type Member = { address: string; port: number; weight: number; group: number; state: MemberState };

export type Pool = {
  id: string;
  name: string;
  algorithm: string;
  members: Member[];
  minActive: number;
  monitorId?: string;
  persistence: {
    kind: string;
    cookieName?: string;
    ttlSecs?: number;
    sameSite?: string;
    header?: string;
    encrypted?: boolean;
  };
  upstreamTls: { enabled: boolean; verify: boolean; sni?: string; caPem?: string };
  limits: { maxConnections: number; maxPending: number; maxRetries: number; connectTimeoutSecs: number };
  outlier: { enabled: boolean; errors: number; ejectSecs: number; maxEjectPercent: number };
  http2: boolean;
};

export type Monitor = {
  id: string;
  name: string;
  kind: string;
  method?: string;
  path?: string;
  host?: string;
  statuses?: string;
  contains?: string;
  intervalSecs: number;
  timeoutSecs: number;
  rise: number;
  fall: number;
};

/** How many requests one visitor may send in a time. */
export type Limit = { requests: number; seconds: number };

export type Rule = {
  name: string;
  pathKind: string;
  path: string;
  method?: string;
  headerName?: string;
  headerValue?: string;
  allowFrom?: string[];
  /** Replaces the limit of the site, and counts on its own. */
  limit?: Limit;
  /** Needs no sign-in, although the site does. */
  open?: boolean;
  action: string;
  poolId?: string;
  canaryPoolId?: string;
  canaryPercent?: number;
  redirectTo?: string;
  pathRewrite?: string;
  setHeaders?: Record<string, string>;
  removeHeaders?: string[];
};

export type Site = {
  id: string;
  name: string;
  enabled: boolean;
  kind: string;
  hostnames: string[];
  port?: number;
  poolId: string;
  rewriteId?: string;
  tlsId?: string;
  allowHttp: boolean;
  idleSecs: number;
  allowFrom: string[];
  limit?: Limit;
  signIn?: SiteSignIn;
  /** Also lets addresses in that CrowdSec lists. */
  anyReputation?: boolean;
  maintenance: boolean;
  rules: Rule[];
  /** Host groups that serve the site; none means the default group. */
  groups?: string[];
  waf: SiteWAF;
  /** In the order in which they run. */
  scriptIds?: string[];
};

export type Rewrite = {
  id: string;
  name: string;
  match: string;
  to: string;
  regex: boolean;
  origin: boolean;
  location: boolean;
  cookies: boolean;
};

export type Script = {
  id: string;
  name: string;
  source: string;
  /** Answers with an error if the script fails; otherwise the request goes on. */
  refuse: boolean;
};

export type TLSProfile = {
  id: string;
  name: string;
  minVersion: string;
  ciphers?: string[];
  hstsSecs: number;
  clientCaPem?: string;
};

export type Settings = {
  trustedProxies: string[];
  http3: boolean;
  publicHttpsPort: number;
  tryForSecs?: number;
  crowdSec?: CrowdSec;
  patches?: PatchChoices;
};

export type Bodies = {
  sites: Site;
  pools: Pool;
  monitors: Monitor;
  rewrites: Rewrite;
  tls: TLSProfile;
  waf: WAFProfile;
  apps: App;
  endpoints: EndpointList;
  scripts: Script;
  identity: IdentityProvider;
  settings: Settings;
};
export type Kind = keyof Bodies;

/** One stored object. Version 0 creates it; any other value must match what is stored. */
export type Stored<K extends Kind = Kind> = { kind: K; id: string; version: number; body: Bodies[K] };
