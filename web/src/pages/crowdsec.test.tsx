import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const status = { on: false, connected: false, addresses: 0, lastNews: 0, keyStored: false };
const settings = { trustedProxies: ["192.0.2.0/24"], http3: true, publicHttpsPort: 443 };
const type = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

test("the key is tested, and saved apart from the draft", async () => {
  const sent = open("/crowdsec", {
    "GET crowdsec": { body: status },
    "GET draft": { body: [{ kind: "settings", id: "settings", version: 4, body: settings }] },
    "POST crowdsec/check": {},
    "PUT draft": { body: [] },
    "PUT crowdsec/key": {},
  });
  await screen.findByLabelText("Address");
  type("Listed addresses", "block");
  type("Address", "http://crowdsec:8080");
  type("Key", "b0uncer");
  fireEvent.click(screen.getByRole("button", { name: "Test connection" }));
  await screen.findByText("CrowdSec accepts the key");
  fireEvent.click(screen.getByRole("button", { name: "Save changes" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toContain("PUT crowdsec/key"));
  const [draft, key] = sent.slice(-2);
  expect(JSON.stringify(draft?.body)).not.toContain("b0uncer");
  expect(draft?.body).toMatchObject([
    { version: 4, body: { ...settings, crowdSec: { mode: "block", url: "http://crowdsec:8080" } } },
  ]);
  expect(key?.body).toEqual({ url: "http://crowdsec:8080", key: "b0uncer" });
});

test("a key for another address does not count as stored", async () => {
  const crowdSec = { mode: "block", url: "http://crowdsec:8080", neverBlock: [] };
  open("/crowdsec", {
    "GET crowdsec": {
      body: { ...status, on: true, keyStored: true, addresses: 12345, problem: "CrowdSec did not answer" },
    },
    "GET draft": { body: [{ kind: "settings", id: "settings", version: 4, body: { ...settings, crowdSec } }] },
  });
  await screen.findByText("Stored. Leave empty to keep it.");
  screen.getByText("12,345");
  screen.getByText(/CrowdSec did not answer\. Sites stay open/);
  type("Address", "http://elsewhere:8080");
  screen.getByText("F12 never shows it again.");
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Test connection" }).disabled).toBe(true);
});
