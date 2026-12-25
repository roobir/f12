// One-time codes: setting them up, and signing in with them.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { admin, open } from "../test-api";

const signedOut = { "GET me": { status: 401, body: { error: "sign in first" } } };
const secret = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
const address = `otpauth://totp/F12:admin?issuer=F12&secret=${secret}`;

test("signing in asks for a code only from those who use them", async () => {
  const sent = open("/", {
    ...signedOut,
    "POST session": (body) => ({
      status: 401,
      body: {
        error: (body as { code: string }).code ? "this code is not correct" : "enter the code",
        codeNeeded: true,
      },
    }),
  });
  await userEvent.type(await screen.findByLabelText("User name"), "anna");
  expect(screen.queryByLabelText("One-time code")).toBeNull();
  await userEvent.type(screen.getByLabelText("Password"), "her password{Enter}");
  const code = await screen.findByLabelText("One-time code");
  expect(screen.queryByRole("alert")).toBeNull();
  await userEvent.type(code, "123456{Enter}");
  expect((await screen.findByRole("alert")).textContent).toContain("This code is not correct");
  expect(sent.map((s) => s.body)).toEqual([
    { name: "anna", password: "her password", code: "" },
    { name: "anna", password: "her password", code: "123456" },
  ]);
  await userEvent.click(screen.getByRole("button", { name: "Use a recovery code" }));
  expect(screen.getByLabelText("Recovery code")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Start again" }));
  expect((screen.getByLabelText("Password") as HTMLInputElement).value).toBe("");
});

test("turning codes on shows the recovery codes once", async () => {
  const sent = open("/system", {
    "GET me/second-factor": { body: { on: false, recoveryLeft: 0, secret, address } },
    "POST me/second-factor": { body: { recovery: ["AAAA-BBBB-CCCC-DDDD", "EEEE-FFFF-GGGG-HHHH"] } },
  });
  await userEvent.click(await screen.findByRole("button", { name: "Turn on" }));
  const dialog = await screen.findByRole("dialog");
  expect(within(dialog).getByRole("img", { name: /QR code/ })).toBeTruthy();
  expect(within(dialog).getByText("ABCD EFGH IJKL MNOP QRST UVWX YZ23 4567")).toBeTruthy();
  await userEvent.type(within(dialog).getByLabelText("One-time code"), "123456");
  await userEvent.type(within(dialog).getByLabelText("Your password"), "secret words");
  await userEvent.click(within(dialog).getByRole("button", { name: "Turn on" }));
  expect(await screen.findByText("EEEE-FFFF-GGGG-HHHH")).toBeTruthy();
  expect(sent).toEqual([
    { request: "POST me/second-factor", body: { password: "secret words", secret, code: "123456" } },
  ]);
  await userEvent.click(screen.getByRole("button", { name: "I saved them" }));
  await waitFor(() => expect(screen.queryByText("EEEE-FFFF-GGGG-HHHH")).toBeNull());
});

test("an administrator can turn off the codes of someone who lost their phone", async () => {
  const anna = { ...admin, id: "a", name: "anna", secondFactor: true, createdAt: 1, lastSignIn: 0 };
  const sent = open("/users", {
    "GET me": { body: { ...admin, view: "enterprise" } },
    "GET users": { body: [admin, anna] },
    "DELETE users/a/second-factor": {},
  });
  await userEvent.click(await screen.findByRole("button", { name: "Turn off codes" }));
  expect(sent).toEqual([]);
  await userEvent.click(screen.getByRole("button", { name: /Yes, let anna/ }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["DELETE users/a/second-factor"]));
});
