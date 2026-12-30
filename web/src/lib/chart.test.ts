// The live figures behind the dashboard's chart, and its geometry.
import { expect, test } from "vitest";
import { fill, historyMillis, ofSite, remember, total } from "@/api/history";
import type { Sample } from "@/api/types";
import { area, line, niceTop, pieces } from "./chart";

const sample = (at: number, perSecond = 1, millis = 10): Sample => {
  const site = { perSecond, errorsPerSecond: 0.5, refusedPerSecond: 0, listedPerSecond: 0, millis };
  return {
    at,
    engineUp: true,
    listed: 0,
    sites: { a: site, b: { ...site, perSecond: 3 * perSecond, millis: 50 } },
    pools: null,
  };
};

test("all sites count, and busy ones weigh more in the response time", () => {
  expect(total(sample(1))).toEqual({ at: 1, requests: 4, errors: 1, millis: 40, sites: sample(1).sites });
  expect(total({ ...sample(1), sites: null })).toEqual({ at: 1, requests: 0, errors: 0, millis: 0, sites: {} });
});

test("the figures of one site leave out the others, and the time before it was live", () => {
  const before = total({ ...sample(1), sites: {} });
  const own = ofSite([before, total(sample(2))], "b").map(({ sites: _, ...figures }) => figures);
  expect(own).toEqual([{ at: 2, requests: 3, errors: 0.5, millis: 50 }]);
});

test("history drops old samples and ignores a repeated one", () => {
  const first = remember([], sample(1_000));
  expect(remember(first, sample(1_000))).toBe(first);
  expect(remember(first, sample(2_000)).map((p) => p.at)).toEqual([1_000, 2_000]);
  expect(remember(first, sample(1_000 + historyMillis)).map((p) => p.at)).toEqual([1_000 + historyMillis]);
  const later = remember([], sample(60_000));
  expect(remember(later, sample(59_000))).toBe(later);
  expect(remember(later, sample(10_000)).map((p) => p.at)).toEqual([10_000]); // the clock was set back
});

test("the line breaks where samples are missing", () => {
  const points = [0, 1_000, 2_000, 60_000, 61_000].map((at) => total(sample(at)));
  expect(pieces(points).map((p) => p.length)).toEqual([3, 2]);
  expect(pieces([])).toEqual([]);
});

test("the area closes at the floor", () => {
  const points = [0, 1].map((at) => total(sample(at)));
  expect(line(points, (p) => [p.at, 5])).toBe("M0.0 5.0C0.3 5.0 0.7 5.0 1.0 5.0");
  expect(area(points, (p) => [p.at, 5], 9)).toBe("M0.0 5.0C0.3 5.0 0.7 5.0 1.0 5.0L1.0 9L0.0 9Z");
  expect(area([], () => [0, 0], 9)).toBe("");
});

test("a smooth line stays between its points", () => {
  const values = [0, 0, 9, 1, 2, 8, 8, 3];
  const points = values.map((_, i) => total(sample(i * 1_000)));
  const drawn = line(points, (p) => [p.at, values[p.at / 1_000] ?? 0]);
  const parts = drawn.split("C").slice(1);
  expect(parts.length).toBe(values.length - 1);
  parts.forEach((part, i) => {
    const heights = part
      .split(" ")
      .map(Number)
      .filter((_, n) => n % 2 === 1);
    const ends = values.slice(i, i + 2);
    expect(Math.min(...heights)).toBeGreaterThanOrEqual(Math.min(...ends));
    expect(Math.max(...heights)).toBeLessThanOrEqual(Math.max(...ends));
  });
});

test("the scale ends just above the highest value", () => {
  expect([0, 1, 1.5, 7, 10, 11, 240, 601].map(niceTop)).toEqual([1, 1, 2, 10, 10, 20, 300, 1000]);
});

test("a page that opens starts with the minutes before it", () => {
  const moment = (at: number) => ({ at, sites: {} });
  const seen = remember([], sample(400_000));
  const past = [moment(10_000), moment(300_000), moment(395_000), moment(399_000)];
  expect(fill(seen, past).map((p) => p.at)).toEqual([300_000, 395_000, 400_000]);
  expect(fill([], past).map((p) => p.at)).toEqual([300_000, 395_000, 399_000]);
  expect(pieces(fill([], [moment(300_000), moment(305_100), moment(310_000)]))).toHaveLength(1);
});
