// Control hosts that share a database, and the answer that lists all hosts.
import type { Host } from "./types";

/** One of several control hosts on the same database. */
export type ControlHost = { name: string; version: string; active: boolean; online: boolean; seenAt: number };

export type HostList = {
  hosts: Host[];
  invited: { name: string; group: string; expiresAt: number }[];
  control: ControlHost[];
};
