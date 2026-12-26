// Certificate requests: from the names to the signed certificate.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const waiting = {
  id: "c",
  names: ["pay.example.com"],
  source: "request",
  status: "pending",
  requested: true,
  notAfter: 0,
  lastError: "",
  failures: 0,
  retryAt: 0,
  sites: [],
};
const request = {
  names: ["pay.example.com"],
  kind: "ecdsa-p256",
  subject: {},
  csr: "-----BEGIN CERTIFICATE REQUEST-----",
};

test("a request is created, handed over and completed", async () => {
  let created = false;
  const sent = open("/certificates", {
    "GET authority": { body: { exists: false } },
    "GET acme/account": { body: { configured: false } },
    "GET acme/providers": { body: [] },
    "GET certificates": () => ({ body: created ? [waiting] : null }),
    "GET certificates/c/request": { body: request },
    "POST certificates/requests": () => {
      created = true;
      return { body: { id: "c" } };
    },
    "PUT certificates/c/signed": {},
  });
  await userEvent.click(await screen.findByRole("button", { name: "Add certificate" }));
  await userEvent.click(await screen.findByRole("button", { name: /Your company's authority/ }));
  await userEvent.type(screen.getByLabelText("Names"), "pay.example.com");
  await userEvent.type(screen.getByLabelText("Country"), "ae");
  await userEvent.click(screen.getByRole("button", { name: "Create request" }));
  const text = (await screen.findByLabelText("Request text")) as HTMLTextAreaElement;
  expect(text.value).toContain("CERTIFICATE REQUEST");
  expect(sent[0]?.body).toEqual({ names: ["pay.example.com"], kind: "ecdsa-p256", subject: { country: "AE" } });
  await userEvent.type(screen.getByLabelText("Certificate and chain (PEM)"), "signed");
  await userEvent.click(screen.getByRole("button", { name: "Install certificate" }));
  await waitFor(() => expect(sent.at(-1)).toEqual({ request: "PUT certificates/c/signed", body: { chain: "signed" } }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(screen.getByText("Waiting for your authority")).toBeTruthy();
});

test("a certificate is ordered with the chosen kind of key", async () => {
  const ordered = { ...waiting, names: ["*.example.com"], source: "acme", keyKind: "ecdsa-p384" };
  const sent = open("/certificates?for=app.example.com", {
    "GET authority": { body: { exists: false } },
    "GET certificates": { body: [ordered] },
    "GET acme/account": { body: { configured: true, account: { provider: "cloudflare", fields: {}, resolvers: [] } } },
    "POST certificates": {},
  });
  await userEvent.selectOptions(await screen.findByLabelText("Key"), "ecdsa-p384");
  const orders = screen.getAllByRole("button", { name: "Order certificate" });
  await userEvent.click(orders.at(-1) as HTMLElement);
  await waitFor(() => expect(sent[0]?.body).toEqual({ names: ["*.example.com"], kind: "ecdsa-p384" }));
  expect(screen.getByText("ECDSA P-384")).toBeTruthy();
});
