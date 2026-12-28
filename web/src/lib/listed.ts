// CrowdSec's reasons in words. It names what an address did like "crowdsecurity/http-probing" or "ssh:bruteforce".

const origins: Record<string, string> = {
  capi: "Community list",
  cscli: "Added by hand",
  "cscli-import": "Imported by hand",
  crowdsec: "Found by your CrowdSec",
  console: "Added in the CrowdSec console",
  appsec: "Found by your CrowdSec",
};
/** The first that matches counts. */
const deeds: readonly (readonly [RegExp, string])[] = [
  [/brute|slow-bf|-bf\b|credential|user-enum/, "guesses passwords"],
  [/cve|exploit|log4j|vpatch|backdoor|sqli|xss|traversal/, "attacks known weaknesses"],
  [/dos\b|flood/, "floods servers with requests"],
  [/crawl|bad-user-agent|scrap/, "crawls websites too fast"],
  [/http.*(prob|scan|sensitive|admin|wordpress)|web/, "scans websites"],
  [/scan|portscan|probing/, "scans for open servers"],
  [/spam/, "sends spam"],
];

/** Why an address is listed, or undefined if F12 does not know. */
export function describeListing({ origin, scenario }: { origin: string; scenario: string }): string | undefined {
  if (!origin && !scenario) return undefined;
  const key = origin.toLowerCase();
  const list = /^lists:?(.*)$/.exec(key);
  const who = list ? `List ${list[1] || "of a third party"}` : (origins[key] ?? (origin || "CrowdSec"));
  if (key.startsWith("cscli")) return who; // the text only repeats that
  const deed = deeds.find(([pattern]) => pattern.test(scenario.toLowerCase()))?.[1];
  return deed || scenario ? `${who}: ${deed ?? scenario}` : who;
}

/** A network of one address reads like the address. */
export const isOneAddress = (network: string): boolean => /^([\d.]+\/32|[\da-f:.]+\/128)$/i.test(network);

export const asNetwork = (address: string): string => `${address}/${address.includes(":") ? 128 : 32}`;
