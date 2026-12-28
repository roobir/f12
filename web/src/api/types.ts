// Answers of the administration API that are not configuration objects.

export type Role = "admin" | "operator" | "auditor" | "reader";
export type View = "quick" | "enterprise";
export type User = {
  id: string;
  name: string;
  role: Role;
  view: View;
  /** When a password that someone else handed out stops working; 0 for an own password. */
  temporaryUntil: number;
  /** Signing in takes a one-time code. */
  secondFactor: boolean;
  /** Signs in with a provider, which also decides on the role. */
  external: boolean;
  createdAt: number;
  lastSignIn: number; // 0: never
};
/** One's own one-time codes. While they are off, every answer brings a new secret for an app. */
export type SecondFactor = { on: boolean; recoveryLeft: number; secret?: string; address?: string };
/** The server shows these only once. */
export type RecoveryCodes = { recovery: string[] };
/** A new temporary password. The server shows it only once. */
export type Handover = { name: string; password: string; until: number };

/** What an export of an installation holds. */
export type BundleSummary = {
  version: string;
  createdAt: number;
  sites: string[];
  pools: string[];
  certificates: string[];
  provider: string;
};

export type Problem = { kind: string; id: string; field: string; message: string };

export type Snapshot = { seq: number; sha256: string; author: string; comment: string; createdAt: number };
export type Change = {
  kind: string;
  id: string;
  name: string;
  what: "added" | "changed" | "removed";
  /** What differs in a changed object. */
  fields?: string[];
};

export type LauncherStatus = {
  image: string;
  engine: string;
  running: string;
  fromImage: boolean;
  onTrial: boolean;
  updatesOff?: string;
  alert?: { version: string; instead: string; reason: string; at: string };
};
export type Status = {
  snapshot: Snapshot;
  problem?: string;
  engineUp: boolean;
  version: string;
  /** The versions of Envoy and the attack filter, as in lib/engine.ts. */
  engine?: string;
  launcher?: LauncherStatus;
  /** False on a control host that leaves all traffic to others. */
  localEngine: boolean;
  /** False where F12 runs without the firewall rules, as in development. */
  attackFilter: boolean;
  hostsDown?: string[];
  hostsFailed?: string[];
  crowdSecProblem?: string;
  /** What the last look for new versions found. */
  offer?: Offer;
  looksForUpdates: boolean;
};

export type { Host } from "./host";
/** Lets one host join. The server shows it only once. */
export type JoinCode = { name: string; code: string; until: number };
export type Offer = {
  running: string;
  install?: string;
  changelog?: string;
  /** A version that needs a new container image. */
  image?: string;
  /** A newer version closes a security problem; so does one that needs a new image. */
  security?: boolean;
  imageSecurity?: boolean;
  /** When F12 last asked. */
  checkedAt: number;
};

export type Certificate = {
  id: string;
  names: string[];
  source: "acme" | "import" | "request" | "own" | "self";
  status: "pending" | "ready";
  /** What F12 orders it with; empty for the usual kind. */
  keyKind: string;
  /** A request for this certificate waits for the answer of an authority. */
  requested: boolean;
  notAfter: number;
  lastError: string;
  failures: number;
  retryAt: number;
  /** Live sites with a name that it covers. */
  sites: { id: string; name: string }[];
};
export type AuditEntry = { id: number; at: number; actor: string; client: string; action: string; target: string };

/** A request that the attack filter blocked, or would have blocked while learning. */
export type Attack = {
  id: number;
  /** The host that saw it; missing for the control host itself. */
  node?: string;
  at: number; // milliseconds
  site: string;
  request: string;
  client: string;
  host: string;
  method: string;
  path: string;
  blocked: boolean;
  score: number;
  rules: AttackRule[];
  dropped?: number;
};
export type AttackRule = { id: number; message: string; severity: string; target?: string; value?: string };
export type AttackCount = { site: string; blocked: number; learned: number; dropped: number };

export type LiveMember = {
  host: string;
  address: string;
  state: "healthy" | "unchecked" | "draining" | "offline" | "failed";
  active: number;
  /** Why its health check fails, as the end of a sentence, if that is known. */
  problem?: string;
  /** The hosts that cannot use it, if others can. An empty name is the control host. */
  failedOn?: string[];
};
export type LiveSite = {
  /** The last requests all ended with 502, 503 or 504. */
  failing?: boolean;
  perSecond: number;
  errorsPerSecond: number;
  refusedPerSecond: number;
  listedPerSecond: number;
  millis: number;
};
export type Sample = {
  at: number;
  engineUp: boolean;
  /** Requests from addresses that CrowdSec lists, since the proxy started. */
  listed: number;
  sites: Record<string, LiveSite> | null;
  pools: Record<string, LiveMember[]> | null;
  /** Who carries each site. Missing with a single host. An empty name is the control host itself. */
  hosts?: Record<string, LiveShare[]>;
};
export type LiveShare = { host: string; perSecond: number; errorsPerSecond: number };
