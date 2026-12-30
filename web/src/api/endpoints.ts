// What an app answers to, as in internal/model/endpoints.go.
import { useQuery } from "@tanstack/react-query";
import { get } from "./queries";

export type Parameter = {
  name: string;
  /** Missing in a form. */
  in?: "path" | "query" | "header" | "cookie";
  type: string;
  min?: number;
  max?: number;
  values?: string[];
  pattern?: string;
  required?: boolean;
  many?: boolean;
};
export type EndpointBody = {
  types: string[];
  required?: boolean;
  maxKb?: number;
  schema?: string;
  fields?: Parameter[];
  anyField?: boolean;
  base64?: string[];
};
export type Endpoint = {
  path: string;
  methods: string[];
  about?: string;
  /** Only reports what does not fit here. */
  learning?: boolean;
  parameters?: Parameter[];
  anyParameter?: boolean;
  /** Without it, nothing can be sent. */
  body?: EndpointBody;
  level?: number;
  rulesOff?: number[];
};
export type EndpointList = {
  id: string;
  name: string;
  about?: string;
  endpoints: Endpoint[];
  schemas?: Record<string, unknown>;
  /** Parameters such as utm_source pass, which other sites add to links. */
  tracking?: boolean;
};

/** An endpoint that F12 works out from traffic. */
export type Suggestion = {
  endpoint: Endpoint;
  schema?: unknown;
  /** The path of the endpoint in the list that would become this one. */
  replaces?: string;
  requests: number;
  last: number;
};
export type Learned = { pages: number; suggestions: Suggestion[] };
export type Imported = { list: EndpointList; notes: string[] };

/** Ready-made lists; their IDs are those of the built-in apps. */
export const useKnownEndpoints = () =>
  useQuery({ ...get<EndpointList[]>("endpoints/known"), staleTime: Number.POSITIVE_INFINITY });
export const useLearned = (site: string) => useQuery(get<Learned>(`endpoints/learned/${site}`, { every: 15_000 }));
