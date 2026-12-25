// What a version of the filter rules would change.
import type { RulePack } from "@/api/rules";
import { count } from "./utils";

/** Rules that have exceptions here, and are gone in this version. */
export const missing = (pack: RulePack): number[] => [...new Set(pack.gone.map((g) => g.ruleId))];

export const difference = ({ added, removed }: RulePack): string =>
  `${count(added, "rule is", "rules are")} new and ${count(removed, "rule is", "rules are")} gone; others may have changed.`;
