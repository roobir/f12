// The script to begin with, and the example that a script is tried on.
import type { Header } from "@/api/scripts";

/** Shown to somebody who starts with an empty page. */
export const blank = `-- Runs before the request goes to the app.
function envoy_on_request(h)
  local path = h:headers():get(":path")
end

-- Runs before the answer goes to the visitor.
function envoy_on_response(h)
end
`;

export type Example = { method: string; path: string; host: string; extra: string };

/** One header per line, such as "Accept: text/html". Lines without a colon are still being typed. */
export const parseHeaders = (text: string): Header[] =>
  text.split("\n").flatMap((line) => {
    const colon = line.indexOf(":", 1);
    return colon < 1 ? [] : [{ name: line.slice(0, colon).trim().toLowerCase(), value: line.slice(colon + 1).trim() }];
  });

export const requestOf = ({ method, path, host, extra }: Example): Header[] => [
  { name: ":method", value: method },
  { name: ":path", value: path },
  { name: ":authority", value: host },
  { name: "x-forwarded-for", value: "203.0.113.7" },
  { name: "x-forwarded-proto", value: "https" },
  ...parseHeaders(extra),
];

/** A typical answer of an app, with things that scripts like to change. */
export const typicalAnswer: Header[] = [
  { name: ":status", value: "200" },
  { name: "content-type", value: "text/html" },
  { name: "server", value: "nginx/1.24.0" },
  { name: "x-powered-by", value: "PHP/8.3" },
  { name: "set-cookie", value: "session=abc123; Path=/" },
];

export type Line = Header & { change: "" | "added" | "removed" };

/** What became of a list of headers: first what was there before, then what is new. */
export function compare(before: Header[], after: Header[]): Line[] {
  const left = [...after];
  const old = before.map((h): Line => {
    const i = left.findIndex((other) => other.name === h.name && other.value === h.value);
    if (i >= 0) left.splice(i, 1);
    return { ...h, change: i >= 0 ? "" : "removed" };
  });
  return [...old, ...left.map((h): Line => ({ ...h, change: "added" }))];
}

/** The line that a message is about: "My script:3: ')' expected near 'x'". */
export function lineOf(problem: string, name: string): number | undefined {
  const found = problem.startsWith(`${name}:`) && /^\d+/.exec(problem.slice(name.length + 1));
  return found ? Number(found[0]) : undefined;
}
