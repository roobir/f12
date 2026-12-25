// The kinds of keys for certificates, as in internal/certs.
import type { KeyKind } from "@/api/requests";

export const keyKinds: readonly (readonly [KeyKind, string])[] = [
  ["ecdsa-p256", "ECDSA P-256 (fast, for all current browsers)"],
  ["ecdsa-p384", "ECDSA P-384 (stronger, a little slower)"],
  ["rsa-2048", "RSA 2048 (for old clients)"],
  ["rsa-3072", "RSA 3072"],
  ["rsa-4096", "RSA 4096 (slow)"],
];

/** The short name. Certificates from before there was a choice have none, and are of the first kind. */
export const kindName = (kind: string): string =>
  (keyKinds.find(([id]) => id === (kind || "ecdsa-p256"))?.[1] ?? kind).replace(/ \(.*/, "");
