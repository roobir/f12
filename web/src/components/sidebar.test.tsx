// The bottom of the sidebar, and the pages that everybody can open.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { admin, open } from "../test-api";
import { shortName } from "./own-account";

test("somebody from a provider is shown by name, with the provider below", async () => {
  const name = "roobir@radish.example.com";
  open("/", {
    "GET me": { body: { ...admin, name, external: true } },
    "GET session/provider": { body: { name: "Radish" } },
  });
  expect(await screen.findByText("roobir")).toBeTruthy();
  expect(await screen.findByText("Radish")).toBeTruthy();
  expect(screen.getByTitle(name)).toBeTruthy();
});

test("a name with a password is shown as it is", () => {
  const user = { ...admin, role: "admin", view: "quick", secondFactor: false, createdAt: 0, lastSignIn: 0 } as const;
  expect(shortName({ ...user, name: "a@b", external: false })).toBe("a@b");
  expect(shortName({ ...user, name: "@odd", external: true })).toBe("@odd");
});

test("a reader finds the colours by other words, and the versions can be copied", async () => {
  const user = userEvent.setup(); // brings a clipboard
  open("/about", {
    "GET me": { body: { ...admin, role: "reader" } },
    "GET status": {
      body: {
        snapshot: { seq: 1 },
        engineUp: true,
        localEngine: true,
        attackFilter: false,
        version: "0.1.2",
        engine: "envoy-1.40.2-coraza-3.9.0",
      },
    },
  });
  await user.click(await screen.findByRole("button", { name: "Copy for a bug report" }));
  await waitFor(async () => expect(await navigator.clipboard.readText()).toContain("Envoy: 1.40.2"));
  await user.click(screen.getByRole("button", { name: /Search/ }));
  await user.type(await screen.findByRole("combobox"), "dark{Enter}");
  expect(await screen.findByRole("radio", { name: "Deep slate" })).toBeTruthy();
});
