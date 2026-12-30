// The page about the container, and the token for metrics.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const machine = {
  host: "local",
  startedAt: 1,
  cpu: { percent: 7, own: 7, cores: 2 },
  memory: { used: 223_000_000, total: 1_000_000_000, own: 223_000_000 },
  processes: [{ name: "proxy", cpu: 6.4, memory: 153_092_096 }],
  network: { in: 4096, out: 8192 },
  connections: 318,
  parts: [{ name: "attacks", size: 1_048_576 }],
};
const past = {
  from: 0,
  to: 100,
  step: 10,
  points: [
    { at: 10, in: 4 },
    { at: 20, in: 8 },
  ],
};

test("processes, network and disk of the container, and of another host", async () => {
  open("/container", {
    "GET machines": { body: [machine, { ...machine, host: "edge", connections: 5 }] },
    "GET history?range=hour&host=local": { body: past },
    "GET metrics-access": { body: { on: false } },
  });
  expect(await screen.findByText("6.4% of a core")).toBeTruthy();
  expect(screen.getByText("146 MB")).toBeTruthy();
  expect(screen.getByText("4.0 KB/s")).toBeTruthy();
  expect(screen.getByText("318")).toBeTruthy();
  expect(screen.getByText("Attack events")).toBeTruthy();
  await userEvent.selectOptions(screen.getByLabelText("Host"), "edge");
  expect(screen.getByText("5")).toBeTruthy();
});

test("the token for metrics is shown once", async () => {
  let on = false;
  const sent = open("/container", {
    "GET machines": { body: [machine] },
    "GET metrics-access": () => ({ body: { on } }),
    "POST metrics-access": () => {
      on = true;
      return { body: { token: "secret-token" } };
    },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Turn on" }));
  expect(await screen.findByText(/credentials: secret-token/)).toBeTruthy();
  expect(await screen.findByRole("button", { name: /Make a new token/ })).toBeTruthy();
  expect(sent.map((s) => s.request)).toEqual(["POST metrics-access"]);
});
