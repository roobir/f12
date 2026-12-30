// A complete object of every kind. New objects start from it, and stored ones are laid over it,
// because older versions of F12 may have saved them without the newest fields.
import type { AppPart, Bodies, Kind, Member, Rule, Stored } from "@/api/model";
import { blank } from "./scripts";

export const newMember = (): Member => ({ address: "", port: 80, weight: 1, group: 0, state: "enabled" });

export const newRule = (): Rule => ({ name: "", pathKind: "prefix", path: "/", action: "pool" });

export const newPart = (): AppPart => ({ name: "", pathKind: "prefix", path: "/" });

export function defaults(): Bodies {
  return {
    sites: {
      id: "",
      name: "",
      enabled: true,
      kind: "http",
      hostnames: [],
      poolId: "",
      allowHttp: false,
      idleSecs: 0,
      allowFrom: [],
      maintenance: false,
      rules: [],
      waf: { mode: "" },
    },
    pools: {
      id: "",
      name: "",
      algorithm: "round_robin",
      members: [newMember()],
      minActive: 0,
      persistence: { kind: "" },
      upstreamTls: { enabled: false, verify: true },
      limits: { maxConnections: 0, maxPending: 0, maxRetries: 0, connectTimeoutSecs: 0 },
      outlier: { enabled: false, errors: 5, ejectSecs: 30, maxEjectPercent: 50 },
      http2: false,
    },
    monitors: {
      id: "",
      name: "",
      kind: "http",
      path: "/",
      statuses: "200-399",
      intervalSecs: 10,
      timeoutSecs: 3,
      rise: 2,
      fall: 3,
    },
    rewrites: { id: "", name: "", match: "", to: "", regex: false, origin: true, location: true, cookies: true },
    tls: { id: "", name: "", minVersion: "1.2", hstsSecs: 0 },
    waf: { id: "", name: "", paranoia: 1, threshold: 5, bodyKb: 128, rejectLarger: false },
    apps: { id: "", name: "", parts: [newPart()] },
    endpoints: { id: "", name: "", endpoints: [], tracking: true },
    scripts: { id: "", name: "", source: blank, refuse: false },
    identity: {
      id: "",
      name: "",
      issuer: "",
      clientId: "",
      authorizationUrl: "",
      tokenUrl: "",
      keysUrl: "",
      scopes: ["profile", "email", "groups"],
      groupsClaim: "groups",
    },
    settings: { trustedProxies: [], http3: true, publicHttpsPort: 443, tryForSecs: 10 },
  };
}

/** Starts a new object with its own ID. New sites learn; stored ones without a filter keep it off. */
export function create<K extends Exclude<Kind, "settings">>(kind: K, body: Partial<Bodies[K]> = {}): Stored<K> {
  const id = crypto.randomUUID();
  const start = kind === "sites" ? { waf: { mode: "learn" } } : {};
  return { kind, id, version: 0, body: { ...defaults()[kind], ...start, ...body, id } };
}

/** Fills in what a stored object lacks. Go writes empty lists as null. */
export function complete<K extends Kind>(object: Stored<K>): Stored<K> {
  const known = Object.entries(object.body).filter(([, value]) => value !== null);
  return { ...object, body: { ...defaults()[object.kind], ...Object.fromEntries(known) } as Bodies[K] };
}
