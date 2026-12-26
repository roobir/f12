import { expect, test } from "vitest";
import type { ExamAnswer, ExamResult } from "@/api/exam";
import { letThrough, levelsOf, rowsOf, totalOf } from "./exam";

const answer = (id: string, kind: string, stopped: boolean, without = stopped): ExamAnswer => ({
  id,
  kind,
  about: id,
  method: "GET",
  path: "/",
  stopped,
  without,
  levels: [stopped, true],
  rules: [],
});
const result = {
  answers: [
    answer("a", "sql", true),
    answer("b", "sql", false, true),
    answer("c", "git", true),
    answer("d", "git", false),
  ],
} as ExamResult;

test("attacks and ordinary requests are counted apart", () => {
  expect(totalOf(result)).toEqual({ attacks: 2, stopped: 1, ordinary: 2, mistaken: 1 });
  expect(rowsOf(result.answers)[0]).toEqual({ kind: "sql", all: 2, stopped: 1, without: 2 });
  expect(levelsOf(result)[1]).toEqual({ attacks: 2, stopped: 2, ordinary: 2, mistaken: 2 });
  expect(letThrough(result).map((a) => a.id)).toEqual(["b"]);
});
