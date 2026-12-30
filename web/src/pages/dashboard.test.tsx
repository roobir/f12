// The start page: figures, the sites, and what each role sees.
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Site } from "@/api/model";
import { defaults } from "@/lib/defaults";
import { admin, open } from "@/test-api";

const site = (id: string, part: Partial<Site> = {}) => ({
  kind: "sites",
  id,
  version: 1,
  body: { ...defaults().sites, id, name: id, hostnames: [`${id}.example.com`], poolId: "pool", ...part },
});
const pool = { kind: "pools", id: "pool", version: 1, body: { ...defaults().pools, id: "pool", name: "Servers" } };
const attack = {
  id: 1,
  at: 1_800_000_000_000,
  site: "git",
  request: "r",
  client: "192.0.2.9",
  host: "git.example.com",
  method: "GET",
  path: "/etc/passwd",
  blocked: true,
  score: 5,
  rules: [{ id: 930120, message: "OS File Access Attempt", severity: "critical" }],
};
const answers = {
  "GET draft": { body: [site("git"), site("wiki", { maintenance: true }), pool] },
  "GET attacks/counts": { body: [{ site: "git", blocked: 7, learned: 0, dropped: 0 }] },
  "GET attacks": { body: [attack] },
  "GET attacks?": { body: [attack] },
};

test("the dashboard shows sites, attacks and the next expiry", async () => {
  const soon = Date.now() / 1000 + 5.5 * 86_400;
  const certificate = { id: "c", names: ["*.example.com"], source: "acme", status: "ready", notAfter: soon };
  open("/", { ...answers, "GET certificates": { body: [certificate] } });
  expect((await screen.findAllByText("7 blocked")).length).toBe(2); // its tile and the list per site
  expect(await screen.findByText("192.0.2.9")).toBeTruthy();
  expect(await screen.findByText("5 days")).toBeTruthy();
  expect(screen.getAllByRole("link", { name: "git" }).length).toBe(2); // its attacks and its tile
});

test("no figures are made up while there is no live connection", async () => {
  open("/", answers);
  const meter = await screen.findByRole("link", { name: /Requests/ });
  expect(within(meter).getByText("-")).toBeTruthy();
  expect(screen.getAllByRole("img", { name: "No figures yet" }).length).toBe(2);
});

test("a reader does not see requests of attackers", async () => {
  open("/", { ...answers, "GET me": { body: { ...admin, role: "reader" } } });
  expect((await screen.findAllByText("7 blocked")).length).toBe(2); // its tile and the list per site
  expect(screen.queryByText("Recent attacks")).toBeNull();
});

test("the sites fold into one line, and this browser remembers it", async () => {
  open("/", answers);
  const line = await screen.findByRole("button", { name: /2 sites/ });
  expect(line.textContent).toContain("1 in maintenance");
  expect(screen.queryByRole("link", { name: "Add site" })).toBeNull(); // it is on the Sites page
  expect(screen.getByRole("link", { name: "wiki" })).toBeTruthy(); // so few are open at first
  await userEvent.click(line);
  expect(screen.queryByRole("link", { name: "wiki" })).toBeNull();
  cleanup();
  open("/", answers);
  await screen.findByRole("button", { name: /2 sites/ });
  expect(screen.queryByRole("link", { name: "wiki" })).toBeNull();
  localStorage.clear();
});

test("the headline counts problems, and promises nothing without news", async () => {
  const problem = {
    code: "DISK_FULL",
    severity: "critical",
    kind: "system",
    object: "disk",
    name: "",
    message: "Full.",
  };
  const health = { startedAt: 1, database: "sqlite", problems: [{ ...problem, startedAt: 1, endedAt: 0 }] };
  open("/", { ...answers, "GET health": { body: health } });
  expect(await screen.findByRole("heading", { level: 1, name: "1 thing needs you." })).toBeTruthy();
  cleanup();
  open("/", answers);
  expect(await screen.findByRole("heading", { level: 1, name: "Dashboard" })).toBeTruthy();
});
