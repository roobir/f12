import { expect, test } from "vitest";
import { asNetwork, describeListing, isOneAddress } from "./listed";

test("reasons of CrowdSec are words", () => {
  const say = (origin: string, scenario: string) => describeListing({ origin, scenario });
  expect(say("CAPI", "crowdsecurity/http-probing")).toBe("Community list: scans websites");
  expect(say("CAPI", "http:bruteforce")).toBe("Community list: guesses passwords");
  expect(say("CAPI", "ssh:bruteforce")).toBe("Community list: guesses passwords");
  expect(say("crowdsec", "crowdsecurity/CVE-2025-1234")).toBe("Found by your CrowdSec: attacks known weaknesses");
  expect(say("cscli", "manual 'ban' from 'localhost'")).toBe("Added by hand");
  expect(say("lists:tor-exit-nodes", "tor")).toBe("List tor-exit-nodes: tor");
  expect(say("new", "something-new")).toBe("new: something-new");
  expect(say("", "")).toBeUndefined();
});

test("one address and a network differ", () => {
  expect(["192.0.2.1/32", "2001:db8::1/128", "192.0.2.0/24", "2001:db8::/32"].map(isOneAddress)).toEqual([
    true,
    true,
    false,
    false,
  ]);
  expect([asNetwork("192.0.2.1"), asNetwork("2001:db8::1")]).toEqual(["192.0.2.1/32", "2001:db8::1/128"]);
});
