// A host that carries traffic, as the control host describes it.
export type Host = {
  id: string;
  name: string;
  group: string;
  version: string;
  lastSeen: number;
  local: boolean;
  online: boolean;
  engineUp: boolean;
  address: string;
  state: "current" | "behind" | "rejected";
  problem?: string;
  /** What the administrator chose, and whether the host already does it. */
  standby?: boolean;
  away?: boolean;
  /** An address that it shares with another host, and whether it has it now. */
  shared?: { address: string; here: boolean };
  /** Its connection to this control host; missing for the control host itself and for hosts that are away. */
  link?: { since: number; silent: number; millis: number; missed: number };
};
