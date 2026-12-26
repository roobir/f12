// Testing the filter of a site inside F12; the app gets nothing of it. As in internal/waf/exam.
import { useQuery } from "@tanstack/react-query";
import { call } from "./client";
import type { SiteWAF } from "./model";
import { get } from "./queries";

export type ExamAnswer = {
  id: string;
  kind: string;
  about: string;
  method: string;
  path: string;
  headers?: Record<string, string>;
  body?: string;
  stopped: boolean;
  /** Whether it is stopped without the exceptions of the site. */
  without: boolean;
  /** The same for each filter level, from 1 to 4; missing in a brief test. */
  levels?: boolean[];
  rules: number[] | null;
};
export type ExamResult = {
  site: string;
  profile: string;
  version: string;
  rules: string;
  at: number;
  level: number;
  threshold: number;
  bodyKb: number;
  mode: SiteWAF["mode"];
  answers: ExamAnswer[];
  millis: number;
};
export type RuleCount = { id: number; message: string; requests: number };

export const examine = (site: string, brief = false): Promise<ExamResult> =>
  call("POST", `attacks/test/${site}${brief ? "?brief=1" : ""}`);
/** The rules that found the most on a site in 24 hours. */
export const useTopRules = (site: string) => useQuery(get<RuleCount[]>(`attacks/rules/${site}`, { every: 30_000 }));
