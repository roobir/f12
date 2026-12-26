// Whether a site is up: only what the proxy reports counts.
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { LiveMember, Sample } from "@/api/types";
import { defaults } from "./defaults";
import { byNeed, conditionOf, isDown, isUp } from "./site-view";

const site: Site = { ...defaults().sites, id: "s", poolId: "p" };
const members = [1, 2].map((n) => ({
  address: `192.0.2.${n}`,
  port: 80,
  weight: 1,
  group: 0,
  state: "enabled" as const,
}));
const pool = { kind: "pools" as const, id: "p", version: 1, body: { ...defaults().pools, id: "p", members } };
const draft = { sites: [], pools: [pool], rewrites: [] } as unknown as Draft;
const live = (engineUp: boolean, ...states: LiveMember["state"][]): Sample => ({
  at: 1,
  engineUp,
  listed: 0,
  sites: {},
  pools: {
    p: states.map((state, i) => ({ host: `192.0.2.${i + 1}`, address: `192.0.2.${i + 1}:80`, state, active: 0 })),
  },
});

test.each([
  ["one server left", live(true, "failed", "healthy"), true, false],
  ["all servers failed", live(true, "failed", "failed"), false, true],
  ["no proxy runs", live(false), false, true],
  ["one server is not checked", live(true, "failed", "unchecked"), false, false],
  ["not published yet", live(true), false, false],
  ["no connection to F12", null, false, false],
])("%s", (_, sample, up, down) => {
  expect(isUp(site, draft, sample)).toBe(up);
  expect(isDown(site, draft, sample)).toBe(down);
});

test("a site whose visitors only get errors is down, whatever its servers say", () => {
  for (const state of ["healthy", "unchecked"] as const) {
    const traffic = {
      perSecond: 0,
      errorsPerSecond: 0,
      refusedPerSecond: 0,
      listedPerSecond: 0,
      millis: 0,
      failing: true,
    };
    const sample = { ...live(true, state), sites: { s: traffic } };
    expect(conditionOf(site, draft, sample)).toBe("down");
  }
});

test("a server that nobody checks is not called healthy", () => {
  expect(conditionOf(site, draft, live(true, "unchecked"))).toBe("unchecked");
});

test("a site that is off or in maintenance is not down", () => {
  expect(isDown({ ...site, enabled: false }, draft, live(false))).toBe(false);
  expect(isDown({ ...site, maintenance: true }, draft, live(false))).toBe(false);
});

test("what needs somebody comes first", () => {
  const stored = (id: string, part: Partial<Site>) => ({
    kind: "sites" as const,
    id,
    version: 1,
    body: { ...site, id, name: id, ...part },
  });
  const sites = [
    stored("off", { enabled: false }),
    stored("fine", { poolId: "good" }),
    stored("closed", { maintenance: true }),
    stored("broken", {}),
  ];
  const good = { ...pool, id: "good", body: { ...pool.body, id: "good" } };
  const both = { ...draft, pools: [pool, good] } as Draft;
  const now = live(true, "failed", "failed");
  const sample = { ...now, pools: { ...now.pools, good: live(true, "healthy").pools?.p ?? [] } };
  expect(byNeed(sites, both, sample).map((s) => s.id)).toEqual(["broken", "closed", "fine", "off"]);
  expect(conditionOf(site, both, null)).toBe("unknown");
});
