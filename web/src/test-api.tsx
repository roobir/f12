// A pretend server for component tests: answers by "METHOD path" and remembers what was sent.
import { QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import { vi } from "vitest";
import { newQueryClient } from "./api/queries";
import { App } from "./app";

type Answer = { status?: number; body?: unknown } | ((sent: unknown) => { status?: number; body?: unknown });
export type Sent = { request: string; body: unknown };

export const admin = { id: "u", name: "admin", role: "admin", view: "quick", temporaryUntil: 0 };

const quiet: Record<string, Answer> = {
  "GET me": { body: admin },
  "GET status": { body: { snapshot: { seq: 1 }, engineUp: true, localEngine: true, version: "0.1.0" } },
  "GET health": { body: { startedAt: 1_700_000_000, database: "sqlite", problems: [] } },
  "GET changes": { body: null },
  "GET draft": { body: [] },
  "GET hosts": { body: { hosts: [], invited: [], control: [] } },
  "GET certificates": { body: null },
  "GET session/provider": { body: {} },
  "GET admin-sign-in": { body: { on: false } },
  "GET setup": { body: { needed: false } },
};

export function open(path: string, answers: Record<string, Answer>): Sent[] {
  const sent: Sent[] = [];
  const known: Record<string, Answer> = { ...quiet, ...answers };
  vi.stubGlobal("fetch", async (url: string, init: RequestInit) => {
    const request = `${init.method} ${url.replace("/api/v1/", "")}`;
    const body = init.body ? JSON.parse(String(init.body)) : undefined;
    if (init.method !== "GET") sent.push({ request, body });
    const found = known[request] ?? { status: 404, body: { error: `no answer for ${request}` } };
    const answer = typeof found === "function" ? found(body) : found;
    const status = answer.status ?? (answer.body === undefined ? 204 : 200);
    return new Response(status === 204 ? null : JSON.stringify(answer.body), { status });
  });
  history.replaceState(null, "", path);
  render(
    <QueryClientProvider client={newQueryClient()}>
      <App />
    </QueryClientProvider>,
  );
  return sent;
}
