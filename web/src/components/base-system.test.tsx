import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const libc = { name: "libc6", from: "2.41-12", to: "2.41-12+deb13u1", security: true };
const system = { system: "Debian GNU/Linux 13 (trixie)", checkedAt: 1_700_000_000, packages: [libc], automatic: false };
const host = { id: "local", name: "", local: true, online: true, shares: false, status: system };

test("updates are installed from a window that shows how it goes", async () => {
  let status: object = system;
  const sent = open("/system", {
    "GET base": () => ({ body: [{ ...host, status }] }),
    "POST base/local/update": () => {
      const job = { command: "update", started: 1, percent: 42, doing: "Unpacking libc6", log: ["Get:1 libc6"] };
      status = { ...system, job };
      return {};
    },
  });
  expect(await screen.findByText("1 security fix waiting")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Updates" }));
  await userEvent.click(await screen.findByRole("button", { name: "Install 1 update" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["POST base/local/update"]));
  expect((await screen.findByRole<HTMLProgressElement>("progressbar")).value).toBe(42);
  expect(screen.getByText("42% Unpacking libc6")).toBeTruthy();
  expect(screen.getByText("Get:1 libc6")).toBeTruthy();
});

test("a restart needs a second click, and says what happens to the sites", async () => {
  const stale = { ...system, packages: [], stale: ["f12"] };
  const sent = open("/system", {
    "GET base": { body: [{ ...host, status: stale }] },
    "POST base/local/restart": {},
  });
  await userEvent.click(await screen.findByRole("button", { name: "Updates" }));
  expect(await screen.findByText(/do not answer for about half a minute/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Restart this host" }));
  expect(sent).toEqual([]);
  await userEvent.click(screen.getByRole("button", { name: "Yes, restart it now" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["POST base/local/restart"]));
});

test("a look that found nothing says that the system is up to date", async () => {
  const log = ["Hit:1 http://deb.debian.org/debian trixie InRelease", "Reading package lists..."];
  const job = { command: "check", started: 1_800_000_000, ended: 1_800_000_002, percent: 100, log };
  const status = {
    system: "Debian GNU/Linux 13 (trixie)",
    checkedAt: 1_800_000_002,
    packages: [],
    automatic: true,
    job,
  };
  open("/system", { "GET base": { body: [{ id: "local", name: "f12", local: true, online: true, status }] } });
  await userEvent.click(await screen.findByRole("button", { name: "Updates" }));
  expect(await screen.findByText("Up to date. There is nothing to install.")).toBeTruthy();
  expect(screen.queryByText(/Reading package lists/)).toBeNull();
});

test("a container that was never cleaned gets the command for Proxmox", async () => {
  open("/system", {
    "GET base": {
      body: [
        { ...host, status: { ...system, loose: true } },
        { ...host, id: "b", name: "edge", local: false },
      ],
    },
  });
  expect(await screen.findByText("More programs than F12 needs: This host")).toBeTruthy();
  expect(screen.getByText(/f12-lxc refresh ID$/)).toBeTruthy();
});
