import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { create } from "./lib/defaults";
import { open } from "./test-api";

const site = create("sites");
const stored = {
  kind: "sites",
  id: "s",
  version: 1,
  body: { ...site.body, id: "s", name: "photos", hostnames: ["photos.example.com"], waf: { mode: "learn" } },
};
const answer = { method: "GET", path: "/", about: "A case", rules: [], levels: [true, true, true, true] };
const result = {
  site: "photos",
  profile: "F12 default",
  version: "0.1.2",
  rules: "4.25.3",
  at: 1_700_000_000,
  level: 1,
  threshold: 5,
  bodyKb: 128,
  mode: "learn",
  millis: 5,
  answers: [
    { ...answer, id: "a", kind: "sql", stopped: true, without: true },
    { ...answer, id: "b", kind: "sql", stopped: false, without: true },
    { ...answer, id: "c", kind: "git", stopped: true, without: true },
  ],
};
const answers = {
  "GET draft": { body: [stored] },
  "GET attacks/counts": { body: [{ site: "s", blocked: 0, learned: 3, dropped: 0 }] },
  "GET attacks/rules/s": { body: [{ id: 942100, message: "SQL found", requests: 3 }] },
  "GET attacks?site=s": { body: [] },
  "POST attacks/test/s": { body: result },
};

test("a site shows its attacks, and its filter can be tested", async () => {
  const sent = open("/sites/s", answers);
  expect(await screen.findByText(/SQL found/)).toBeTruthy();
  expect(screen.getByRole("link", { name: "All attacks of this site" }).getAttribute("href")).toBe(
    "/attacks?site=s#events",
  );
  await userEvent.click(screen.getByRole("button", { name: "Test the filter" }));
  expect(await screen.findByText(/would stop 1 of 2 attacks, and 1 of 1/)).toBeTruthy();
  expect(screen.getByText(/exceptions let 1 more attack through/)).toBeTruthy();
  expect(sent.map((s) => s.request)).toEqual(["POST attacks/test/s"]);
});
