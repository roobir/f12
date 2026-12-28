// Trying a health check on the servers of a pool, before anything is published.
import { call } from "./client";
import type { Monitor } from "./model";

export type CheckResult = {
  server: string;
  /** Why the check would fail, as the end of a sentence. Missing if it works. */
  problem?: string;
  /** The HTTP answer, if there was one. */
  status?: number;
  millis: number;
};

export const tryCheck = (poolId: string, monitor: Monitor): Promise<CheckResult[]> =>
  call<CheckResult[]>("POST", "monitors/try", { poolId, monitor });
