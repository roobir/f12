// The page before signing in, and its picture.
import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { open } from "../test-api";

const signedOut = { "GET me": { status: 401, body: { error: "sign in first" } } };

test("the picture is only for the eye, and the user name has the focus", async () => {
  open("/", signedOut);
  const name = await screen.findByLabelText("User name");
  expect(document.activeElement).toBe(name);
  expect(screen.getAllByRole("img", { name: "F12" })).toHaveLength(1);
  expect(document.querySelector(".gate-flow")?.getAttribute("aria-hidden")).toBe("true");
});

test("the first setup is a long form, so it has no picture", async () => {
  open("/", { ...signedOut, "GET setup": { body: { needed: true } } });
  expect(await screen.findByRole("heading", { name: "Set up F12" })).toBeTruthy();
  expect(document.querySelector(".gate-flow")).toBeNull();
});
