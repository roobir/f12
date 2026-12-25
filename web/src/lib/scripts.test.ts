// Scripts in the interface: what changed, and where a mistake is.
import { expect, test } from "vitest";
import { compare, lineOf, parseHeaders } from "./scripts";

test("a comparison shows removed, kept and new headers", () => {
  const cookie = { name: "set-cookie", value: "a" };
  const server = { name: "server", value: "nginx" };
  expect(compare([cookie, cookie, server], [cookie, { name: "x", value: "1" }])).toEqual([
    { ...cookie, change: "" },
    { ...cookie, change: "removed" },
    { ...server, change: "removed" },
    { name: "x", value: "1", change: "added" },
  ]);
});

test("headers may contain colons, and half typed lines do not count", () => {
  expect(parseHeaders("Origin: https://a.test:1\nacc\n:method: GET")).toEqual([
    { name: "origin", value: "https://a.test:1" },
    { name: ":method", value: "GET" },
  ]);
});

test("a message names its line, unless it is about the whole script", () => {
  expect(lineOf("script:12: ')' expected", "script")).toBe(12);
  expect(lineOf("stopped, because it ran for too long", "script")).toBeUndefined();
});
