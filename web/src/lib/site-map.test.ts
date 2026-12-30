// What the picture of a site shows.
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import { defaults } from "./defaults";
import { mapOf } from "./site-map";

const member = (address: string, group: number) => ({ address, port: 80, weight: 1, group, state: "enabled" as const });
const site: Site = { ...defaults().sites, id: "s", name: "s", hostnames: ["a.example.com"], poolId: "p" };
const pool = { ...defaults().pools, id: "p", name: "web", members: [member("one", 0), member("two", 1)] };
// biome-ignore lint/suspicious/noExplicitAny: only the parts that count
const draft = { settings: [], waf: [], rewrites: [], pools: [{ id: "p", body: pool }] } as any;
const live = (...states: string[]) =>
  ({
    at: 1,
    engineUp: true,
    listed: 0,
    sites: { s: { perSecond: 12, errorsPerSecond: 0, refusedPerSecond: 0, listedPerSecond: 0, millis: 1 } },
    pools: {
      p: states.map((state, i) => ({ host: ["one", "two", "three"][i], address: `192.0.2.${i}:80`, state, active: 0 })),
    },
    // biome-ignore lint/suspicious/noExplicitAny: the same
  }) as any;

test("a standby server gets requests once the active one fails", () => {
  const good = mapOf(site, draft, live("healthy", "healthy"), []);
  expect(good.stops.at(-1)?.about).toBe("Active and standby");
  expect(good.servers.map((s) => [s.about, s.used])).toEqual([
    ["Active, healthy", true],
    ["Standby, healthy", false],
  ]);
  expect(mapOf(site, draft, live("failed", "healthy"), []).servers.map((s) => s.used)).toEqual([false, true]);
});

test("the standby helps while too few active servers work", () => {
  const members = [member("one", 0), member("two", 0), member("three", 1)];
  const need = { ...draft, pools: [{ id: "p", body: { ...pool, minActive: 2, members } }] };
  const used = (...states: string[]) => mapOf(site, need, live(...states), []).servers.map((s) => s.used);
  expect(used("healthy", "healthy", "healthy")).toEqual([true, true, false]);
  expect(used("healthy", "failed", "healthy")).toEqual([true, false, true]);
});

test("only what a site uses becomes a box, in the order of the proxy", () => {
  const names = (part: Partial<Site>) => mapOf({ ...site, ...part }, draft, null, []).stops.map((s) => s.id);
  expect(names({ waf: { mode: "" } })).toEqual(["visitors", "certificate", "pool"]);
  const all = names({
    waf: { mode: "block" },
    allowFrom: ["10.0.0.0/8"],
    signIn: {} as Site["signIn"],
    scriptIds: ["x"],
  });
  expect(all).toEqual(["visitors", "certificate", "access", "filter", "sign-in", "scripts", "pool"]);
  expect(names({ maintenance: true, waf: { mode: "" } }).at(-1)).toBe("maintenance");
  expect(mapOf({ ...site, kind: "tcp", hostnames: [], port: 2222 }, draft, null, []).unused.map((s) => s.id)).toEqual([
    "access",
  ]);
});

test("a missing or old certificate stands out", () => {
  const of = (days: number) => {
    const c = { id: "c", names: ["*.example.com"], status: "ready", notAfter: Date.now() / 1000 + days * 86_400 + 60 };
    // biome-ignore lint/suspicious/noExplicitAny: the same
    return mapOf(site, draft, null, [c as any]).stops[1];
  };
  expect(of(61)).toMatchObject({ about: "61 days left", bad: false });
  expect(of(-2)).toMatchObject({ about: "Expired", bad: true });
  expect(mapOf(site, draft, null, []).stops[1]?.bad).toBe(true);
});
