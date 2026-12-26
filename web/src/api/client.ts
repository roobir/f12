// The one place that talks to the API.
import type { Problem } from "./types";

/** An answer other than success, with the problems per field if there are any. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
    readonly problems: Problem[] = [],
    /** The password was right, and a one-time code is missing or wrong. */
    readonly codeNeeded = false,
    /** Nobody knows whether F12 did it: the connection broke, or a proxy before F12 answered instead. */
    readonly lost = false,
  ) {
    super(message);
  }
}

export async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  let answer: Response;
  try {
    answer = await fetch(`/api/v1/${path}`, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "F12 does not answer. Check that the container is running, then try again.", [], false, true);
  }
  if (answer.status === 204) return undefined as T;
  const text = await answer.text();
  let json: unknown;
  try {
    json = JSON.parse(text);
  } catch {
    throw new ApiError(
      answer.status,
      `F12 gave an unexpected answer (${answer.status}).`,
      [],
      false,
      answer.status >= 502,
    );
  }
  if (answer.ok) return json as T;
  const failure = json as { error: string; problems?: Problem[]; codeNeeded?: boolean };
  throw new ApiError(answer.status, sentence(failure.error), failure.problems, failure.codeNeeded);
}

/** The API writes messages in lower case, as Go programs do; people read sentences. */
export function sentence(text: string): string {
  const start = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(start) ? start : `${start}.`;
}
