// Names for what changed in an object, as its page calls it.
const names: Record<string, string> = {
  allowFrom: "allowed networks",
  allowHttp: "plain HTTP",
  anyReputation: "CrowdSec",
  bodyKb: "inspected size",
  crowdSec: "CrowdSec",
  hstsSecs: "HSTS",
  http2: "HTTP/2",
  http3: "HTTP/3",
  idleSecs: "idle timeout",
  members: "servers",
  monitorId: "health monitor",
  poolId: "pool",
  publicHttpsPort: "HTTPS port",
  rewriteId: "host rewrite",
  scriptIds: "scripts",
  signIn: "sign-in",
  tlsId: "TLS profile",
  trustedProxies: "trusted proxies",
  tryForSecs: "trial time",
  upstreamTls: "TLS to the servers",
  waf: "attack filter",
};

/** "hostnames, attack filter" for the fields of a change. An unknown one is split into its words. */
export const describeFields = (fields: string[]): string =>
  fields.map((f) => names[f] ?? f.replace(/([A-Z])/g, " $1").toLowerCase()).join(", ");
