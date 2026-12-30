// Working with lists of endpoints.
import type { Endpoint, EndpointList, Parameter, Suggestion } from "@/api/endpoints";
import type { Draft } from "@/api/queries";
import { count } from "./utils";

export const commonMethods = ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"] as const;

export const types = [
  ["text", "Text"],
  ["whole", "Whole number"],
  ["number", "Number"],
  ["boolean", "Yes or no"],
  ["uuid", "UUID"],
  ["date", "Date"],
  ["date-time", "Date and time"],
  ["email", "Email address"],
  ["base64", "Base64, searched inside"],
] as const;
export const fieldTypes = [...types, ["file", "File"]] as const;

export const places = [
  ["query", "Address"],
  ["path", "Path"],
  ["header", "Header"],
  ["cookie", "Cookie"],
] as const;

export const newEndpoint = (): Endpoint => ({ path: "/", methods: ["GET"], learning: true });
export const newParameter = (place?: Parameter["in"]): Parameter => ({
  name: "",
  type: "text",
  ...(place && { in: place }),
});

/** What an endpoint takes, in a few words. */
export function summary(e: Endpoint): string {
  const body = e.body;
  return [
    e.parameters?.length ? count(e.parameters.length, "parameter") : "",
    e.anyParameter ? "any other parameter" : "",
    body?.schema ? `content like ${body.schema}` : (body?.types.join(", ") ?? ""),
    e.level ? `filter level ${e.level}` : "",
    e.rulesOff?.length ? `${count(e.rulesOff.length, "rule")} off` : "",
  ]
    .filter(Boolean)
    .join("; ");
}

export const matches = (e: Endpoint, typed: string): boolean =>
  `${e.methods.join(" ")} ${e.path} ${e.about ?? ""}`.toLowerCase().includes(typed.trim().toLowerCase());

export const sitesWith = (draft: Draft, id: string): string[] =>
  draft.sites.filter((s) => s.body.waf.endpointsId === id).map((s) => s.body.name);

const key = (e: Endpoint) => `${e.methods.join(" ")} ${e.path}`;
export const keyOf = (s: Suggestion): string => key(s.endpoint);

/** Adds a schema under a name that is free, and returns the name. */
export function placeSchema(schemas: Record<string, unknown>, wanted: string, schema: unknown): string {
  let name = wanted;
  for (let i = 2; schemas[name] !== undefined; i++) name = `${wanted}-${i}`;
  schemas[name] = schema;
  return name;
}

/** The list with what was learned. */
export function accept(list: EndpointList, chosen: Suggestion[]): EndpointList {
  const next = { ...list, endpoints: [...list.endpoints], schemas: { ...list.schemas } };
  for (const s of chosen) {
    const endpoint = structuredClone(s.endpoint);
    const wanted = endpoint.body?.schema;
    if (endpoint.body && wanted && s.schema !== undefined) {
      endpoint.body.schema = placeSchema(next.schemas, wanted, s.schema);
    }
    const at = next.endpoints.findIndex(
      (e) => e.path === s.replaces && e.methods.some((m) => endpoint.methods.includes(m)),
    );
    if (at >= 0) next.endpoints[at] = endpoint;
    else next.endpoints.push(endpoint);
  }
  return next;
}

/** The list without schemas that no endpoint uses. */
export function tidy(list: EndpointList): EndpointList {
  const used = new Set(list.endpoints.map((e) => e.body?.schema));
  const schemas = Object.fromEntries(Object.entries(list.schemas ?? {}).filter(([name]) => used.has(name)));
  return { ...list, schemas: Object.keys(schemas).length > 0 ? schemas : undefined };
}
