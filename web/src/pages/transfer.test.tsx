// Exporting and importing an installation.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { admin, open } from "../test-api";

const summary = {
  version: "0.1.0",
  createdAt: 1,
  sites: ["git"],
  pools: ["web"],
  certificates: ["*.one.test"],
  provider: "cloudflare",
};

test("exporting asks for the passphrase twice, and for a code from those who use them", async () => {
  const made: Blob[] = [];
  vi.stubGlobal(
    "URL",
    Object.assign(URL, { createObjectURL: (b: Blob) => made.push(b) && "blob:x", revokeObjectURL: vi.fn() }),
  );
  const clicked = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
  const sent = open("/system", {
    "GET me": { body: { ...admin, secondFactor: true } },
    "POST bundle/export": { body: { data: btoa("sealed") } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Export" }));
  const dialog = within(await screen.findByRole("dialog"));
  await userEvent.type(dialog.getByLabelText("Passphrase for the file"), "a long passphrase");
  await userEvent.type(dialog.getByLabelText("Passphrase again"), "a long");
  await userEvent.type(dialog.getByLabelText("Your password"), "mine");
  await userEvent.type(dialog.getByLabelText("One-time code"), "123456");
  expect(dialog.getByText("The two are not the same.")).toBeTruthy();
  expect((dialog.getByRole("button", { name: "Export" }) as HTMLButtonElement).disabled).toBe(true);
  await userEvent.type(dialog.getByLabelText("Passphrase again"), " passphrase");
  await userEvent.click(dialog.getByRole("button", { name: "Export" }));
  await waitFor(() => expect(clicked).toHaveBeenCalled());
  expect(await made[0]?.text()).toBe("sealed");
  expect(sent[0]?.body).toEqual({ passphrase: "a long passphrase", password: "mine", code: "123456" });
});

test("importing shows the content first and what was left out afterwards", async () => {
  const sent = open("/system", {
    "POST bundle/inspect": { body: summary },
    "POST bundle/import": { body: { notes: ["The DNS account was left out."] } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Import" }));
  const dialog = within(await screen.findByRole("dialog"));
  await userEvent.upload(dialog.getByLabelText("File"), new File(["sealed"], "f12.bundle"));
  await userEvent.type(dialog.getByLabelText("Passphrase of the file"), "a long passphrase");
  await userEvent.click(dialog.getByRole("button", { name: "Show what is in it" }));
  expect(await dialog.findByText("*.one.test")).toBeTruthy();
  await userEvent.click(dialog.getByRole("switch", { name: "This is a copy for testing" }));
  await userEvent.click(dialog.getByRole("button", { name: "Load as draft" }));
  expect(await dialog.findByText("The DNS account was left out.")).toBeTruthy();
  const file = { data: btoa("sealed"), passphrase: "a long passphrase" };
  expect(sent.map((s) => s.body)).toEqual([file, { ...file, mode: "replace", lab: true }]);
});
