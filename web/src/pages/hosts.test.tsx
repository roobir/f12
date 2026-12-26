// Other hosts: letting one join, what their state looks like, and which sites they get.
import { readFileSync } from "node:fs";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { composeFile } from "@/lib/compose";
import { admin, open } from "../test-api";

const enterprise = { "GET me": { body: { ...admin, view: "enterprise" } } };
const base = {
  group: "default",
  version: "0.1.0",
  lastSeen: 1,
  local: false,
  online: true,
  engineUp: true,
  address: "",
};
const own = { ...base, id: "local", name: "", local: true, state: "current" };
const edge = { ...base, id: "e", name: "edge", group: "dmz", state: "current" };

test("adding a host gives its code alone, and a compose file with the code in it", async () => {
  const user = userEvent.setup(); // brings a clipboard
  const sent = open("/hosts", {
    ...enterprise,
    "GET hosts": { body: { hosts: [own], control: [], invited: [] } },
    "POST hosts": { body: { name: "edge", code: "f12join_x", until: 4_000_000_000 } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Add host" }));
  const dialog = await screen.findByRole("dialog");
  await userEvent.type(within(dialog).getByLabelText("Name"), "Edge");
  await userEvent.clear(within(dialog).getByLabelText("Group"));
  await userEvent.type(within(dialog).getByLabelText("Group"), "dmz");
  await userEvent.click(within(dialog).getByRole("button", { name: "Create join code" }));
  await user.click(await screen.findByRole("button", { name: "Copy code" }));
  expect(await navigator.clipboard.readText()).toBe("f12join_x");
  expect(screen.getByText(/f12-lxc.sh --role proxy/)).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Docker" }));
  await user.click(screen.getByRole("button", { name: "Copy compose file" }));
  expect(await navigator.clipboard.readText()).toContain('F12_JOIN_CODE: "f12join_x"');
  expect(sent).toEqual([{ request: "POST hosts", body: { name: "edge", group: "dmz", address: location.hostname } }]);
});

test("the compose file is the one in the repository", () => {
  const file = readFileSync("../deploy/enterprise/compose.data-plane.yaml", "utf8");
  expect(composeFile("0.1.0", "PASTE-THE-CODE")).toBe(file);
});

test("each state is told apart, and only other hosts can be removed, after asking", async () => {
  const sent = open("/hosts", {
    ...enterprise,
    "GET hosts": {
      body: {
        hosts: [
          own,
          { ...edge, state: "rejected", problem: "no such cipher" },
          { ...edge, id: "f", name: "far", online: false },
          { ...edge, id: "g", name: "slow", state: "behind", version: "0.0.9" },
        ],
        control: [],
        invited: [{ name: "new", group: "dmz", expiresAt: 4_000_000_000 }],
      },
    },
    "DELETE hosts/f": {},
  });
  expect(await screen.findByText(/Refused the newest settings: .*o such cipher/)).toBeTruthy();
  expect(screen.getByText(/Away since/)).toBeTruthy();
  expect(screen.getByText("Waiting for the newest settings")).toBeTruthy();
  expect(screen.getByText("0.1.0 is waiting")).toBeTruthy();
  expect(screen.getByText(/Invited, can join until/)).toBeTruthy();
  const rows = screen.getAllByRole("row");
  expect(within(rows[1] as HTMLElement).queryByRole("button", { name: "Remove" })).toBeNull();
  const far = screen.getAllByText("far")[0]?.closest("tr") as HTMLElement;
  await userEvent.click(within(far).getByRole("button", { name: "Remove" }));
  expect(sent).toEqual([]);
  await userEvent.click(within(far).getByRole("button", { name: "Yes, remove far" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["DELETE hosts/f"]));
});

test("the connection to each host is shown, and a poor one is told apart", async () => {
  const link = { since: 1_800_000_000, silent: 2, millis: 3.21, missed: 0 };
  const hosts = [
    own,
    { ...edge, link },
    { ...edge, id: "f", name: "far", link: { ...link, millis: 48.6, missed: 3 } },
    { ...edge, id: "l", name: "lost", online: false },
  ];
  open("/hosts", { ...enterprise, "GET hosts": { body: { hosts, control: [], invited: [] } } });
  const row = async (name: string) => within((await screen.findAllByText(name))[0]?.closest("tr") as HTMLElement);
  expect((await row("edge")).getByText("Answers in 3.2 ms")).toBeTruthy();
  expect((await row("edge")).getByText(/last report 2 s ago/)).toBeTruthy();
  expect((await row("edge")).queryByText(/without an answer/)).toBeNull();
  expect((await row("far")).getByText("Answers in 49 ms")).toBeTruthy();
  expect((await row("far")).getByText("3 reports without an answer in the last 10 minutes")).toBeTruthy();
  expect((await row("This host")).getByText("This host: control and traffic")).toBeTruthy();
  expect((await row("lost")).getByText("Not connected")).toBeTruthy();
});

test("a control host without traffic says what is missing", async () => {
  open("/", {
    ...enterprise,
    "GET status": { body: { snapshot: { seq: 1 }, engineUp: false, localEngine: false, version: "0.1.0" } },
  });
  expect(await screen.findByText(/No host carries traffic yet, so no site is reachable/)).toBeTruthy();
});

test("a site can move to another group once there is one", async () => {
  const site = { id: "s", name: "shop", enabled: true, kind: "http", hostnames: ["shop.test"], poolId: "p", rules: [] };
  const sent = open("/sites/s", {
    ...enterprise,
    "GET hosts": { body: { hosts: [own, edge], control: [], invited: [] } },
    "GET draft": { body: [{ kind: "sites", id: "s", version: 1, body: site }] },
    "PUT draft": { body: [] },
  });
  await userEvent.click(await screen.findByRole("switch", { name: "dmz" }));
  await userEvent.click(screen.getByRole("switch", { name: "default" }));
  await userEvent.click(screen.getByRole("button", { name: /Save/ }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject([{ body: { groups: ["dmz"] } }]);
});

test("control hosts show who is active and whether another one is ready", async () => {
  const control = (name: string, active: boolean, online = true) => ({
    name,
    active,
    online,
    version: "0.1.0",
    seenAt: 1,
  });
  open("/hosts", {
    ...enterprise,
    "GET hosts": { body: { hosts: [], invited: [], control: [control("one", true), control("two", false)] } },
  });
  expect(await screen.findByText("Ready to take over")).toBeTruthy();
  expect(screen.getByText(/another takes over within/)).toBeTruthy();
});

test("a missing second control host is pointed out", async () => {
  const away = { name: "two", active: false, online: false, version: "0.1.0", seenAt: 1 };
  open("/hosts", { ...enterprise, "GET hosts": { body: { hosts: [], invited: [], control: [away] } } });
  expect(await screen.findByText(/No other control host is ready/)).toBeTruthy();
  expect(screen.getByText(/Away since/)).toBeTruthy();
});
