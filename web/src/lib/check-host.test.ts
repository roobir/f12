// The name a health check asks for, which has to be the same as in internal/model/checks.go.
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import { checkHost, hostHelp } from "./check-host";
import { create, newMember } from "./defaults";

const pool = create("pools", { name: "web", monitorId: "m", members: [{ ...newMember(), address: "192.0.2.1" }] });
const rewrite = create("rewrites", { match: "*.example.com", to: "*.internal" });
const draft = (site: Partial<Site>) =>
  ({
    pools: [pool],
    rewrites: [rewrite],
    sites: [create("sites", { poolId: pool.id, hostnames: ["*.example.com", "app.example.com"], ...site })],
  }) as unknown as Draft;

test.each<[string, Partial<Site>, string]>([
  ["the name of the site", {}, "app.example.com"],
  ["after a rewrite", { rewriteId: rewrite.id }, "app.internal"],
  ["only a wildcard", { hostnames: ["*.example.com"] }, "192.0.2.1"],
  ["a site that is off", { enabled: false }, "192.0.2.1"],
  ["a site with another pool", { poolId: "x" }, "192.0.2.1"],
])("%s", (_, site, want) => {
  expect(checkHost(pool, draft(site)).host).toBe(want);
});

test("the help names it", () => {
  expect(hostHelp("m", draft({}))).toContain("Now that is app.example.com.");
  expect(hostHelp("other", draft({}))).not.toContain("Now");
});
