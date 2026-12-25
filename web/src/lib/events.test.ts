// How the events are put into words.
import { expect, test } from "vitest";
import type { FlowEvent } from "@/api/health";
import { findEvents, lasting, pageOf, toLines } from "./events";

const event = (part: Partial<FlowEvent> = {}): FlowEvent => ({
  id: 1,
  code: "SITE_DOWN",
  severity: "critical",
  kind: "sites",
  object: "s",
  name: "shop",
  message: "shop has no server that answers.",
  startedAt: 1_800_000_000,
  endedAt: 0,
  ...part,
});

test("lengths of time", () => {
  expect(lasting(20)).toBe("less than a minute");
  expect(lasting(300)).toBe("5 min");
  expect(lasting(3720)).toBe("1 h 2 min");
  expect(lasting(86_400 * 3 + 60)).toBe("3 d");
});

test("filters and links", () => {
  const all = [event(), event({ id: 2, endedAt: 5 }), event({ id: 3, code: "SERVER_DOWN", severity: "warning" })];
  const ids = (part: object) => findEvents(all, { words: "", open: false, severity: "", ...part }).map((e) => e.id);
  expect(ids({})).toEqual([1, 2, 3]);
  expect(ids({ open: true })).toEqual([1, 3]);
  expect(ids({ words: "SHOP server_down" })).toEqual([3]);
  expect(ids({ severity: "critical", open: true })).toEqual([1]);
  expect(pageOf(event())).toBe("/sites/s");
  expect(pageOf(event({ kind: "pools", object: "p 192.0.2.1:80" }))).toBe("/pools/p");
  expect(pageOf(event({ kind: "settings" }))).toBeUndefined();
});

test("an export has one object per line", () => {
  const lines = toLines([event(), event({ endedAt: 1_800_000_060 })]).split("\n");
  expect(lines).toHaveLength(2);
  expect(JSON.parse(lines[0] ?? "")).toMatchObject({ code: "SITE_DOWN", ended: null, object: "sites/s" });
});
