// The figures of one site on its own page.
import { act, render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import type { LiveSite } from "@/api/types";
import { defaults } from "@/lib/defaults";
import { open } from "@/test-api";
import { SiteHosts } from "./site-hosts";
import { ResponseChart } from "./traffic-chart";

const busy: LiveSite = { perSecond: 20, errorsPerSecond: 1, refusedPerSecond: 0, listedPerSecond: 0, millis: 12 };
let send = (_: unknown) => {};

async function openSite() {
  vi.stubGlobal(
    "EventSource",
    class {
      onmessage?: (event: { data: string }) => void;
      constructor() {
        send = (sites) =>
          this.onmessage?.({ data: JSON.stringify({ at: Date.now(), engineUp: true, listed: 0, sites, pools: null }) });
      }
      addEventListener() {}
      close() {}
    },
  );
  const site = { ...defaults().sites, id: "s", name: "shop", hostnames: ["shop.example.com"], poolId: "p" };
  const pool = { ...defaults().pools, id: "p", name: "Servers" };
  const draft = [
    { kind: "sites", id: "s", version: 1, body: site },
    { kind: "pools", id: "p", version: 1, body: pool },
  ];
  open("/sites/s", {
    "GET draft": { body: draft },
    "GET attacks/counts": { body: [{ site: "s", blocked: 4, learned: 3, dropped: 0 }] },
  });
  await screen.findByRole("heading", { name: "Performance" });
}

const figure = (name: string) => screen.getByText(name, { selector: "dt" }).nextElementSibling?.textContent;

test("a site shows its own figures, not those of all sites", async () => {
  await openSite();
  expect(figure("Requests/s")).toBe("-");
  act(() => send({ s: busy, other: { ...busy, perSecond: 500 } }));
  expect(figure("Requests/s")).toBe("20");
  expect(figure("Failed requests")).toBe("5.0%");
  expect(figure("Response")).toBe("12 ms");
  expect(figure("Attacks, 24 hours")).toBe("7");
});

test("with several hosts, a site shows who carries it", () => {
  render(
    <SiteHosts
      shares={[
        { host: "", perSecond: 15, errorsPerSecond: 0 },
        { host: "edge", perSecond: 5, errorsPerSecond: 1 },
      ]}
    />,
  );
  expect(screen.getByRole("row", { name: "This host 75% 15 0.0" })).toBeTruthy();
  expect(screen.getByRole("row", { name: "edge 25% 5.0 1.0" })).toBeTruthy();
});

test("a site that is not live says so", async () => {
  await openSite();
  act(() => send({}));
  expect(screen.getByText(/figures as soon as this site is published/)).toBeTruthy();
});

test("an unknown response time is not drawn as zero", () => {
  const point = { at: 1000, requests: 5, errors: 0, millis: 0, sites: {} };
  render(<ResponseChart points={[point]} />);
  expect(screen.getByRole("img", { name: "No figures yet" })).toBeTruthy();
});
