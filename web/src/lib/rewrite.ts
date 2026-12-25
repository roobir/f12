// What a host rewrite does to a request and its answer, for the preview. The proxy itself uses
// internal/model/hosts.go and plugins/rewrite/rewrite.lua; this follows both.
import type { Rewrite } from "@/api/model";

const literal = (text: string): string => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** The name the app sees, or null if the rewrite does not apply to this name. */
export function toApp(r: Rewrite, host: string): string | null {
  const wildcard = r.match.startsWith("*.");
  let pattern: RegExp;
  try {
    if (r.regex) pattern = new RegExp(r.match);
    else if (wildcard) pattern = new RegExp(`^(.*)\\.${literal(r.match.slice(2))}$`);
    else pattern = new RegExp(`^${literal(r.match)}$`);
  } catch {
    return null; // still being typed
  }
  const found = r.match && r.to ? pattern.exec(host) : null;
  if (!found) return null;
  const to = r.regex ? r.to : wildcard ? `$1.${r.to.replace(/^\*\./, "")}` : r.to;
  const filled = to.replace(/\$(\d)/g, (_, n: string) => found[Number(n)] ?? "");
  return host.slice(0, found.index) + filled + host.slice(found.index + found[0].length);
}

export type Example = { visitor: string; app: string };

/** A name to show the effect with: one of a site if it fits, otherwise one made up from the rewrite. */
export function example(r: Rewrite, hosts: string[] = []): Example | null {
  const guess = r.regex ? "" : r.match.replace(/^\*\./, "app.");
  for (const visitor of [...hosts.map((h) => h.replace(/^\*\./, "app.")), guess]) {
    const app = visitor && toApp(r, visitor);
    if (app) return { visitor, app };
  }
  return null;
}

/** What people usually get wrong, in the order in which they should fix it. */
export function advice(r: Rewrite): string | null {
  if (!r.match || !r.to) return null;
  if (!r.regex && r.match.startsWith("*.") !== r.to.startsWith("*."))
    return "Use *. on both sides or on neither: the star stands for the same name in both.";
  if (/^[a-z]+:\/\//i.test(r.to) || /[/:]/.test(r.regex ? "" : r.to))
    return "Enter only a name here. The address and the port of the server belong in the pool.";
  if (r.match === r.to) return "Both names are the same, so this rewrite does nothing.";
  return null;
}
