// Hostname rules, as in internal/model/hosts.go.

/** Whether a certificate name covers a hostname. A wildcard stands for exactly one label. */
export function covers(certificateName: string, host: string): boolean {
  if (certificateName === host) return true;
  if (!certificateName.startsWith("*.") || host.startsWith("*.")) return false;
  return parent(host) === certificateName.slice(2);
}

/** The name to order for a host: a wildcard, so that the next site needs no new certificate. */
export function wildcardFor(host: string): string {
  if (host.startsWith("*.")) return host;
  // Only the names directly under a domain are worth a wildcard; *.com cannot be ordered.
  return parent(host).includes(".") ? `*.${parent(host)}` : host;
}

export const parent = (host: string): string => host.slice(host.indexOf(".") + 1);

export const isAddress = (host: string): boolean => /^[\d.]+$/.test(host) || host.includes(":");

/** Splits what people type into a list field, for names that can have spaces in them: one per line. */
export const lines = (text: string): string[] =>
  text
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

/** The same for everything else: one per line, or separated by commas or spaces. */
export const words = (text: string): string[] => text.split(/[\s,]+/).filter(Boolean);
