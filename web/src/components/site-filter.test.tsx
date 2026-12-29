// Choosing the kind of app for the attack filter of a site.
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { Site } from "@/api/model";
import { create } from "@/lib/defaults";

vi.mock("@/api/queries", async (original) => ({
  ...(await original<object>()),
  useStatus: () => ({ data: {} }),
  useDraft: () => ({ data: { apps: [] } }),
}));
const known = [
  { id: "webdav", name: "Nextcloud or WebDAV", parts: [] },
  { id: "git", name: "Git", parts: [] },
];
vi.mock("@/api/apps", () => ({ useBuiltInApps: () => ({ data: known }) }));
vi.mock("@/lib/roles", async (original) => ({ ...(await original<object>()), useAllowed: () => false }));

const { SiteFilter } = await import("./site-filter");
const site = (waf: Site["waf"]): Site => ({ ...create("sites", { name: "cloud" }).body, waf });

test("the app is kept with the other settings, and removed again", async () => {
  const change = vi.fn();
  const view = render(<SiteFilter site={site({ mode: "block", profileId: "p" })} profiles={[]} change={change} />);
  await userEvent.selectOptions(screen.getByLabelText("App"), "Nextcloud or WebDAV");
  expect(change).toHaveBeenLastCalledWith({ waf: { mode: "block", profileId: "p", app: "webdav" } });
  view.rerender(<SiteFilter site={site({ mode: "block", app: "git" })} profiles={[]} change={change} />);
  await userEvent.selectOptions(screen.getByLabelText("App"), "Another app");
  expect(change).toHaveBeenLastCalledWith({ waf: { mode: "block", app: undefined } });
});

test("without the filter there is nothing to choose", () => {
  render(<SiteFilter site={site({ mode: "" })} profiles={[]} change={() => {}} />);
  expect(screen.queryByLabelText("App")).toBeNull();
});

test("a site can choose what virtual patches do", async () => {
  const change = vi.fn();
  const view = render(<SiteFilter site={site({ mode: "learn" })} profiles={[]} change={change} />);
  await userEvent.selectOptions(screen.getByLabelText("Virtual patches"), "Watch");
  expect(change).toHaveBeenLastCalledWith({ waf: { mode: "learn", patches: "watch" } });
  view.rerender(<SiteFilter site={site({ mode: "patches", patches: "block" })} profiles={[]} change={change} />);
  const options = [...screen.getByLabelText<HTMLSelectElement>("Virtual patches").options].map((o) => o.text);
  expect(options).toEqual(["Like all sites", "Block", "Watch"]); // a filter with only patches needs them
  await userEvent.selectOptions(screen.getByLabelText("Virtual patches"), "Like all sites");
  expect(change).toHaveBeenLastCalledWith({ waf: { mode: "patches", patches: undefined } });
});
