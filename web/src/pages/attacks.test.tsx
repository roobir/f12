// From an event to an exception, and what the filter settings save.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Site, Stored } from "@/api/model";
import type { Attack } from "@/api/types";
import { describeExclusion, isAllowed, withExclusion } from "@/lib/attacks";
import { create } from "@/lib/defaults";
import { admin, open } from "../test-api";

const old = { id: "s", name: "shop", enabled: true, kind: "http", hostnames: ["shop.test"], poolId: "p", rules: [] };
const stored = (waf?: Site["waf"]) => [{ kind: "sites", id: "s", version: 3, body: { ...old, ...(waf && { waf }) } }];
const event: Attack = {
  id: 7,
  at: 1_798_000_000_000,
  site: "s",
  request: "ref-1",
  client: "192.0.2.7",
  host: "shop.test",
  method: "POST",
  path: "/comment",
  blocked: true,
  score: 5,
  rules: [
    { id: 942100, message: "SQL Injection", severity: "critical", target: "ARGS_POST:text", value: "1 or 1=1" },
    { id: 949110, message: "Inbound Anomaly Score Exceeded", severity: "critical" },
  ],
};

test("a false alarm becomes a narrow exception", async () => {
  const sent = open("/attacks", {
    "GET draft": { body: stored({ mode: "block" }) },
    "GET attacks?": { body: [event] },
    "GET attacks/counts": { body: [{ site: "s", blocked: 1, learned: 0, dropped: 2 }] },
    "PUT draft": { body: [] },
  });
  expect(await screen.findByText("1 blocked, 2 more events not recorded")).toBeTruthy();
  await userEvent.click(await screen.findByText("POST shop.test/comment"));
  expect(screen.getByText("192.0.2.7")).toBeTruthy();
  const buttons = screen.getAllByRole("button", { name: "Allow this" });
  expect(buttons).toHaveLength(1); // not for the rule that only adds up
  await userEvent.click(buttons[0] as HTMLElement);
  const dialog = await screen.findByRole("dialog");
  expect(within(dialog).getByText('Rule 942100 ignores the form field "text" on /comment.')).toBeTruthy();
  await userEvent.click(within(dialog).getByRole("button", { name: "Add exception" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject([
    {
      version: 3,
      body: {
        waf: {
          mode: "block",
          exclusions: [{ ruleId: 942100, target: "ARGS_POST:text", pathKind: "exact", path: "/comment" }],
        },
      },
    },
  ]);
});

test("a support ID leads to its event, or says what kept the visitor out", async () => {
  const id = "48cf3a7a-06b5-475b-a55a-af34af056481";
  open(`/attacks?id=${id}`, {
    "GET draft": { body: stored({ mode: "block" }) },
    [`GET attacks?request=${id}`]: { body: [{ ...event, request: id }] },
    [`GET crowdsec/request/${id}`]: { body: [] },
  });
  expect(await screen.findByText(id)).toBeTruthy();
  const box = screen.getByRole("searchbox", { name: "Support ID" });
  await userEvent.clear(box);
  await userEvent.type(box, `L-${id}{Enter}`);
  expect(await screen.findByText(/on the list of CrowdSec/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Clear" }));
  expect(screen.queryByText(/on the list of CrowdSec/)).toBeNull();
});

test("readers get no link to the events, and auditors cannot allow anything", async () => {
  open("/", { "GET me": { body: { ...admin, role: "reader" } } });
  expect(await screen.findByRole("link", { name: "Certificates" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Attacks" })).toBeNull();
});

test("an auditor sees events without a way to allow them", async () => {
  open("/attacks", {
    "GET me": { body: { ...admin, role: "auditor" } },
    "GET draft": { body: stored({ mode: "learn" }) },
    "GET attacks?": { body: [{ ...event, blocked: false }] },
    "GET attacks/counts": { body: [] },
  });
  await userEvent.click(await screen.findByText("POST shop.test/comment"));
  expect(screen.queryByRole("button", { name: "Allow this" })).toBeNull();
});

test("a site from before the filter shows it as off, and a new one learns", async () => {
  open("/sites/s", {
    "GET me": { body: { ...admin, view: "enterprise" } },
    "GET draft": { body: stored() },
  });
  expect(((await screen.findByLabelText("Attack filter")) as HTMLSelectElement).value).toBe("");
  expect(create("sites").body.waf.mode).toBe("learn");
});

test("a site that is no longer decrypted loses its filter", async () => {
  const sent = open("/sites/s", {
    "GET me": { body: { ...admin, view: "enterprise" } },
    "GET draft": { body: stored({ mode: "block" }) },
    "PUT draft": { body: [] },
  });
  await userEvent.selectOptions(await screen.findByLabelText("Type"), "passthrough");
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject([{ body: { kind: "passthrough", waf: { mode: "" } } }]);
});

test("the same exception is not added twice", () => {
  const site = (create("sites") as Stored<"sites">).body;
  const once = withExclusion(site, { ruleId: 942100, pathKind: "exact", path: "/a", note: "first" });
  const twice = withExclusion(once, {
    ruleId: 942100,
    target: undefined,
    pathKind: "exact",
    path: "/a",
    note: "again",
  });
  expect(twice.waf.exclusions).toHaveLength(1);
  const rule = { id: 942100, message: "", severity: "", target: "ARGS:q" };
  expect(isAllowed(twice, { ...event, path: "/a" }, rule)).toBe(true);
  expect(isAllowed(twice, { ...event, path: "/a/b" }, rule)).toBe(false);
  expect(isAllowed(twice, { ...event, path: "/a" }, { ...rule, id: 942190 })).toBe(false);
  expect(describeExclusion({ ruleId: 942100 })).toBe("Rule 942100 is off on every page");
});
