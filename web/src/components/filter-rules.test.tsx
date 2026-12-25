// New rules for the attack filter: what an administrator sees and sends.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { admin, open } from "../test-api";

const pack = (version: string, more = {}) => ({ version, source: "feed", added: 16, removed: 1, gone: [], ...more });
const trial = (more = {}) => pack("4.26.0", { enforceAt: 1_798_600_000, accepted: [], findings: 0, ...more });
const page = (rules: object, more = {}) =>
  open("/attacks", {
    "GET status": { body: { snapshot: { seq: 1 }, engineUp: true, localEngine: true, attackFilter: true } },
    "GET attacks?": { body: [] },
    "GET attacks/counts": { body: [] },
    "GET rules": { body: { active: pack("4.25.3"), kept: [], ...rules } },
    ...more,
  });

test("new rules start with a trial", async () => {
  const sent = page(
    {},
    {
      "GET rules/offer": { body: { version: "4.26.0", changelog: "Better", urgent: true } },
      "POST rules/offer/4.26.0": {},
    },
  );
  await userEvent.click(await screen.findByRole("button", { name: "Check for new rules" }));
  expect(await screen.findByText("They close a serious gap.")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Start trial of seven days" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.request).toBe("POST rules/offer/4.26.0");
});

test("what only the new rules found is one click away", async () => {
  page({ staged: trial({ findings: 2 }) }, { "GET attacks?trial=true": { body: [] } });
  expect(await screen.findByText(/would have blocked 2 requests that 4.25.3 lets through/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Show these requests" }));
  expect((screen.getByLabelText("Outcome") as HTMLSelectElement).value).toBe("trial");
});

test("lost exceptions have to be accepted before new rules can protect", async () => {
  const gone = [
    { site: "shop", ruleId: 942100 },
    { site: "blog", ruleId: 942100 },
  ];
  const sent = page({ staged: trial({ gone }) }, { "PUT rules/trial/accepted": {} });
  await userEvent.click(await screen.findByRole("button", { name: "Continue without these exceptions" }));
  expect(screen.queryByRole("button", { name: "Use now" })).toBeNull();
  await waitFor(() => expect(sent).toEqual([{ request: "PUT rules/trial/accepted", body: { gone: [942100] } }]));
});

test("going back sends what the administrator has seen", async () => {
  const gone = [{ site: "shop", ruleId: 9 }];
  const sent = page({ kept: [pack("4.24.1", { gone })] }, { "POST rules/pack/4.24.1/use": {} });
  await userEvent.click(await screen.findByText("Other versions on this host"));
  expect(screen.getByText(/shop, rule 9/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Use now" }));
  await waitFor(() => expect(sent).toEqual([{ request: "POST rules/pack/4.24.1/use", body: { gone: [9] } }]));
});

test("readers see the version and cannot change it", async () => {
  page({ staged: trial() }, { "GET me": { body: { ...admin, role: "auditor" } } });
  expect(await screen.findByText(/takes over on/)).toBeTruthy();
  for (const name of ["Use now", "End trial", "Load from file", "Check for new rules"]) {
    expect(screen.queryByRole("button", { name })).toBeNull();
  }
});
