// Taking a host out of service on the Hosts page.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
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

test("a host goes out of service after asking, and the page shows who has the shared address", async () => {
  const shared = (here: boolean) => ({ address: "192.0.2.9", here });
  const sent = open("/hosts", {
    ...enterprise,
    "GET hosts": {
      body: {
        hosts: [
          { ...own, shared: shared(true) },
          { ...edge, standby: true, away: true, shared: shared(false) },
        ],
        control: [],
        invited: [],
      },
    },
    "PUT hosts/local/standby": {},
    "PUT hosts/e/standby": {},
  });
  expect((await screen.findAllByText("Active"))[0]).toBeTruthy();
  expect(screen.getByText("Has 192.0.2.9")).toBeTruthy();
  expect(screen.getAllByText("Out of service")[0]).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Back in service" }));
  await userEvent.click(screen.getByRole("button", { name: "Take out of service" }));
  await userEvent.click(
    await screen.findByRole("dialog").then((d) => within(d).getByRole("button", { name: "Take out of service" })),
  );
  await waitFor(() => expect(sent).toHaveLength(2));
  expect(sent).toEqual([
    { request: "PUT hosts/e/standby", body: { on: false } },
    { request: "PUT hosts/local/standby", body: { on: true } },
  ]);
});
