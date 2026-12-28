// Reading the result of a filter test: per kind, what is stopped, and what the exceptions and levels change.
import type { ExamAnswer, ExamResult } from "@/api/exam";

const attacks: Record<string, string> = {
  sql: "SQL (databases)",
  script: "Scripts in pages (XSS)",
  command: "Commands of the system",
  file: "Files and addresses",
  code: "Code: PHP, Java, Node.js, templates",
};
const ordinary: Record<string, string> = {
  "sign-in": "Signing in",
  search: "Searching",
  text: "Writing text",
  upload: "Uploads",
  app: "Apps and APIs",
  git: "Git",
  webdav: "Nextcloud and WebDAV",
};

export const isAttack = (a: ExamAnswer): boolean => a.kind in attacks;
export const kindTitle = (kind: string): string => attacks[kind] ?? ordinary[kind] ?? kind;
/** Whether the filter does what it should with a request. */
export const isRight = (a: ExamAnswer): boolean => a.stopped === isAttack(a);

export type Row = { kind: string; all: number; stopped: number; without: number };

export function rowsOf(answers: ExamAnswer[]): Row[] {
  const rows = new Map<string, Row>();
  for (const a of answers) {
    const row = rows.get(a.kind) ?? { kind: a.kind, all: 0, stopped: 0, without: 0 };
    row.all++;
    if (a.stopped) row.stopped++;
    if (a.without) row.without++;
    rows.set(a.kind, row);
  }
  return [...rows.values()];
}

export type Total = { attacks: number; stopped: number; ordinary: number; mistaken: number };

const total = (answers: ExamAnswer[], stopped: (a: ExamAnswer) => boolean): Total => {
  const bad = answers.filter(isAttack);
  const good = answers.filter((a) => !isAttack(a));
  return {
    attacks: bad.length,
    stopped: bad.filter(stopped).length,
    ordinary: good.length,
    mistaken: good.filter(stopped).length,
  };
};
export const totalOf = (r: ExamResult): Total => total(r.answers, (a) => a.stopped);
/** The same for each filter level, or nothing after a brief test. */
export const levelsOf = (r: ExamResult): Total[] =>
  (r.answers[0]?.levels ?? []).map((_, level) => total(r.answers, (a) => a.levels?.[level] ?? false));

/** Attacks that only pass because of the exceptions of the site. */
export const letThrough = (r: ExamResult): ExamAnswer[] =>
  r.answers.filter((a) => isAttack(a) && a.without && !a.stopped);

/** What the site does with attacks now: a filter that is learning only would stop them. */
export const verb = (mode: ExamResult["mode"]): string => (mode === "block" ? "stops" : "would stop");
