// The themes: every pair of colours in use can be read, and a choice is kept.
import { readFileSync } from "node:fs";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { themes } from "./lib/theme";
import { open } from "./test-api";

const css = readFileSync("src/themes.css", "utf8");
const tokensOf = (theme: string): Record<string, string> => {
  const body = css.split(`[data-theme="${theme}"] {`)[1]?.split("}")[0] ?? "";
  return Object.fromEntries([...body.matchAll(/--([a-z-]+): (#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]));
};

/** The colour that a tint of an ink makes on a surface, as bg-stop/10 does. */
const tint = (ink = "", on = "", part = 0.1): string =>
  `#${[1, 3, 5]
    .map((i) => {
      const [a, b] = [ink, on].map((hex) => Number.parseInt(hex.slice(i, i + 2), 16)) as [number, number];
      return Math.round(a * part + b * (1 - part))
        .toString(16)
        .padStart(2, "0");
    })
    .join("")}`;

/** The contrast of WCAG, from 1 to 21. */
function contrast(a = "", b = ""): number {
  const light = (hex: string) => {
    const [r = 0, g = 0, bl = 0] = [1, 3, 5].map((i) => {
      const c = Number.parseInt(hex.slice(i, i + 2), 16) / 255;
      return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * bl;
  };
  const [low = 0, high = 0] = [light(a), light(b)].toSorted((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
}

const surfaces = ["canvas", "card", "panel", "input"];
const words = ["text", "muted", "pending", "stop"].flatMap((ink) => surfaces.map((on) => [ink, on, 4.5] as const));
// Shapes, lines and the edges of controls need less.
const shapes = ["ok", "traffic", "control", "live"].flatMap((ink) =>
  ["canvas", "card"].map((on) => [ink, on, 3] as const),
);

test.each(themes)("%s can be read", (theme) => {
  const tokens = tokensOf(theme);
  const faint = [...words, ...shapes, ["on-accent", "accent", 4.5] as const, ["on-live", "live", 4.5] as const]
    .map(([ink, on, least]) => ({ ink, on, least, is: contrast(tokens[ink], tokens[on]) }))
    .filter(({ is, least }) => is < least);
  expect(faint).toEqual([]);
  // Words on a tint: the pill of a blocked request, the page that is open, and the top of the dashboard.
  const tinted = [
    ["stop", "stop", "card"],
    ["stop", "stop", "panel"],
    ["traffic", "traffic", "card"],
    ["muted", "ok", "canvas"],
    ["muted", "stop", "canvas"],
  ]
    .map(([ink = "", of = "", on = ""]) => ({ ink, of, on, is: contrast(tokens[ink], tint(tokens[of], tokens[on])) }))
    .filter(({ is }) => is < 4.5);
  expect(tinted).toEqual([]);
});

test("a chosen theme is used at once and remembered", async () => {
  open("/appearance", {});
  expect(((await screen.findByRole("radio", { name: "Deep slate" })) as HTMLInputElement).checked).toBe(true);
  await userEvent.click(screen.getByRole("radio", { name: "Dark green" }));
  expect(document.documentElement.dataset.theme).toBe("green");
  expect(localStorage.getItem("f12-theme")).toBe("green");
});
