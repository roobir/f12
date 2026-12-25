// The hints of the learning report.
import { expect, test } from "vitest";
import type { Finding, LearningReport } from "@/api/report";
import { create } from "./defaults";
import { decide, hintFor, isCovered, keyOf, stillBlocked, toCSV } from "./report";

const finding = (part: Partial<Finding> = {}): Finding => ({
  ruleId: 942100,
  target: "ARGS:q",
  pathKind: "exact",
  path: "/search",
  message: "SQL",
  severity: "critical",
  requests: 3,
  visitors: 1,
  local: false,
  first: 0,
  last: 1000,
  method: "GET",
  ...part,
});

test("hints follow who did it", () => {
  expect(hintFor(finding())).toBe("attack");
  expect(hintFor(finding({ local: true }))).toBe("normal");
  expect(hintFor(finding({ visitors: 9, last: 3 * 86_400_000 }))).toBe("unclear");
  expect(hintFor(finding({ visitors: 9, target: "REQUEST_FILENAME" }))).toBe("attack");
  expect(hintFor(finding({ local: true, fixed: true }))).toBe("attack");
});

test("a request passes only when everything in it is allowed", () => {
  const groups = [finding(), finding({ ruleId: 941100 })];
  const kinds = [
    { groups: [0], requests: 5 },
    { groups: [0, 1], requests: 2 },
    { groups: [-1, 0], requests: 1 },
  ];
  const report = { groups, kinds } as LearningReport;
  expect(stillBlocked(report, () => false)).toBe(8);
  expect(stillBlocked(report, (f) => f.ruleId === 942100)).toBe(3);
  expect(stillBlocked(report, () => true)).toBe(1);
});

test("choices become exceptions, once", () => {
  const site = create("sites").body;
  const f = finding();
  const next = decide(site, [f, finding({ ruleId: 1, fixed: true })], { [keyOf(f)]: "allow" }, "block");
  expect(next.waf.mode).toBe("block");
  expect(next.waf.exclusions).toHaveLength(1);
  expect(next.waf.exclusions?.[0]).toMatchObject({
    ruleId: 942100,
    target: "ARGS:q",
    pathKind: "exact",
    path: "/search",
  });
  expect(isCovered(next, f)).toBe(true);
  expect(decide(next, [f], { [keyOf(f)]: "allow" }, "block").waf.exclusions).toHaveLength(1);
});

test("a spreadsheet does not run what an attacker sent", () => {
  expect(toCSV([finding({ value: '=cmd|"x"' })], {})).toContain(`"'=cmd|""x"""`);
});
