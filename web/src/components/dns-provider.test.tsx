// Setting up a DNS provider: what was saved must be clear.
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const provider = {
  id: "cloudflare",
  label: "Cloudflare",
  help: "",
  fields: [{ name: "token", label: "Token", secret: true }],
};

test("saving a DNS provider ends in a summary, which leads back to the form", async () => {
  let configured = false;
  const account = { email: "", directory: "", provider: "cloudflare", fields: {}, resolvers: null };
  open("/certificates", {
    "GET acme/providers": { body: [provider] },
    "GET acme/account": () => ({ body: configured ? { configured, account } : { configured } }),
    "PUT acme/account": () => {
      configured = true;
      return {};
    },
  });
  await userEvent.type(await screen.findByLabelText("Token"), "example");
  await userEvent.click(screen.getByRole("button", { name: "Save DNS provider" }));
  expect(await screen.findByText("Saved. F12 uses Cloudflare.")).toBeTruthy();
  expect(screen.queryByLabelText("Token")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Change" }));
  expect(await screen.findByText("Stored. Leave empty to keep it, unless you change another field here.")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(await screen.findByText(/F12 uses Cloudflare/)).toBeTruthy();
});

test("a refused DNS provider keeps the form and says why", async () => {
  open("/certificates", {
    "GET acme/providers": { body: [provider] },
    "GET acme/account": { body: { configured: false } },
    "PUT acme/account": { status: 422, body: { error: "the token is missing" } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Save DNS provider" }));
  expect(await screen.findByText("The token is missing.")).toBeTruthy();
  expect(screen.getByLabelText("Token")).toBeTruthy();
});

test("another provider looks after some domains, and the first one stays", async () => {
  const account = { email: "", directory: "", provider: "cloudflare", fields: {}, resolvers: null };
  const other = { id: "1", domains: ["old.test"], provider: "cloudflare", fields: {} };
  const sent = open("/certificates", {
    "GET acme/providers": { body: [provider] },
    "GET acme/account": { body: { configured: true, account: { ...account, services: [other] } } },
    "PUT acme/account": {},
  });
  expect(await screen.findByText(/for all domains that are not listed below/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Add provider for a domain" }));
  await userEvent.type(screen.getByLabelText("Domains"), "*.Test.else.test");
  await userEvent.type(screen.getByLabelText("Token"), "example");
  await userEvent.click(screen.getByRole("button", { name: "Save DNS provider" }));
  const added = { domains: ["test.else.test"], provider: "cloudflare", fields: { token: "example" } };
  expect(sent[0]?.body).toMatchObject({ provider: "cloudflare", services: [other, added] });
  await userEvent.click(await screen.findByRole("button", { name: "Remove old.test" }));
  expect(sent[1]?.body).toMatchObject({ services: [] });
});
