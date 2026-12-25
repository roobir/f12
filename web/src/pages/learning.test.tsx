// From the learning report to a site that blocks.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Site, Stored } from "@/api/model";
import { defaults } from "@/lib/defaults";
import { open } from "@/test-api";

const waf = { mode: "learn" };
const site = { kind: "sites", id: "s", version: 4, body: { ...defaults().sites, id: "s", name: "shop", waf } };
const finding = {
  ruleId: 942100,
  target: "ARGS_POST:note",
  pathKind: "exact",
  path: "/notes",
  message: "SQL Injection",
  severity: "critical",
  requests: 4,
  visitors: 2,
  local: true,
  first: 1_798_000_000_000,
  last: 1_798_000_900_000,
  value: "select me",
  method: "POST",
};
const probe = { ...finding, ruleId: 930120, message: "OS File Access", path: "/.env", local: false, visitors: 1 };
const report = {
  requests: 5,
  visitors: 3,
  first: finding.first,
  last: finding.last,
  lost: 0,
  hidden: 0,
  groups: [finding, probe],
  kinds: [
    { groups: [0], requests: 4 },
    { groups: [1], requests: 1 },
  ],
};

test("what is normal is allowed, the rest is blocked, and the site starts to block", async () => {
  const sent = open("/attacks/s", {
    "GET draft": { body: [site] },
    "GET attacks/report/s": { body: report },
    "PUT draft": {},
    "POST publish": {},
  });
  const start = await screen.findByRole("button", { name: "Start blocking" });
  expect((start as HTMLButtonElement).disabled).toBe(true);
  await userEvent.click(screen.getByRole("button", { name: "Allow 1 that look normal" }));
  await userEvent.click(screen.getByRole("button", { name: "Block the rest" }));
  await userEvent.click(start);
  const dialog = within(await screen.findByRole("dialog"));
  expect(dialog.getByText("1 new exception")).toBeTruthy();
  expect(dialog.getByText(/Up to 1 request of the 5/)).toBeTruthy();
  await userEvent.click(dialog.getByRole("button", { name: "Save and publish" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["PUT draft", "POST publish"]));
  const [saved] = (sent[0]?.body ?? []) as Stored<"sites">[];
  const body = saved?.body as Site;
  expect(body.waf.mode).toBe("block");
  expect(body.waf.exclusions?.map((e) => e.ruleId)).toEqual([942100]);
});
