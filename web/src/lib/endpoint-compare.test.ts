// Comparing a list with a newer description.
import { expect, test } from "vitest";
import type { Endpoint, EndpointList } from "@/api/endpoints";
import { compare, take } from "./endpoint-compare";

const list = (endpoints: Endpoint[], schemas?: Record<string, unknown>): EndpointList => ({
  id: "l",
  name: "l",
  endpoints,
  schemas,
});
const json = (schema: string) => ({ types: ["application/json"], schema });

test("the names of placeholders and schemas, and the order, make no difference", () => {
  const own = list(
    [
      {
        path: "/a/{id}/",
        methods: ["GET", "PUT"],
        level: 2,
        parameters: [{ name: "id", in: "path", type: "whole" }],
        body: json("x"),
      },
    ],
    { x: { type: "object", title: "A" } },
  );
  const parameters = [{ name: "key", in: "path" as const, type: "whole", required: false }];
  const theirs = list(
    ["PUT", "GET"].map((m) => ({ path: "/a/{key}", methods: [m], parameters, body: json("y") })),
    { y: { title: "A", type: "object" } },
  );
  expect(compare(own, theirs)).toEqual([]);
});

test("one method of an endpoint changes, and keeps its level", () => {
  const own = list([{ path: "/a", methods: ["GET", "POST"], level: 3, about: "mine", body: json("x") }], { x: {} });
  const theirs = list(
    [
      { path: "/a", methods: ["GET"], body: json("x") },
      { path: "/a", methods: ["POST"], body: json("x") },
      { path: "/b", methods: ["POST"], body: json("x") },
    ],
    { x: { type: "object" } },
  );
  const found = compare(own, theirs);
  expect(found.map((d) => [d.kind, d.key, d.about])).toEqual([
    ["changed", "GET /a", "other content"],
    ["changed", "POST /a", "other content"],
    ["new", "POST /b", undefined],
  ]);
  const next = take(own, theirs, found.slice(1));
  expect(next.endpoints).toEqual([
    { path: "/a", methods: ["GET"], level: 3, about: "mine", body: json("x") },
    { path: "/a", methods: ["POST"], learning: true, level: 3, about: "mine", body: json("x-2"), rulesOff: undefined },
    { path: "/b", methods: ["POST"], learning: true, body: json("x-2") },
  ]);
  expect(next.schemas).toEqual({ x: {}, "x-2": { type: "object" } });
});
