// Quick mode must show, save and refuse exactly what it can represent.
import { expect, test } from "vitest";
import type { Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import { create } from "./defaults";
import { checkAll } from "./health-check";
import { covers, wildcardFor } from "./hosts";
import { formatTarget, fromObjects, parseTarget, type QuickSite, suggestsRewrite, toObjects } from "./quick";

const form: QuickSite = {
  host: "photos.example.com",
  target: "https://photos.cloud.example.com",
  rewrite: true,
  verify: true,
  allowHttp: false,
  enabled: true,
  filter: "learn",
};

function draftOf(objects: Stored[]): Draft {
  const draft: Draft = {
    sites: [],
    pools: [],
    monitors: [],
    rewrites: [],
    tls: [],
    waf: [],
    apps: [],
    endpoints: [],
    scripts: [],
    identity: [],
    settings: [],
  };
  for (const o of objects) (draft[o.kind] as Stored[]).push(o);
  return draft;
}

function saved(input: QuickSite): Draft {
  const target = parseTarget(input.target);
  if (!target) throw new Error("bad target");
  return draftOf(toObjects(input, target, []).save);
}

test.each([
  ["http://192.168.1.20:8080", { secure: false, host: "192.168.1.20", port: 8080 }],
  ["https://app.internal", { secure: true, host: "app.internal", port: 443 }],
  ["jellyfin:8096", { secure: false, host: "jellyfin", port: 8096 }],
  ["https://[fd00::1]:8443/", { secure: true, host: "fd00::1", port: 8443 }],
])("reads the target %s", (text, want) => {
  const target = parseTarget(text);
  expect(target).toEqual(want);
  expect(target && parseTarget(formatTarget(target))).toEqual(want);
});

test.each([
  "",
  "http://",
  "ftp://nas",
  "http://app/path",
  "http://user@app",
  "http://app?x=1",
  "http://app:0",
  "http://app:99999",
  "two words",
])("refuses the target %j", (text) => expect(parseTarget(text)).toBeNull());

test("suggests a rewrite only for apps with another real name", () => {
  const suggests = (target: string) => suggestsRewrite("photos.example.com", parseTarget(target));
  expect(suggests("https://photos.cloud.example.com")).toBe(true);
  expect(suggests("https://photos.example.com")).toBe(false);
  expect(suggests("http://192.168.1.20")).toBe(false);
  expect(suggests("http://jellyfin:8096")).toBe(false);
});

test("a saved form comes back unchanged", () => {
  for (const input of [
    form,
    { ...form, rewrite: false, target: "http://10.0.0.5:3000", allowHttp: true, filter: "block" as const },
  ]) {
    const draft = saved(input);
    const site = draft.sites[0];
    expect(site && fromObjects(site, draft)?.form).toEqual(input);
  }
});

test("switching the rewrite off removes its object and keeps the others", () => {
  const draft = saved(form);
  const quick = draft.sites[0] && fromObjects(draft.sites[0], draft);
  const target = parseTarget(form.target);
  if (!quick || !target) throw new Error("not a quick site");
  const { save, remove } = toObjects({ ...form, rewrite: false }, target, [], quick.parts);
  expect(remove).toEqual([quick.parts.rewrite]);
  expect(save.map((o) => o.id)).toEqual([quick.parts.pool.id, quick.parts.site.id]);
});

test("a new pool is checked, and all share one check", () => {
  const draft = saved(form);
  expect(draft.monitors.map((m) => m.body.kind)).toEqual(["tcp"]);
  expect(draft.pools[0]?.body.monitorId).toBe(draft.monitors[0]?.id);
  const target = parseTarget("http://192.0.2.1");
  const next = target && toObjects({ ...form, host: "two.example.com" }, target, draft.monitors);
  expect(next?.save.filter((o) => o.kind === "monitors")).toEqual([]);
});

test("pools without a check get one, the others keep theirs", () => {
  const draft = saved(form);
  const bare = create("pools", { name: "bare" });
  draft.pools.push(bare);
  expect(checkAll(draft).map((o) => o.id)).toEqual([bare.id]);
  draft.monitors = [];
  expect(checkAll(draft).map((o) => o.kind)).toEqual(["monitors", "pools"]);
});

test("leaves sites with more settings to the full editor", () => {
  const change: ((d: Draft) => void)[] = [
    (d) => d.sites[0]?.body.rules.push({ name: "r", pathKind: "prefix", path: "/", action: "deny" }),
    (d) => d.sites[0]?.body.hostnames.push("two.example.com"),
    (d) => d.sites[0]?.body.allowFrom.push("10.0.0.0/8"),
    (d) => d.pools[0]?.body.members.push({ address: "b", port: 80, weight: 1, group: 0, state: "enabled" }),
    (d) => Object.assign(d.pools[0]?.body ?? {}, { monitorId: "m" }),
    (d) => Object.assign(d.rewrites[0]?.body ?? {}, { to: "elsewhere.example.com" }),
    // Another site on the same pool would change too.
    (d) => d.sites.push({ ...(d.sites[0] as Stored<"sites">), id: "other" }),
  ];
  for (const apply of change) {
    const draft = saved(form);
    apply(draft);
    expect(draft.sites[0] && fromObjects(draft.sites[0], draft)).toBeNull();
  }
});

test("wildcards stand for one label", () => {
  expect(covers("*.example.com", "a.example.com")).toBe(true);
  expect(covers("*.example.com", "a.b.example.com")).toBe(false);
  expect(covers("*.example.com", "example.com")).toBe(false);
  expect(covers("*.example.com", "*.example.com")).toBe(true);
  expect(wildcardFor("app.example.com")).toBe("*.example.com");
  expect(wildcardFor("example.com")).toBe("example.com");
});
