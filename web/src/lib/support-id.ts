// Support IDs, which visitors see when F12 keeps them out. A letter before the ID says what did; see internal/compile/blocked.go.

const reasons: Record<string, string> = {
  L: "The visitor's address is on the list of CrowdSec.",
  A: "The visitor's address is not in the allowed networks of the site or rule, or the person is not in an allowed group.",
  R: "A rule of the site denies this address.",
  T: "The visitor sent more requests than the limit of the site or rule allows.",
};

const pattern = /^\s*(?:([a-z])-)?([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})\s*$/i;

export type SupportId = {
  id: string;
  /** Known without a stored request. Missing for the attack filter, which stores what it blocks. */
  reason?: string;
  /** CrowdSec was the reason, and F12 keeps some of these requests. */
  listed?: boolean;
};

export function readSupportId(text: string): SupportId | undefined {
  const [, mark, id] = pattern.exec(text) ?? [];
  if (!id) return undefined;
  if (!mark) return { id: id.toLowerCase() };
  const reason = reasons[mark.toUpperCase()];
  if (!reason) return undefined;
  return { id: id.toLowerCase(), reason, ...(mark.toUpperCase() === "L" && { listed: true }) };
}

export const pathToSupportId = (text: string): string => `/attacks?id=${encodeURIComponent(text.trim())}`;
