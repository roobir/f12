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

test("whom CrowdSec keeps out, and letting one in", async () => {
  const on = { ...status, on: true, connected: true, addresses: 9 };
  const crowdSec = { mode: "watch", url: "http://crowdsec:8080", neverBlock: ["10.0.0.0/8"] };
  const visitor = {
    site: "gone",
    client: "192.0.2.1",
    blocked: 0,
    watched: 41,
    first: 1_798_000_000_000,
    last: 1_798_000_100_000,
    network: "192.0.2.0/24",
    origin: "CAPI",
    scenario: "crowdsecurity/http-probing",
  };
  const now = { listed: true, allowed: false, network: "192.0.2.0/24", until: 1_798_100_000, origin: "", scenario: "" };
  const sent = open("/crowdsec", {
    "GET crowdsec": { body: on },
    "GET draft": { body: [{ kind: "settings", id: "settings", version: 4, body: { ...settings, crowdSec } }] },
    "GET crowdsec/counts": { body: { addresses: 1, sites: [{ site: "gone", blocked: 0, watched: 41 }] } },
    "GET crowdsec/visitors?": { body: [visitor] },
    "GET crowdsec/requests?site=gone&address=192.0.2.1": {
      body: [{ at: 1_798_000_100_000, request: "x", host: "a.test", method: "GET", path: "/.env", blocked: false }],
    },
    "GET crowdsec/address?address=192.0.2.1": { body: now },
    "GET crowdsec/address?address=192.0.2.9": { body: { ...now, listed: false } },
    "PUT draft": { body: [] },
  });
  await screen.findByText("would have been blocked");
  fireEvent.click(await screen.findByText("Community list: scans websites"));
  await screen.findByText("GET a.test/.env");
  expect(screen.getByText("The last 1 of 41 requests")).toBeTruthy();
  type("Is this address listed?", "192.0.2.9");
  fireEvent.click(screen.getByRole("button", { name: "Look it up" }));
  await screen.findByText("No, 192.0.2.9 is not listed. CrowdSec lets it in.");
  fireEvent.click(screen.getByRole("button", { name: "Never block this address" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject([
    { version: 4, body: { ...settings, crowdSec: { neverBlock: ["10.0.0.0/8", "192.0.2.1/32"] } } },
  ]);
});

test("networks that are too large", async () => {
  open("/crowdsec", {
    "GET crowdsec": { body: { ...status, on: true, connected: true, addresses: 3, wide: 2 } },
    "GET draft": { body: [{ kind: "settings", id: "settings", version: 4, body: settings }] },
  });
  await screen.findByText(/^2 networks are so large that F12 leaves them out/);
});
