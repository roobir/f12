// The systems below F12, as in internal/base.
import { useQuery } from "@tanstack/react-query";
import { get } from "./queries";

export type BasePackage = { name: string; from?: string; to: string; security?: boolean };
export type BaseJob = {
  command: string;
  started: number;
  /** Missing while it runs. */
  ended?: number;
  percent: number;
  doing?: string;
  log: string[];
  problem?: string;
};
export type BaseStatus = {
  system: string;
  checkedAt?: number;
  packages: BasePackage[];
  automatic: boolean;
  /** Services that still run on files that an update replaced. */
  stale?: string[];
  /** A container that still has the programs of a general system. */
  loose?: boolean;
  job?: BaseJob;
};
export type HostBase = {
  id: string;
  name: string;
  local: boolean;
  online: boolean;
  shares: boolean;
  /** Missing where F12 cannot update the system. */
  status?: BaseStatus;
};

/** "every" is in milliseconds; shorter while somebody follows a job. */
export const useBase = (every: number, enabled = true) => useQuery(get<HostBase[]>("base", { every, enabled }));
