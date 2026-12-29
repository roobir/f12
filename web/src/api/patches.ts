// Virtual patches: what the server knows about them, and what has been decided.
import { useQuery } from "@tanstack/react-query";
import { get } from "./queries";

export type PatchMode = "off" | "watch" | "block";
/** The decisions, as in internal/model/patches.go. */
export type PatchChoices = { new?: PatchMode; modes?: Record<string, PatchMode> };

export type Patch = {
  id: string;
  product: string;
  effect: string;
  about: string;
  group: string;
  /** Which harmless requests it can stop. It then never blocks unless somebody chooses that. */
  caution?: string;
  source: string;
  /** The number of its first rule. */
  rule: number;
};
export type PatchList = { version: string; patches: Patch[] };
export type PatchCounts = Record<string, { requests: number; blocked: number; last: number }>;
export type PatchOffer = { version?: string; changelog?: string; added: number };

export const usePatches = () => useQuery(get<PatchList>("patches"));
export const usePatchCounts = () => useQuery(get<PatchCounts>("patches/counts", { every: 60_000 }));
/** Asks the release list on the internet, so only when someone wants to know. */
export const usePatchOffer = (enabled: boolean) =>
  useQuery({ ...get<PatchOffer>("patches/offer", { enabled }), staleTime: 60_000, retry: false });
