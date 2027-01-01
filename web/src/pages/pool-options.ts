// The choices a pool offers, in the words of the interface.
import type { Pool } from "@/api/model";

export const algorithms = [
  ["round_robin", "Round robin"],
  ["least_request", "Least requests"],
  ["ring_hash", "Ring hash"],
  ["maglev", "Maglev"],
  ["random", "Random"],
] as const;

export const memberStates = [
  ["enabled", "Enabled"],
  ["drain", "Draining: no new visitors"],
  ["offline", "Forced offline"],
] as const;

export const persistence = [
  ["", "None"],
  ["cookie", "Cookie"],
  ["encrypted", "Encrypted cookie"],
  ["source", "Client address"],
  ["header", "Request header"],
] as const;

/** An encrypted cookie is a cookie with a switch, so that an older F12 still keeps visitors on their server. */
export const persistenceChoice = (p: Pool["persistence"]): string =>
  p.kind === "cookie" && p.encrypted ? "encrypted" : p.kind;

export const sameSite = [
  ["", "Not set"],
  ["Lax", "Lax"],
  ["Strict", "Strict"],
  ["None", "None"],
] as const;
