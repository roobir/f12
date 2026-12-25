// The quick search, used with the keyboard only.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { create } from "@/lib/defaults";
import { open } from "@/test-api";

test("Ctrl+K leads to a site", async () => {
  const site = { ...create("sites", { name: "wiki", hostnames: ["wiki.test"] }), version: 1 };
  open("/", { "GET draft": { body: [site] } });
  await screen.findByRole("button", { name: /^Search/ });
  await userEvent.keyboard("{Control>}k{/Control}");
  await userEvent.type(await screen.findByRole("combobox"), "wiki");
  await waitFor(() => expect(screen.getAllByRole("option")).toHaveLength(1));
  await userEvent.keyboard("{Enter}");
  expect(location.pathname).toBe(`/sites/${site.id}`);
  expect(screen.queryByRole("combobox", { name: /Search/ })).toBeNull();
});
