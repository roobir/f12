// The quick search: what it finds, and in which order.
import { expect, test } from "vitest";
import type { Draft } from "@/api/queries";
import { create } from "./defaults";
import { entries, find } from "./palette";

const draft = {
  sites: [create("sites", { name: "wiki", hostnames: ["docs.test"] }), create("sites", { name: "docs" })],
  pools: [create("pools", { name: "Docs servers" })],
} as unknown as Draft;
for (const kind of ["monitors", "rewrites", "scripts", "tls", "waf", "apps", "endpoints", "identity"] as const)
  draft[kind] = [];
const labels = (typed: string, view: "quick" | "enterprise" = "enterprise") =>
  find(entries(draft, view, "admin"), typed).map((e) => e.label);

test("finds by name, hostname and kind, with names that start with it first", () => {
  expect(labels("docs")).toEqual(["docs", "Docs servers", "wiki"]);
  expect(labels("docs pool")).toEqual(["Docs servers"]);
  expect(labels("scripts")).toEqual(["Scripts"]);
});

test("the quick view only offers what it has", () => {
  expect(labels("docs", "quick")).toEqual(["docs", "wiki"]);
  expect(find(entries(undefined, "enterprise", "reader"), "audit")).toEqual([]);
});
