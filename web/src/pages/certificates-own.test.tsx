// Certificates that F12 signs itself, and looking into them.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { open } from "@/test-api";

const detail = {
  names: ["*.home.example"],
  subject: "*.home.example",
  issuer: "F12 sites: Home",
  selfSigned: false,
  notBefore: 1_700_000_000,
  notAfter: 4_000_000_000,
  serial: "01:02",
  key: "ECDSA P-256",
  sha256: "AB:CD",
  pem: "-----BEGIN CERTIFICATE-----\n",
};
const certificate = {
  id: "c",
  names: ["*.home.example"],
  source: "own",
  status: "ready",
  requested: false,
  keyKind: "",
  notAfter: 4_000_000_000,
  lastError: "",
  failures: 0,
  retryAt: 0,
  sites: [{ id: "s", name: "git" }],
};
const base = { "GET acme/account": { body: { configured: false } }, "GET acme/providers": { body: [] } };
const authority = { exists: true, domains: ["home.example"], certificate: { ...detail, subject: "F12 sites: Home" } };

test("the way to a certificate leads through the own authority", async () => {
  let created = false;
  const sent = open("/certificates", {
    ...base,
    "GET certificates": { body: [] },
    "GET authority": () => ({ body: created ? authority : { exists: false } }),
    "PUT authority": () => {
      created = true;
      return { body: authority };
    },
    "POST certificates/own": { body: certificate },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Add certificate" }));
  await userEvent.click(await screen.findByRole("button", { name: /F12's own authority/ }));
  expect(await screen.findByText("Not for public sites.")).toBeTruthy();
  await userEvent.type(screen.getByLabelText("Domains"), "home.example");
  await userEvent.click(screen.getByRole("button", { name: "Create authority" }));
  await userEvent.type(await screen.findByLabelText("Names"), "*.home.example");
  await userEvent.click(screen.getByRole("button", { name: "Create certificate" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(sent.map((s) => s.body)).toEqual([
    { name: "", domains: ["home.example"] },
    { names: ["*.home.example"], kind: "ecdsa-p256" },
  ]);
  expect(screen.getByRole("button", { name: "Download f12-authority.crt" })).toBeTruthy();
});

test("a certificate says what visitors get from each host", async () => {
  open("/certificates", {
    ...base,
    "GET authority": { body: authority },
    "GET certificates": { body: [certificate, { ...certificate, id: "d", names: ["old.example"], sites: [] }] },
    "GET certificates/c": { body: { ...certificate, chain: [detail] } },
    "GET certificates/c/served": {
      body: [
        { host: "", name: "git.home.example", state: "same" },
        { host: "f12-2", name: "git.home.example", state: "other" },
      ],
    },
  });
  expect(await screen.findByText("No live site uses it.")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Look into *.home.example" }));
  const dialog = within(await screen.findByRole("dialog"));
  expect(await dialog.findByText("AB:CD")).toBeTruthy();
  expect(await dialog.findByText("This certificate, for 1 name")).toBeTruthy();
  expect(dialog.getByText(/on f12-2: Another certificate/)).toBeTruthy();
});

test("a page that fails leaves the menu and the other pages alone", async () => {
  vi.spyOn(console, "error").mockImplementation(() => undefined);
  open("/certificates", {
    ...base,
    "GET authority": { body: { exists: false } },
    "GET certificates": { body: [certificate] },
    "GET certificates/c": { body: { ...certificate, chain: [{ ...detail, names: null }] } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Look into *.home.example" }));
  expect(await screen.findByText("This page has a fault and cannot be shown.")).toBeTruthy();
  await userEvent.click(screen.getByRole("link", { name: "Dashboard" }));
  await waitFor(() => expect(screen.queryByText("This page has a fault and cannot be shown.")).toBeNull());
});

test("an import shows what is in it, and refuses a key that does not fit", async () => {
  const sent = open("/certificates", {
    ...base,
    "GET authority": { body: { exists: false } },
    "GET certificates": { body: [] },
    "POST certificates/inspect": { body: { chain: [detail], problem: "they do not form a pair", sites: [] } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Add certificate" }));
  await userEvent.click(await screen.findByRole("button", { name: /You already have a certificate/ }));
  await userEvent.type(screen.getByLabelText("Certificate and chain (PEM)"), "chain");
  await userEvent.type(screen.getByLabelText("Private key (PEM)"), "key");
  await userEvent.click(screen.getByRole("button", { name: "Look at it first" }));
  expect(await screen.findByText("They do not form a pair.")).toBeTruthy();
  expect((screen.getByRole("button", { name: "Import certificate" }) as HTMLButtonElement).disabled).toBe(true);
  expect(sent.map((s) => s.request)).toEqual(["POST certificates/inspect"]);
});
