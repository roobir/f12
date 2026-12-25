// What the attack filter found while a site was learning, ready to be decided.
import type { Exclusion } from "./model";

export type Finding = Exclusion & {
  message: string;
  severity: string;
  requests: number;
  visitors: number;
  /** Some came from private addresses, so probably from people one knows. */
  local: boolean;
  first: number; // milliseconds
  last: number;
  value?: string;
  method: string;
  /** F12 cannot make an exception for it. */
  fixed?: boolean;
};
export type LearningReport = {
  requests: number;
  visitors: number;
  first: number;
  last: number;
  lost: number;
  groups: Finding[];
  /** Requests by the groups that they matched; -1 is a group that is not listed. */
  kinds: { groups: number[]; requests: number }[];
  hidden: number;
};
