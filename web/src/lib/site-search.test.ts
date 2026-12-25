// Searching and filtering the sites.
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { Sample } from "@/api/types";
import { create } from "./defaults";
import { findSites, readSearch, type Search, writeSearch } from "./site-search";

const pool = create("pools", { name: "Backend" });
pool.body.members = [{ address: "10.1.2.3", port: 8443, weight: 1, group: 0, state: "enabled" }];
const gone = create("pools", { name: "Gone" });
gone.body.members = [{ address: "10.9.9.9", port: 80, weight: 1, group: 0, state: "offline" }];
const site = (name: string, part: Partial<Site> = {}) =>
  create("sites", { name, hostnames: [`${name}.example.com`], poolId: pool.id, ...part });
const draft = {
  sites: [
    site("alpha", { waf: { mode: "block" } }),
    site("beta", { maintenance: true }),
    site("gamma", { poolId: gone.id, groups: ["dmz"] }),
    site("delta", { enabled: false, waf: { mode: "" } }),
  ],
  pools: [pool, gone],
  rewrites: [],
} as unknown as Draft;
const none: Search = { words: "", facets: [], group: "", order: "" };
const find = (part: Partial<Search>, live: Sample | null = null) =>
  findSites(draft, live, { ...none, ...part }).map((s) => s.body.name);

test("problems come first", () => {
  expect(find({})).toEqual(["gamma", "beta", "alpha", "delta"]);
  expect(find({ order: "name" })).toEqual(["alpha", "beta", "delta", "gamma"]);
});

test("words find names, hostnames, pools and servers", () => {
  expect(find({ words: "ALPHA example" })).toEqual(["alpha"]);
  expect(find({ words: "10.9.9.9" })).toEqual(["gamma"]);
  expect(find({ words: "backend", order: "name" })).toEqual(["alpha", "beta", "delta"]);
  expect(find({ words: "nothing" })).toEqual([]);
});

test("filters of one set add up, and those of different sets narrow down", () => {
  expect(find({ facets: ["down", "off"] })).toEqual(["gamma", "delta"]);
  expect(find({ facets: ["down", "off", "learning"] })).toEqual(["gamma"]);
  expect(find({ group: "dmz" })).toEqual(["gamma"]);
});

test("busy sites can come first", () => {
  const figures = { perSecond: 9, errorsPerSecond: 0, refusedPerSecond: 0, listedPerSecond: 0, millis: 1 };
  const live = { at: 1, engineUp: true, listed: 0, pools: null, sites: { [draft.sites[3]?.id ?? ""]: figures } };
  expect(find({ order: "traffic" }, live)[0]).toBe("delta");
});

test("a search survives in the address", () => {
  const search = { words: "git lab", facets: ["down", "learning"], group: "dmz", order: "name" };
  expect(readSearch(new URLSearchParams(writeSearch(search)))).toEqual(search);
  expect(writeSearch(none)).toEqual({});
});
