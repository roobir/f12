// A health check: templates, the trial, and the reason that the list of pools shows.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Monitor } from "@/api/model";
import { create } from "@/lib/defaults";
import { whyFailed } from "@/lib/site-view";
import { admin, open } from "@/test-api";

const me = { "GET me": { body: { ...admin, view: "enterprise" } } };

test("a template is tried on a pool before it is saved", async () => {
  const pool = { ...create("pools", { name: "cloud" }), version: 1 };
  const sent = open("/monitors/new", {
    ...me,
    "GET draft": { body: [pool] },
    "POST monitors/try": {
      body: [{ server: "192.0.2.1:80", problem: "it answered 400 instead of 200", status: 400, millis: 3 }],
    },
  });
  await userEvent.selectOptions(await screen.findByLabelText("Start from"), "Nextcloud");
  expect((screen.getByLabelText("Path") as HTMLInputElement).value).toBe("/status.php");
  await userEvent.click(screen.getByRole("button", { name: "Ask the servers" }));
  expect(await screen.findByText(/It answered 400 instead of 200/)).toBeTruthy();
  const asked = sent[0]?.body as { poolId: string; monitor: Monitor } | undefined;
  expect([asked?.poolId, asked?.monitor.path]).toEqual([pool.id, "/status.php"]);
  await userEvent.type(screen.getByLabelText("Path"), "x");
  expect(screen.queryByText(/It answered 400/)).toBeNull(); // it was about another path
});

test("the reason says who cannot reach a server", () => {
  const live = { host: "a", address: "192.0.2.1:80", active: 0, state: "failed" } as const;
  expect(whyFailed(live)).toBeUndefined();
  expect(whyFailed({ ...live, problem: "no connection" })).toBe("no connection");
  expect(whyFailed({ ...live, problem: "no connection", failedOn: ["", "edge"] })).toBe(
    "no connection, only from the control host, edge",
  );
  expect(whyFailed({ ...live, state: "healthy", problem: "old" })).toBeUndefined();
});
