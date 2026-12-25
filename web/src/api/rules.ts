// Answers about the rules of the attack filter.

/** A version of the attack filter's rules, compared to the one in use. */
export type RulePack = {
  version: string;
  source: "image" | "feed" | "file";
  changelog?: string;
  urgent?: boolean;
  added: number;
  removed: number;
  /** Exceptions for rules that this version no longer has. */
  gone: { site: string; ruleId: number }[];
};
export type RulesOnTrial = RulePack & {
  enforceAt: number;
  /** Lost rules that an administrator has accepted. */
  accepted: number[] | null;
  /** Requests that only this version would have blocked. */
  findings: number;
};
export type FilterRules = { active: RulePack; staged?: RulesOnTrial; kept: RulePack[]; problem?: string };
export type RulesOffer = { version?: string; changelog?: string; urgent?: boolean };
