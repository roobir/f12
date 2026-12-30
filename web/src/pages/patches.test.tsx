import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { open } from "@/test-api";

const patch = (id: string, product: string, more = {}) => ({
  id,
  product,
  effect: "Remote code execution",
  about: "What it stops.",
  group: "web",
  source: "https://example.com",
  rule: 500010,
  ...more,
});
const answers = {
  "GET patches": {
    body: {
      version: "1.0.0",
      patches: [patch("CVE-1", "React"), patch("CVE-2", "Jenkins", { group: "development", caution: "Careful." })],
    },
  },
  "GET patches/counts": { body: { "CVE-2": { requests: 3, blocked: 1, last: 1_700_000_000_000 } } },
  "GET draft": {
    body: [
      {
        kind: "settings",
        id: "settings",
        version: 4,
        body: { trustedProxies: ["192.0.2.0/24"], http3: true, publicHttpsPort: 443, patches: { new: "block" } },
      },
    ],
  },
  "PUT draft": {},
};

test("a decision for one patch keeps all other settings", async () => {
  const sent = open("/patches", answers);
  const react = await screen.findByLabelText<HTMLSelectElement>("What the patch for CVE-1 does");
  expect(react.value).toBe("block");
  expect(screen.getByLabelText<HTMLSelectElement>("What the patch for CVE-2 does").value).toBe("watch");
  expect(screen.getByText(/Found 3 requests in 30 days, 1 blocked/)).toBeTruthy();
  await userEvent.selectOptions(react, "off");
  await waitFor(() => expect(sent.length).toBe(1));
  expect(sent[0]?.body).toEqual([
    {
      kind: "settings",
      id: "settings",
      version: 4,
      body: {
        trustedProxies: ["192.0.2.0/24"],
        http3: true,
        publicHttpsPort: 443,
        tryForSecs: 10,
        patches: { new: "block", modes: { "CVE-1": "off" } },
      },
    },
  ]);
});

test("searching narrows what a button for all of them changes", async () => {
  const sent = open("/patches", answers);
  await userEvent.type(await screen.findByLabelText("Search patches"), "jenkins");
  expect(within(screen.getByRole("main")).queryByText("React")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Block these" }));
  await waitFor(() => expect(sent.length).toBe(1));
  expect(JSON.stringify(sent[0]?.body)).toContain('"modes":{"CVE-2":"block"}');
});

test("patches that are off everywhere can be switched on for one site", async () => {
  const [settings] = answers["GET draft"].body;
  const site = { kind: "sites", id: "s1", version: 7, body: { id: "s1", name: "Shop", waf: { mode: "learn" } } };
  const sent = open("/patches", {
    ...answers,
    "GET draft": { body: [{ ...settings, body: { ...settings?.body, patches: { new: "off" } } }, site] },
  });
  expect((await screen.findByLabelText<HTMLSelectElement>("On all sites")).value).toBe("off");
  await userEvent.selectOptions(screen.getByLabelText("Virtual patches on Shop"), "block");
  await waitFor(() => expect(sent.length).toBe(1));
  expect(sent[0]?.body).toMatchObject([{ id: "s1", version: 7, body: { waf: { mode: "learn", patches: "block" } } }]);
});

test("decisions for single patches can be forgotten together", async () => {
  const [settings] = answers["GET draft"].body;
  const patches = { new: "off", modes: { "CVE-1": "watch", "CVE-2": "block" } };
  const sent = open("/patches", {
    ...answers,
    "GET draft": { body: [{ ...settings, body: { ...settings?.body, patches } }] },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Forget these decisions" }));
  await waitFor(() => expect(sent.length).toBe(1));
  expect(sent[0]?.body).toMatchObject([{ body: { patches: { new: "off" } } }]);
  expect(JSON.stringify(sent[0]?.body)).not.toContain("modes");
});
