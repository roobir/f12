// Problems on the dashboard, and the log of them.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { FlowEvent } from "@/api/health";
import { defaults } from "@/lib/defaults";
import { open } from "@/test-api";

const now = Math.floor(Date.now() / 1000);
const down: FlowEvent = {
  id: 2,
  code: "SITE_DOWN",
  severity: "critical",
  kind: "sites",
  object: "s",
  name: "shop",
  message: "shop has no server that answers.",
  startedAt: now - 300,
  endedAt: 0,
};
const disk: FlowEvent = {
  ...down,
  id: 1,
  code: "DISK_LOW",
  severity: "warning",
  kind: "system",
  message: "The disk is 91% full.",
  endedAt: now - 100,
};

test("the dashboard says how F12 is doing and what is wrong", async () => {
  const health = {
    startedAt: now - 7200,
    database: "sqlite",
    problems: [down],
    cpu: { percent: 12, own: 1.5, cores: 4 },
    memory: { used: 92 * 1024 ** 3, total: 100 * 1024 ** 3, own: 0 },
  };
  const site = { kind: "sites", id: "s", version: 1, body: { ...defaults().sites, id: "s", name: "shop" } };
  open("/", { "GET draft": { body: [site] }, "GET health": { body: health } });
  const link = (await screen.findByRole("link", { name: `Open: ${down.message}` })) as HTMLAnchorElement;
  expect(link.getAttribute("href")).toBe("/sites/s");
  expect(screen.getByText("1 problem now")).toBeTruthy();
  expect(screen.getByRole<HTMLMeterElement>("meter", { name: "Processor" }).value).toBe(12);
  expect(screen.getByText(/Almost full, 92%/)).toBeTruthy();
  expect(screen.getByText("2 h")).toBeTruthy();
});

test("a host that joined is news, not a solved problem", async () => {
  const joined: FlowEvent = {
    ...disk,
    id: 3,
    code: "HOST_JOINED",
    severity: "info",
    kind: "hosts",
    message: "edge joined.",
  };
  open("/events", { "GET events": { body: [{ ...joined, endedAt: joined.startedAt }] } });
  expect((await screen.findByRole("link", { name: "edge joined." })).getAttribute("href")).toBe("/hosts");
  expect(screen.getAllByText("News").length).toBe(2); // the choice, and this
  expect(screen.queryByText("Solved")).toBeNull();
});

test("the log is searched, and keeps its filter in the address", async () => {
  open("/events", {
    "GET events": { body: [down, disk] },
    "GET events?news=false": { body: [down, disk] },
  });
  expect(await screen.findByText("Solved")).toBeTruthy();
  await userEvent.selectOptions(screen.getByLabelText("Show"), "open");
  expect(await screen.findByText(down.message)).toBeTruthy();
  expect(screen.queryByText(disk.message)).toBeNull();
  expect(screen.getByText("5 min so far")).toBeTruthy();
  expect(window.location.search).toBe("?show=open");
});
