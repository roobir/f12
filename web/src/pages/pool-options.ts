// The choices a pool offers, in the words of the interface.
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
  ["source", "Client address"],
  ["header", "Request header"],
] as const;

export const sameSite = [
  ["", "Not set"],
  ["Lax", "Lax"],
  ["Strict", "Strict"],
  ["None", "None"],
] as const;
