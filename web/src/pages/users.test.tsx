// Managing people: the temporary password is shown once, and must be replaced first.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { admin, open } from "../test-api";

const enterprise = { "GET me": { body: { ...admin, view: "enterprise" } } };
const anna = { id: "a", name: "anna", role: "operator", view: "quick", temporaryUntil: 0, createdAt: 1, lastSignIn: 0 };
const handover = { name: "anna", password: "ABCDEF-GHIJKL-MNOPQR-STUVWX", until: 4_000_000_000 };

test("adding someone shows their temporary password once", async () => {
  const sent = open("/users", { ...enterprise, "GET users": { body: [admin] }, "POST users": { body: handover } });
  await userEvent.click(await screen.findByRole("button", { name: "Add user" }));
  const dialog = await screen.findByRole("dialog");
  await userEvent.type(within(dialog).getByLabelText("User name"), "anna");
  await userEvent.click(within(dialog).getByRole("radio", { name: /Operator/ }));
  await userEvent.click(within(dialog).getByRole("button", { name: "Add user" }));
  expect(await screen.findByText(handover.password)).toBeTruthy();
  expect(sent).toEqual([{ request: "POST users", body: { name: "anna", role: "operator" } }]);
  await userEvent.click(screen.getByRole("button", { name: "Done" }));
  await waitFor(() => expect(screen.queryByText(handover.password)).toBeNull());
});

test("resetting and deleting ask first, and the own account has no buttons", async () => {
  const sent = open("/users", {
    ...enterprise,
    "GET users": { body: [admin, anna] },
    "POST users/a/password": { body: handover },
  });
  const mine = (await screen.findByText("(you)")).closest("tr") as HTMLElement;
  expect(within(mine).queryByRole("button")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Delete" }));
  await userEvent.click(screen.getByRole("button", { name: "Reset password" }));
  expect(sent).toEqual([]);
  await userEvent.click(screen.getByRole("button", { name: /Yes, sign anna out/ }));
  expect(await screen.findByText(handover.password)).toBeTruthy();
  expect(sent.map((s) => s.request)).toEqual(["POST users/a/password"]);
});

test("a temporary password has to be replaced before anything else", async () => {
  const sent = open("/users", {
    "GET me": { body: { ...admin, temporaryUntil: 4_000_000_000 } },
    "PUT me/password": {},
  });
  await userEvent.type(await screen.findByLabelText("Temporary password"), "given");
  await userEvent.type(screen.getByLabelText("New password"), "my own password");
  expect(screen.queryByRole("navigation")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Save password" }));
  await waitFor(() =>
    expect(sent).toEqual([{ request: "PUT me/password", body: { current: "given", new: "my own password" } }]),
  );
});

test("only administrators get a link to the users", async () => {
  open("/system", { "GET me": { body: { ...admin, role: "auditor", view: "enterprise" } } });
  expect(await screen.findByRole("link", { name: "Administration" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Users" })).toBeNull();
  await userEvent.click(screen.getByRole("link", { name: "Operations" }));
  expect(await screen.findByRole("link", { name: "Audit log" })).toBeTruthy();
});
