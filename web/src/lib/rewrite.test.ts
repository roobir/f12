// The preview of a host rewrite.
import { expect, test } from "vitest";
import { defaults } from "./defaults";
import { advice, example, toApp } from "./rewrite";

const rewrite = (part: object) => ({ ...defaults().rewrites, ...part });

test("a rewrite turns the visitor's name into the app's", () => {
  expect(toApp(rewrite({ match: "a.test", to: "b.lan" }), "a.test")).toBe("b.lan");
  expect(toApp(rewrite({ match: "a.test", to: "b.lan" }), "axtest")).toBeNull();
  expect(toApp(rewrite({ match: "*.home.test", to: "*.cloud.lan" }), "git.home.test")).toBe("git.cloud.lan");
  expect(toApp(rewrite({ regex: true, match: "^(\\w+)\\.(\\w+)\\.test$", to: "$2-$1.lan" }), "x.y.test")).toBe(
    "y-x.lan",
  );
  expect(toApp(rewrite({ regex: true, match: "(", to: "x" }), "a")).toBeNull();
});

test("the example prefers a name that a site has", () => {
  const r = rewrite({ match: "*.home.test", to: "*.lan" });
  expect(example(r, ["other.test", "git.home.test"])).toEqual({ visitor: "git.home.test", app: "git.lan" });
  expect(example(r)).toEqual({ visitor: "app.home.test", app: "app.lan" });
});

test("common mistakes are named", () => {
  expect(advice(rewrite({ match: "*.a.test", to: "b.lan" }))).toMatch(/both sides/);
  expect(advice(rewrite({ match: "a.test", to: "b.lan:8006" }))).toMatch(/pool/);
  expect(advice(rewrite({ match: "a.test", to: "b.lan" }))).toBeNull();
});
