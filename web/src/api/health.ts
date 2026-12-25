// How F12 itself is doing, and the event log.
export type Space = { used: number; total: number; own: number }; // bytes
export type FlowEvent = {
  id: number;
  /** Stable, so that other systems can filter by it, such as SITE_DOWN. */
  code: string;
  severity: "critical" | "warning" | "info"; // info: news, not a problem
  kind: string;
  object: string;
  name: string;
  message: string;
  startedAt: number;
  endedAt: number; // 0: goes on
};
export type Health = {
  /** Missing where the machine does not tell. */
  cpu?: { percent: number; own: number; cores: number };
  memory?: Space;
  disk?: Space;
  startedAt: number;
  database: "sqlite" | "postgres";
  saveProblem?: string;
  problems: FlowEvent[];
};
