// Who gets the traffic, in the picture on the Hosts page.
import { expect, test } from "vitest";
import type { Host, Sample } from "@/api/types";
import { dotsOf, pictureOf } from "@/lib/traffic-picture";

const host = (part: Partial<Host>): Host => ({
  id: part.name || "local",
  name: "",
  group: "default",
  version: "1",
  lastSeen: 1,
  local: false,
  online: true,
  engineUp: true,
  address: "",
  state: "current",
  ...part,
});
const site = (perSecond: number) => ({
  perSecond,
  errorsPerSecond: 0,
  refusedPerSecond: 0,
  listedPerSecond: 0,
  millis: 1,
});
const sample = (part: Partial<Sample>): Sample => ({ at: 1, engineUp: true, listed: 0, sites: {}, pools: {}, ...part });
const address = "192.0.2.9";

test("a pair shows its address and who has it, also after a failover", () => {
  const pair = (here: boolean) => [
    host({ local: true, shared: { address, here }, online: here }),
    host({ name: "f12-2", shared: { address, here: !here } }),
  ];
  const live = sample({
    sites: { a: site(5) },
    hosts: {
      a: [
        { host: "", perSecond: 0, errorsPerSecond: 0 },
        { host: "f12-2", perSecond: 5, errorsPerSecond: 0 },
      ],
    },
  });
  expect(pictureOf(pair(true), live).stops.map((s) => s.role)).toEqual(["active", "standby"]);
  const after = pictureOf(pair(false), live);
  expect(after.shared).toBe(address);
  expect(after.stops.map((s) => [s.role, s.perSecond])).toEqual([
    ["away", 0],
    ["active", 5],
  ]);
});

test("a single host gets everything, and without figures nothing is made up", () => {
  const one = [host({ local: true })];
  expect(pictureOf(one, sample({ sites: { a: site(2), b: site(3) } })).perSecond).toBe(5);
  expect(pictureOf([host({ name: "edge" })], sample({ sites: { a: site(2) } })).stops[0]?.perSecond).toBe(2);
  expect(pictureOf(one, null).perSecond).toBeUndefined();
  expect(pictureOf([...one, host({ name: "x", shared: { address, here: true } })], null).shared).toBeUndefined();
});

test("dots follow the traffic, evenly, and stop without any", () => {
  expect([0, 0.2, 9, 99, 100_000].map((rate) => dotsOf(8, rate).size)).toEqual([0, 1, 3, 5, 8]);
  expect([...dotsOf(8, 3)].sort()).toEqual([0, 4]);
});
