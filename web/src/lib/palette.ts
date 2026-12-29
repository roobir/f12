// What the quick search finds: pages, and everything that has a name.
import type { Draft } from "@/api/queries";
import type { Role, View } from "@/api/types";
import { sections } from "./nav";

export type Entry = { label: string; about: string; path: string; words: string };

const kinds = [
  ["pools", "Pool"],
  ["monitors", "Health monitor"],
  ["rewrites", "Host rewrite"],
  ["scripts", "Script"],
  ["apps", "App"],
  ["endpoints", "Endpoints"],
  ["tls", "TLS profile"],
  ["waf", "Filter profile"],
  ["identity", "Sign-in provider"],
] as const;

/** Other words for a page. */
const also: Record<string, string> = {
  "/appearance": "colours colors theme dark light",
  "/about": "version licence license help documentation",
  "/endpoints": "openapi swagger api schema allowed urls positive security",
  "/syslog": "siem log export splunk forward",
  "/system": "update password export import",
};

export function entries(draft: Draft | undefined, view: View | undefined, role: Role | undefined): Entry[] {
  const entry = (label: string, about: string, path: string, more = ""): Entry => ({
    label,
    about,
    path,
    words: `${label} ${about} ${more}`.toLowerCase(),
  });
  const pages = sections(view, role).flatMap((s) =>
    s.pages.map(([path, label]) => entry(label, s.label === label ? "Page" : s.label, path, also[path])),
  );
  if (!draft) return pages;
  const sites = draft.sites.map((s) =>
    entry(s.body.name, s.body.hostnames[0] ?? "Site", `/sites/${s.id}`, `site ${s.body.hostnames.join(" ")}`),
  );
  const others = kinds.flatMap(([kind, label]) =>
    draft[kind].map((o) => entry(o.body.name, label, `/${kind}/${o.id}`)),
  );
  return [...sites, ...pages, ...(view === "enterprise" ? others : [])];
}

const most = 12;

/** Every word has to be there. Names that start with what was typed come first. */
export function find(all: Entry[], typed: string): Entry[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  const place = (e: Entry): number => (e.label.toLowerCase().startsWith(words[0] ?? "") ? 0 : 1);
  return all
    .filter((e) => words.every((w) => e.words.includes(w)))
    .toSorted((a, b) => place(a) - place(b))
    .slice(0, most);
}
