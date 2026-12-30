// The live stream must not outlive the page that opened it.
import { QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { LiveProvider } from "./live";
import { newQueryClient } from "./queries";

test("a page that is left closes its stream, and opens one again when it comes back", () => {
  let open = 0;
  vi.stubGlobal(
    "EventSource",
    class {
      constructor() {
        open++;
      }
      addEventListener() {}
      close() {
        open--;
      }
    },
  );
  const page = render(
    <QueryClientProvider client={newQueryClient()}>
      <LiveProvider>page</LiveProvider>
    </QueryClientProvider>,
  );
  expect(open).toBe(1);
  window.dispatchEvent(new Event("pagehide"));
  expect(open).toBe(0);
  window.dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true }));
  expect(open).toBe(1);
  page.unmount();
  expect(open).toBe(0);
});
