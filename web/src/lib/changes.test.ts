// The words for changed fields.
import { expect, test } from "vitest";
import { describeFields } from "./changes";

test("fields have the names that people see, or at least readable ones", () => {
  expect(describeFields(["hostnames", "waf", "minActive"])).toBe("hostnames, attack filter, min active");
});
