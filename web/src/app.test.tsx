// The interface as people use it, against a pretend server.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { Site } from "./api/model";
import { defaults } from "./lib/defaults";
import { admin, open } from "./test-api";

const signedOut = { "GET me": { status: 401, body: { error: "sign in first" } } };

test("a failed sign-in keeps the name and says why", async () => {
  open("/", { ...signedOut, "POST session": { status: 401, body: { error: "the name or password is not correct" } } });
  await userEvent.type(await screen.findByLabelText("User name"), "nico");
  await userEvent.type(screen.getByLabelText("Password"), "wrong");
  await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
  expect(await screen.findByText("The name or password is not correct.")).toBeTruthy();
  await new Promise((done) => setTimeout(done, 50)); // the reads that follow must not reset the form
  expect((screen.getByLabelText("User name") as HTMLInputElement).value).toBe("nico");
  expect(screen.getByRole("alert")).toBeTruthy();
});

test("a new installation asks for the setup code", async () => {
  open("/", { ...signedOut, "GET setup": { body: { needed: true } } });
  expect(await screen.findByLabelText("Setup code")).toBeTruthy();
});

test("Quick mode saves a site with its pool and rewrite", async () => {
  const sent = open("/sites/new", { "PUT draft": { body: [] } });
  await userEvent.type(await screen.findByLabelText("Hostname"), "photos.example.com");
  await userEvent.type(screen.getByLabelText("Send traffic to"), "https://photos.cloud.example.com");
  expect(screen.getByRole("switch", { name: "Rewrite the hostname" }).getAttribute("aria-checked")).toBe("true");
  await userEvent.click(screen.getByRole("button", { name: "Add site" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  const objects = sent[0]?.body as { kind: string; body: Record<string, unknown> }[];
  expect(objects.map((o) => o.kind)).toEqual(["monitors", "pools", "sites", "rewrites"]);
  expect(objects[3]?.body).toMatchObject({ match: "photos.example.com", to: "photos.cloud.example.com" });
});

test("problems appear at the field they belong to", async () => {
  const problem = { kind: "sites", id: "x", field: "hostnames", message: "photos: already used by Git" };
  open("/sites/new", {
    "PUT draft": { status: 422, body: { error: "some settings need attention", problems: [problem] } },
  });
  const host = await screen.findByLabelText("Hostname");
  await userEvent.type(host, "photos.example.com");
  await userEvent.type(screen.getByLabelText("Send traffic to"), "http://10.0.0.5");
  await userEvent.click(screen.getByRole("button", { name: "Add site" }));
  await waitFor(() => expect(host.getAttribute("aria-invalid")).toBe("true"));
  const help = document.getElementById(host.getAttribute("aria-describedby") ?? "");
  expect(help?.textContent).toContain(problem.message);
});

test("publishing shows what will change first", async () => {
  const sent = open("/", {
    "GET changes": { body: [{ kind: "sites", id: "git", name: "Git", what: "removed" }] },
    "POST publish": { body: { seq: 2 } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Review and publish" }));
  const dialog = await screen.findByRole("dialog");
  expect(within(dialog).getByText("removed")).toBeTruthy();
  await userEvent.type(within(dialog).getByLabelText("Comment"), "clean up");
  await userEvent.click(within(dialog).getByRole("button", { name: "Publish" }));
  await waitFor(() => expect(sent).toEqual([{ request: "POST publish", body: { comment: "clean up" } }]));
});

test("a stored site with missing fields can still be opened", async () => {
  const {
    allowFrom: _a,
    rules: _r,
    ...old
  } = { ...defaults().sites, id: "git", name: "Git", hostnames: ["git.example.com"] };
  const site = { kind: "sites", id: "git", version: 3, body: { ...old, rules: null } as unknown as Site };
  open("/sites/git", { "GET me": { body: { ...admin, view: "enterprise" } }, "GET draft": { body: [site] } });
  expect(await screen.findByText(/No rules: every request/)).toBeTruthy();
});

test("a reader sees sites but no way to change them", async () => {
  open("/", { "GET me": { body: { ...admin, role: "reader" } } });
  expect(await screen.findByText("No sites yet")).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Add site" })).toBeNull();
});
