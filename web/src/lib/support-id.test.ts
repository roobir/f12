// Reading the ID that a blocked visitor passes on.
import { expect, test } from "vitest";
import { readSupportId } from "./support-id";

const id = "48cf3a7a-06b5-475b-a55a-af34af056481";

test("an ID is read as people paste it, and its letter explains the block", () => {
  expect(readSupportId(` ${id.toUpperCase()} `)).toEqual({ id });
  expect(readSupportId(`l-${id}`)?.reason).toMatch(/CrowdSec/);
  expect(readSupportId(`T-${id}`)?.reason).toMatch(/limit/);
  expect(readSupportId(`X-${id}`)).toBeUndefined();
  expect(readSupportId("48cf3a7a")).toBeUndefined();
});
