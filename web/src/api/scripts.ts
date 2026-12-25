// Trying a script on an example: the server runs it in an Envoy of its own, which serves nobody.
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { call } from "./client";

export type Header = { name: string; value: string };
export type Trial = {
  /** Why the script did not run to its end. */
  problem?: string;
  /** What the app would get. Without this, the script cannot even be read. */
  request?: Header[];
  /** What the visitor would get. */
  response?: Header[];
  /** What the script answers itself, instead of the app. */
  answer?: Header[];
  body?: string;
  logs?: Header[];
};
export type TrialInput = { name: string; source: string; request: Header[]; response: Header[] };

export const useTrial = (input: TrialInput, enabled: boolean) =>
  useQuery({
    queryKey: ["scripts/try", input],
    queryFn: () => call<Trial>("POST", "scripts/try", input),
    enabled,
    placeholderData: keepPreviousData,
    staleTime: Number.POSITIVE_INFINITY, // the same script does the same again
    retry: false,
  });
