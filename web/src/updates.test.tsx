// New versions on the dashboard and the System page.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { defaults } from "@/lib/defaults";
import { open } from "./test-api";

const launcher = { image: "0.1.2", engine: "e", running: "0.1.2", fromImage: true, onTrial: false };
const status = {
  snapshot: { seq: 1 },
  engineUp: true,
  localEngine: true,
  version: "0.1.2",
  launcher,
  looksForUpdates: true,
  offer: { running: "0.1.2", image: "0.1.3", security: true, imageSecurity: true, checkedAt: 1_800_000_000 },
};
const undone = {
  id: 1,
  code: "F12_UPDATE_UNDONE",
  severity: "info",
  kind: "system",
  object: "",
  name: "0.1.2",
  message: "The update was undone: it did not start.",
  startedAt: 1_800_000_000,
  endedAt: 1_800_000_000,
};

test("the dashboard says that a version closes a security problem", async () => {
  const site = { kind: "sites", id: "s", version: 1, body: { ...defaults().sites, id: "s", name: "shop" } };
  open("/", { "GET draft": { body: [site] }, "GET status": { body: status } });
  expect(await screen.findByText("F12 0.1.3 is available.")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Look at it" }).getAttribute("href")).toBe("/system");
});

test("the System page has the commands, the last result and the switch", async () => {
  const sent = open("/system", {
    "GET status": { body: status },
    "GET events?news=true&group=system": { body: [undone] },
    "PUT update/look": {},
  });
  expect(await screen.findByText("F12 0.1.3 needs a new container image")).toBeTruthy();
  expect(screen.getByText("f12-lxc.sh update ID")).toBeTruthy();
  expect(await screen.findByText(undone.message)).toBeTruthy();
  await userEvent.click(screen.getByRole("switch", { name: /once a day/ }));
  expect(sent).toEqual([{ request: "PUT update/look", body: { on: false } }]);
});

test("an answer that got lost during an update is not a failure", async () => {
  const offer = {
    running: "0.1.2",
    install: "0.1.3",
    changelog: "### Added\n- **Sys** `log`,\n  and more",
    checkedAt: 1,
  };
  const answers = { "GET status": { body: { ...status, offer } }, "POST update/0.1.3": { status: 503 } };
  open("/system", answers);
  expect((await screen.findByText("Sys")).tagName).toBe("STRONG");
  expect(screen.getByText(/, and more/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Install 0.1.3" }));
  expect(await screen.findByText(/Starting F12 0.1.3/)).toBeTruthy();
  expect(screen.queryByText(/unexpected answer/)).toBeNull();
});

test("hosts that are behind are updated from here, or with a command", async () => {
  const host = {
    group: "default",
    lastSeen: 1,
    online: true,
    engineUp: true,
    address: "",
    state: "current",
    engine: "e",
  };
  const hosts = [
    { ...host, id: "local", name: "", local: true, version: "0.1.3" },
    { ...host, id: "a", name: "edge-1", local: false, version: "0.1.2", update: "ready" },
    { ...host, id: "b", name: "edge-2", local: false, version: "0.1.1", update: "failed", updateProblem: "no space" },
    { ...host, id: "c", name: "edge-3", local: false, version: "0.1.0", update: "image" },
  ];
  const sent = open("/system", {
    "GET status": { body: { ...status, offer: undefined, version: "0.1.3" } },
    "GET hosts": { body: { hosts, invited: [], control: [] } },
    "POST hosts/update": {},
  });
  expect(await screen.findByText(/Not updated: no space/)).toBeTruthy();
  expect(screen.getByText(/Update edge-3 there/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Update 2 hosts" }));
  expect(sent).toEqual([{ request: "POST hosts/update", body: { ids: ["a", "b"] } }]);
});
