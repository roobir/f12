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
  /** The last look did not find it any more; F12 waits a little before it calls it over. */
  fading?: boolean;
};
export type Health = {
  /** Missing where the machine does not tell. */
  cpu?: { percent: number; own: number; cores: number };
  memory?: Space;
  disk?: Space;
  processes?: { name: "proxy" | "f12" | "launcher"; cpu: number; memory: number }[]; // percent of one processor, bytes
  network?: { in: number; out: number }; // bytes per second
  parts?: { name: string; size: number }[];
  connections?: number;
  startedAt: number;
  database: "sqlite" | "postgres";
  saveProblem?: string;
  problems: FlowEvent[];
};
