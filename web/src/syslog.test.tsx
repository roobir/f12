// The page for the syslog export.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Syslog } from "./api/syslog";
import { open } from "./test-api";

const settings: Syslog = {
  enabled: true,
  host: "siem.lan",
  port: 514,
  protocol: "udp",
  format: "rfc5424",
  events: true,
  attacks: true,
  matches: false,
  audit: true,
  requests: false,
};

test("another transport brings its usual port, and the test uses what is on the screen", async () => {
  const sent = open("/syslog", {
    "GET syslog": { body: { settings, status: { sent: 12, dropped: 0 } } },
    "POST syslog/test": { status: 502, body: { error: "the server cannot be reached: refused" } },
    "PUT syslog": {},
  });
  await userEvent.selectOptions(await screen.findByLabelText("Transport"), "tls");
  expect(screen.getByLabelText<HTMLInputElement>("Port").value).toBe("6514");
  await userEvent.click(screen.getByRole("button", { name: "Send test message" }));
  expect(await screen.findByText(/cannot be reached/)).toBeTruthy();
  await userEvent.click(screen.getByLabelText("Every request"));
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(sent).toEqual([
    { request: "POST syslog/test", body: { ...settings, protocol: "tls", port: 6514 } },
    { request: "PUT syslog", body: { ...settings, protocol: "tls", port: 6514, requests: true } },
  ]);
});

test("an outage and lost messages are visible", async () => {
  const status = { sent: 1, dropped: 40, problem: "connection refused", since: 1 };
  open("/syslog", { "GET syslog": { body: { settings, status } } });
  expect(await screen.findByText(/Nothing arrives since/)).toBeTruthy();
  expect(screen.getByText(/40 messages dropped/)).toBeTruthy();
});

test("after saving, the page says that it works at once", async () => {
  const view = { settings, status: { sent: 0, dropped: 0 } };
  open("/syslog", { "GET syslog": { body: view }, "PUT syslog": {} });
  await userEvent.click(await screen.findByLabelText("Every request"));
  expect(screen.queryByText(/needs no publishing/)).toBeNull();
  view.settings = { ...settings, requests: true }; // what the server has from now on
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(await screen.findByText(/needs no publishing/)).toBeTruthy();
});
