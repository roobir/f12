import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Stored } from "@/api/model";
import { create } from "@/lib/defaults";
import { open } from "@/test-api";

const git = {
  id: "git",
  name: "Git",
  about: "Allows push and pull.",
  parts: [{ name: "Push", pathKind: "regex", path: "^/x", body: true }],
};
const answers = { "GET apps": { body: [git] }, "PUT draft": {} };

test("a built-in app can be copied, and the copy remembers where it is from", async () => {
  const sent = open("/apps", answers);
  await userEvent.click(await screen.findByRole("button", { name: "Copy Git" }));
  await waitFor(() => expect(sent.length).toBe(1));
  const [copy] = (sent[0] as { body: Stored<"apps">[] }).body;
  expect(copy).toMatchObject({ kind: "apps", version: 0, body: { name: "Git (copy)", base: "git", parts: git.parts } });
  expect(copy?.id).not.toBe("git");
  expect(copy?.body.id).toBe(copy?.id);
});

test("an own app is saved with the fields that are not searched", async () => {
  const sent = open("/apps/new", answers);
  await userEvent.type(await screen.findByLabelText("Name"), "Wiki");
  await userEvent.type(screen.getByLabelText("Name of this part"), "Pages");
  await userEvent.type(screen.getByLabelText("Path"), "pages");
  await userEvent.type(screen.getByLabelText("Fields of the body not to search"), "json.content html");
  await userEvent.click(screen.getByRole("button", { name: "Add app" }));
  await waitFor(() => expect(sent.length).toBe(1));
  expect((sent[0] as { body: Stored<"apps">[] }).body[0]?.body).toMatchObject({
    name: "Wiki",
    parts: [{ name: "Pages", pathKind: "prefix", path: "/pages", fields: ["json.content", "html"] }],
  });
});

test("an app that a site uses cannot be deleted", async () => {
  const app = create("apps", { name: "Wiki" });
  const site = create("sites", { name: "wiki", waf: { mode: "block", app: app.id } });
  open(`/apps/${app.id}`, {
    ...answers,
    "GET draft": {
      body: [
        { ...app, version: 1 },
        { ...site, version: 1 },
      ],
    },
  });
  expect(await screen.findByText("In use by wiki")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Delete app" })).toBeNull();
});
