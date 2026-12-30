// Importing a description again: what is new in it, what it says otherwise, and what it no longer has. Addresses are the
// same when only the names of their placeholders differ, as in internal/model/endpoints_check.go.
import type { Endpoint, EndpointList } from "@/api/endpoints";
import { placeSchema } from "./endpoints";

/** One method of one address. */
export type Difference = {
  key: string;
  kind: "new" | "changed" | "gone";
  method: string;
  /** From the description, or the list if it is gone. */
  endpoint: Endpoint;
  /** What is different, in words. */
  about?: string;
};

const shape = (path: string) => path.replace(/\/$/, "").replace(/\{[^}]*\}/g, "{}");
const each = (list: EndpointList) =>
  list.endpoints.flatMap((e) => e.methods.map((m) => [`${m} ${shape(e.path)}`, m, e] as const));

export function compare(list: EndpointList, found: EndpointList): Difference[] {
  const have = new Map<string, Endpoint>(each(list).map(([key, , e]) => [key, e]));
  const theirs = new Set(each(found).map(([key]) => key));
  const out: Difference[] = [];
  for (const [key, method, endpoint] of each(found)) {
    const own = have.get(key);
    const about = own && differs(parts(own, list), parts(endpoint, found));
    if (!own) out.push({ key, kind: "new", method, endpoint });
    else if (about) out.push({ key, kind: "changed", method, endpoint, about });
  }
  for (const [key, method, endpoint] of each(list)) {
    if (!theirs.has(key)) out.push({ key, kind: "gone", method, endpoint });
  }
  return out;
}

type Parts = { parameters: Map<string, string>; body: string };

function parts(e: Endpoint, list: EndpointList): Parts {
  const names = [...e.path.matchAll(/\{([^}]*)\}/g)].map(([, name]) => name);
  const parameters = new Map(
    (e.parameters ?? []).map((p) => {
      const name = p.in === "path" ? `part ${names.indexOf(p.name) + 1} of the path` : p.name;
      return [name, stable({ ...p, name })];
    }),
  );
  if (e.anyParameter) parameters.set("any other", "yes");
  const { schema, ...rest } = e.body ?? {};
  const body = e.body ? stable({ ...rest, types: e.body.types.toSorted(), schema: list.schemas?.[schema ?? ""] }) : "";
  return { parameters, body };
}

function differs(own: Parts, theirs: Parts): string {
  const added = [...theirs.parameters.keys()].filter((name) => !own.parameters.has(name));
  const lost = [...own.parameters.keys()].filter((name) => !theirs.parameters.has(name));
  const other = [...theirs.parameters]
    .filter(([name, p]) => (own.parameters.get(name) ?? p) !== p)
    .map(([name]) => name);
  return [
    added.length > 0 && `adds ${added.join(", ")}`,
    lost.length > 0 && `drops ${lost.join(", ")}`,
    other.length > 0 && `other limits for ${other.join(", ")}`,
    own.body !== theirs.body && "other content",
  ]
    .filter(Boolean)
    .join("; ");
}

/** JSON with sorted names, without what is empty or false, so that equal things have equal text. */
const stable = (value: unknown): string =>
  JSON.stringify(value, (_, v) =>
    v && typeof v === "object" && !Array.isArray(v)
      ? Object.fromEntries(
          Object.entries(v)
            .filter(([, x]) => x !== undefined && x !== false)
            .toSorted(([a], [b]) => (a < b ? -1 : 1)),
        )
      : v,
  );

/** The list with the chosen differences. What changes keeps its note, filter level and rules, and learns again. */
export function take(list: EndpointList, found: EndpointList, chosen: Difference[]): EndpointList {
  const schemas = { ...list.schemas };
  const placed = new Map<string, string>(); // names in the description, and in the list
  const leaving = new Set(chosen.filter((d) => d.kind !== "new").map((d) => d.key));
  const kept = list.endpoints.flatMap((e) => {
    const methods = e.methods.filter((m) => !leaving.has(`${m} ${shape(e.path)}`));
    return methods.length > 0 ? [{ ...e, methods }] : [];
  });
  const have = new Map<string, Endpoint>(each(list).map(([key, , e]) => [key, e]));
  const added = chosen
    .filter((d) => d.kind !== "gone")
    .map((d) => {
      const endpoint: Endpoint = { ...structuredClone(d.endpoint), methods: [d.method], learning: true };
      const own = have.get(d.key);
      if (own)
        Object.assign(endpoint, { about: own.about ?? endpoint.about, level: own.level, rulesOff: own.rulesOff });
      const wanted = endpoint.body?.schema;
      if (endpoint.body && wanted) {
        const name = placed.get(wanted) ?? placeSchema(schemas, wanted, found.schemas?.[wanted]);
        placed.set(wanted, name);
        endpoint.body.schema = name;
      }
      return endpoint;
    });
  return { ...list, endpoints: [...kept, ...added], schemas };
}
