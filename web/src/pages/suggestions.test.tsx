// From what was learned to a list, which a person decides.
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Suggestion } from "@/api/endpoints";
import type { Stored } from "@/api/model";
import { create } from "@/lib/defaults";
import { accept } from "@/lib/endpoints";
import { open } from "@/test-api";

const seen = (path: string, more: Partial<Suggestion> = {}): Suggestion => ({
  endpoint: { path, methods: ["GET"], learning: true },
  requests: 3,
  last: 1_798_000_000_000,
  ...more,
});
const site = create("sites", { name: "shop", waf: { mode: "block", recordFrom: ["10.0.0.0/8"] } });
const learned = { pages: 2, suggestions: [seen("/a"), seen("/odd")] };

test("the chosen ones make a list for the site, which only reports", async () => {
  const sent = open(`/endpoints/learned/${site.id}`, {
    "GET draft": { body: [{ ...site, version: 1 }] },
    [`GET endpoints/learned/${site.id}`]: { body: learned },
    "PUT draft": {},
  });
  await userEvent.click(await screen.findByLabelText("Add GET /odd"));
  expect(screen.getByText("1 of 2 chosen")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Make a list for this site" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  const [list, changed] = (sent[0] as { body: [Stored<"endpoints">, Stored<"sites">] }).body;
  expect(list.body.endpoints).toEqual([learned.suggestions[0]?.endpoint]);
  expect(changed.body.waf).toMatchObject({ mode: "block", endpointsId: list.id, endpoints: "watch" });
});

test("what is in the list already is replaced, and a schema never overwrites another", () => {
  const body = { types: ["application/json"], schema: "user" };
  const list = {
    id: "l",
    name: "l",
    endpoints: [{ path: "/users/{id}", methods: ["GET"] }],
    schemas: { user: { type: "object" } },
  };
  const next = accept(list, [
    seen("/users/{id}", { replaces: "/users/{id}" }),
    seen("/users", { endpoint: { path: "/users", methods: ["POST"], body }, schema: { type: "array" } }),
  ]);
  expect(next.endpoints).toHaveLength(2);
  expect(next.endpoints[1]?.body?.schema).toBe("user-2");
  expect(next.schemas).toEqual({ user: { type: "object" }, "user-2": { type: "array" } });
  expect(body.schema).toBe("user");
});
