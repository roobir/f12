import { expect, test } from "vitest";
import { returnAddresses } from "./visitors";

test("return addresses carry the public port only when it is unusual", () => {
  expect(returnAddresses(["a.test", "b.test"], 443)).toEqual([
    "https://a.test/.f12/callback",
    "https://b.test/.f12/callback",
  ]);
  expect(returnAddresses(["a.test"], 8443)).toEqual(["https://a.test:8443/.f12/callback"]);
});
