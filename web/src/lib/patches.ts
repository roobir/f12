// What virtual patches do, and which ones to show. The first part repeats internal/model/patches.go.
import type { Patch, PatchChoices, PatchMode } from "@/api/patches";

export const patchModes: readonly (readonly [PatchMode, string])[] = [
  ["off", "Off"],
  ["watch", "Watch"],
  ["block", "Block"],
];

export const patchGroups: Record<string, string> = {
  business: "Business apps",
  wordpress: "WordPress",
  web: "Web servers and frameworks",
  development: "Development",
  network: "Network and remote access",
  home: "Home and media",
  ai: "AI",
  scan: "Files that must not be public",
};

export const modeOf = (p: Patch, choices: PatchChoices | undefined): PatchMode =>
  choices?.modes?.[p.id] ?? (p.caution && choices?.new === "block" ? "watch" : (choices?.new ?? "watch"));

/** Newest flaws first: "CVE-2026-1234" gives 2026.001234. Those without a number are always worth a look. */
export function age(p: Patch): number {
  const [, year, number] = /^CVE-(\d{4})-(\d+)$/.exec(p.id) ?? [];
  return year && number ? Number(year) + Number(number) / 1e8 : 9999;
}

/** The choices with one more decision for some patches. */
export const decide = (choices: PatchChoices | undefined, patches: Patch[], mode: PatchMode): PatchChoices => ({
  ...choices,
  modes: { ...choices?.modes, ...Object.fromEntries(patches.map((p) => [p.id, mode])) },
});

export type PatchFilter = { text: string; group: string; mode: string };

export function matching(patches: Patch[], choices: PatchChoices | undefined, f: PatchFilter): Patch[] {
  const words = f.text.toLowerCase().split(/\s+/).filter(Boolean);
  return patches.filter((p) => {
    const text = `${p.id} ${p.product} ${p.effect} ${p.about}`.toLowerCase();
    return (
      (!f.group || p.group === f.group) &&
      (!f.mode || modeOf(p, choices) === f.mode) &&
      words.every((word) => text.includes(word))
    );
  });
}
