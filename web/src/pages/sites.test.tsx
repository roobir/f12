// The list of sites with its search, and adding a pool from the page of a site.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Site, Stored } from "@/api/model";
import { defaults } from "@/lib/defaults";
import { admin, open } from "@/test-api";

const site = (id: string, part: Partial<Site> = {}) => ({
  kind: "sites",
  id,
  version: 1,
  body: { ...defaults().sites, id, name: id, hostnames: [`${id}.example.com`], poolId: "pool", ...part },
});
const draft = { body: [site("git"), site("wiki", { maintenance: true }), site("shop", { waf: { mode: "block" } })] };
const enterprise = { body: { ...admin, view: "enterprise" } };

test("sites can be searched and filtered, and the address keeps it", async () => {
  open("/sites", { "GET draft": draft });
  await userEvent.type(await screen.findByRole("searchbox", { name: "Search sites" }), "wik");
  await waitFor(() => expect(screen.queryByRole("link", { name: "git" })).toBeNull());
  expect(screen.getByRole("link", { name: "wiki" })).toBeTruthy();
  expect(location.search).toBe("?q=wik");
  await userEvent.click(screen.getByRole("button", { name: "Clear filters" }));
  await userEvent.click(screen.getByRole("button", { name: /^Blocking/ }));
  expect(screen.getByText("1 of 3 sites")).toBeTruthy();
  expect(location.search).toBe("?show=blocking");
});

test("a search without a result offers the way back", async () => {
  open("/sites?q=nothing", { "GET draft": draft });
  await userEvent.click(await screen.findByRole("button", { name: "Show all sites" }));
  expect(await screen.findByRole("link", { name: "git" })).toBeTruthy();
});

test("a pool added from a new site is chosen, and the site is not saved yet", async () => {
  const stored: unknown[] = [];
  const put = (sent: unknown) => {
    stored.push(...(sent as unknown[]));
    return {};
  };
  const sent = open("/sites/new", {
    "GET me": enterprise,
    "GET draft": () => ({ body: stored }),
    "PUT draft": put,
  });
  await userEvent.type(await screen.findByLabelText("Name"), "photos");
  await userEvent.click(screen.getByRole("button", { name: "Add a new pool" }));
  expect((await screen.findByRole("dialog")).textContent).toContain("Add pool");
  await userEvent.type(screen.getByLabelText("Servers"), "https://10.0.0.5:8006");
  await userEvent.click(screen.getByRole("button", { name: "Add pool" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(sent.length).toBe(1);
  const [check, pool] = (sent[0]?.body ?? []) as [Stored<"monitors">, Stored<"pools">];
  expect(pool.body.monitorId).toBe(check.id);
  expect(pool?.body.name).toBe("photos");
  expect(pool?.body.members[0]).toMatchObject({ address: "10.0.0.5", port: 8006 });
  expect(pool?.body.upstreamTls).toEqual({ enabled: true, verify: false });
  await waitFor(() => expect((screen.getByLabelText("Pool") as HTMLSelectElement).value).toBe(pool?.id));
  expect((screen.getByLabelText("Name") as HTMLInputElement).value).toBe("photos");
});
