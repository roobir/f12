// Signing in to F12 with a provider: the settings, and what the sign-in page shows.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { defaults } from "@/lib/defaults";
import { admin, open } from "@/test-api";

const provider = {
  ...defaults().identity,
  id: "p",
  name: "Radish",
  issuer: "https://id.test",
  clientId: "f12",
  groupsClaim: "teams",
};
const draft = { body: [{ kind: "identity", id: "p", version: 1, body: provider }] };

test("an administrator chooses a provider and its groups", async () => {
  const sent = open("/users", {
    "GET me": { body: { ...admin, view: "enterprise" } },
    "GET users": { body: [admin] },
    "GET draft": draft,
    "PUT admin-sign-in": {},
  });
  await userEvent.click(await screen.findByRole("button", { name: "Set up" }));
  const dialog = within(await screen.findByRole("dialog"));
  const address = dialog.getByLabelText("Address of F12");
  await userEvent.clear(address);
  await userEvent.type(address, "https://f12.test/users");
  expect(dialog.getByText("https://f12.test/api/v1/session/callback")).toBeTruthy();
  await userEvent.type(dialog.getByLabelText("Administrator"), "Net Admins{enter}ops");
  await userEvent.click(dialog.getByRole("button", { name: "Turn on" }));
  expect(dialog.getByText("teams")).toBeTruthy();
  const seen = { issuer: "https://id.test", clientId: "f12", groupsClaim: "teams", caPem: "" };
  const body = { providerId: "p", address: "https://f12.test/users", roles: { admin: ["Net Admins", "ops"] }, seen };
  await waitFor(() => expect(sent).toEqual([{ request: "PUT admin-sign-in", body }]));
});

test("the sign-in page offers the provider and explains a refusal", async () => {
  open("/?signin=groups", {
    "GET me": { status: 401, body: { error: "sign in first" } },
    "GET session/provider": { body: { name: "Radish", start: "https://f12.test/api/v1/session/start" } },
  });
  const link = (await screen.findByRole("link", { name: "Sign in with Radish" })) as HTMLAnchorElement;
  expect(link.href).toBe("https://f12.test/api/v1/session/start");
  expect(screen.getByText(/none of the groups/)).toBeTruthy();
  expect(window.location.search).toBe("");
  expect(screen.getByLabelText("Password")).toBeTruthy();
});
