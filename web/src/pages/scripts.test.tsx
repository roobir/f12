// Writing a script: templates, the trial while typing, and choosing it on a site.
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { TrialInput } from "@/api/scripts";
import { create } from "@/lib/defaults";
import { admin, open } from "@/test-api";

const me = { "GET me": { body: { ...admin, view: "enterprise" } } };

test("a template is tried, and its mistake is shown with the line", async () => {
  let problem = "";
  const sent = open("/scripts/new", {
    ...me,
    "POST scripts/try": (body) => ({
      body: problem ? { problem } : { request: (body as TrialInput).request, response: [] },
    }),
    "PUT draft": { body: [] },
  });
  await userEvent.selectOptions(await screen.findByLabelText("Start from"), "Hide what the app runs on");
  expect((screen.getByLabelText("Name") as HTMLInputElement).value).toBe("Hide what the app runs on");
  expect(await screen.findByText("The script runs.")).toBeTruthy();
  expect(screen.getAllByText("removed:").length).toBeGreaterThan(0);
  problem = "script:3: '=' expected near 'x'";
  await userEvent.type(screen.getByLabelText("Source"), "x");
  expect(await screen.findByText("Line 3: '=' expected near 'x'")).toBeTruthy();
  expect(screen.queryByLabelText("Start from")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Add script" }));
  expect(sent.some((s) => s.request === "PUT draft")).toBe(true);
});

test("a site runs its scripts in the chosen order", async () => {
  const [one, two] = [create("scripts", { name: "One" }), create("scripts", { name: "Two" })];
  const site = create("sites", { name: "shop", hostnames: ["shop.test"], scriptIds: [one.id] });
  const stored = [one, two, site].map((o) => ({ ...o, version: 1 }));
  const sent = open(`/sites/${site.id}`, { ...me, "GET draft": { body: stored }, "PUT draft": { body: stored } });
  await userEvent.selectOptions(await screen.findByLabelText("Add a script"), "Two");
  await userEvent.click(await screen.findByRole("button", { name: "Run Two earlier" }));
  const items = within(screen.getByRole("button", { name: "Run One earlier" }).closest("ol") as HTMLElement);
  expect(items.getAllByRole("link").map((l) => l.textContent)).toEqual(["Two", "One"]);
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  const put = sent.find((s) => s.request === "PUT draft")?.body as (typeof site)[];
  expect(put[0]?.body.scriptIds).toEqual([two.id, one.id]);
});
