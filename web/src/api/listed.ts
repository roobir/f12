// Whom CrowdSec kept out, as in internal/store/listed.go.
import { useQuery } from "@tanstack/react-query";
import { get, search } from "./queries";

/** Requests of one address to one site. Times are in milliseconds. */
export type Listed = {
  site: string;
  client: string;
  blocked: number;
  /** Would have been blocked, but F12 was only watching. */
  watched: number;
  first: number;
  last: number;
  /** What the decision is about: this address or a network. Empty if F12 does not know it any more. */
  network: string;
  origin: string;
  scenario: string;
};
export type ListedRequest = {
  at: number;
  /** The support ID, without its letter. */
  request: string;
  host: string;
  method: string;
  path: string;
  /** Empty for the control host. */
  node?: string;
  blocked: boolean;
};
export type ListedCounts = { addresses: number; sites: { site: string; blocked: number; watched: number }[] };
/** What F12 knows about an address now. The rest only counts if it is listed. */
export type ListedNow = {
  listed: boolean;
  allowed: boolean;
  network: string;
  until: number;
  origin: string;
  scenario: string;
};

export const listedPage = 50; // as in internal/api/listed.go

const query = (values: Record<string, string>): string =>
  new URLSearchParams(Object.entries(values).filter(([, value]) => value !== "")).toString();

export type ListedFilter = { site: string; address: string; offset: number };

export const useListed = ({ site, address, offset }: ListedFilter) =>
  useQuery(
    get<Listed[]>(`crowdsec/visitors?${query({ site, address, offset: offset ? String(offset) : "" })}`, {
      every: offset ? undefined : 10_000,
    }),
  );
export const useListedRequests = (site: string, address: string) =>
  useQuery(get<ListedRequest[]>(`crowdsec/requests?${query({ site, address })}`));
export const useListedById = (id: string) => useQuery(search<Listed>(`crowdsec/request/${id}`, id !== ""));
export const useListedNow = (address: string) =>
  useQuery({ ...get<ListedNow>(`crowdsec/address?${query({ address })}`, { enabled: address !== "" }), retry: false });
export const useListedCounts = (enabled = true) =>
  useQuery(get<ListedCounts>("crowdsec/counts", { enabled, every: 30_000 }));
