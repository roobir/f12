// The overview of Protection, and what it suggests.
import { screen, within } from "@testing-library/react";
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import { defaults } from "@/lib/defaults";
import { nextStep, shieldOf } from "@/lib/protection";
import { open } from "@/test-api";

const body = (id: string, part: Partial<Site> = {}): Site => ({
  ...defaults().sites,
  id,
  name: id,
  hostnames: [`${id}.example.com`],
  ...part,
});
const site = (id: string, part: Partial<Site> = {}) => ({ kind: "sites", id, version: 1, body: body(id, part) });
const settings = {
  kind: "settings",
  id: "settings",
  version: 1,
  body: { ...defaults().settings, patches: { new: "off" }, crowdSec: { mode: "block" } },
};

test("every layer says what it is for, and every site what helps next", async () => {
  open("/protection", {
    "GET draft": {
      body: [
        settings,
        site("shop", { waf: { mode: "learn", patches: "block" } }),
        site("old", { waf: { mode: "" }, anyReputation: true }),
        site("raw", { kind: "passthrough", waf: { mode: "" } }),
      ],
    },
    "GET attacks/counts": { body: [{ site: "shop", blocked: 0, learned: 3, dropped: 0 }] },
    "GET apps": { body: [] },
  });
  expect(await screen.findByText("Is it a known flaw?")).toBeTruthy();
  expect(screen.getByText("2 of 3 sites")).toBeTruthy(); // CrowdSec
  expect(screen.getByText("1 learn, 1 off")).toBeTruthy();
  expect(screen.getByText("Off by default, in use on 1 site")).toBeTruthy();
  const row = (name: string) => within(screen.getByRole("link", { name }).closest("tr") as HTMLElement);
  expect(row("shop").getByRole("link", { name: "Open report" }).getAttribute("href")).toBe("/attacks/shop");
  expect(row("shop").getByText("3 reports in 24 hours: decide what to allow")).toBeTruthy();
  expect(row("old").getByRole("link", { name: "Open filter" }).getAttribute("href")).toBe("/sites/old#filter");
  expect(row("raw").getAllByText("-").length).toBe(5);
});

test("a site that is protected needs nothing, and an API could list its endpoints", () => {
  // biome-ignore lint/suspicious/noExplicitAny: only the parts that count
  const draft = { settings: [], endpoints: [{ id: "l", body: { name: "Shop API" } }], sites: [] } as any;
  const step = (s: Site) => nextStep(s, shieldOf(s, draft), undefined);
  const api = body("api", { waf: { mode: "block" } });
  expect(step(body("shop", { waf: { mode: "block" } })).href).toBeUndefined();
  expect(step(api).href).toBe("/endpoints");
  expect(step({ ...api, waf: { mode: "block", endpointsId: "l" } }).href).toBeUndefined();
  expect(shieldOf(api, draft).patches).toBe("Watch"); // the default of F12
});
