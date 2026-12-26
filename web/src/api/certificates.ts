// Looking into certificates, and the ones that F12 signs itself.
import { useQuery } from "@tanstack/react-query";
import { call } from "./client";
import { get } from "./queries";
import type { KeyKind } from "./requests";
import type { Certificate } from "./types";

/** One certificate of a chain, as in internal/certs. */
export type Detail = {
  names: string[];
  subject: string;
  issuer: string;
  selfSigned: boolean;
  notBefore: number;
  notAfter: number;
  serial: string;
  key: string;
  sha256: string;
  pem: string;
};
export type Look = Certificate & { chain: Detail[] };
export type Inspection = { chain: Detail[]; problem: string; sites: Certificate["sites"] };
/** What a host shows visitors for a name. An empty host is the control host itself. */
export type Served = { host: string; name: string; state: "same" | "other" | "none" | "waiting" };
export type Authority = { exists: false } | { exists: true; domains: string[]; certificate: Detail };
export type NewCertificate = { names: string[]; kind: KeyKind; days?: number };

export const useCertificate = (id: string) => useQuery(get<Look>(`certificates/${id}`));
/** The other hosts answer within seconds, so it asks again until all have. */
export const useServed = (id: string) =>
  useQuery({
    ...get<Served[]>(`certificates/${id}/served`),
    refetchInterval: (query) =>
      query.state.dataUpdateCount < 8 && query.state.data?.some((s) => s.state === "waiting") ? 1_500 : 15_000,
  });
export const useAuthority = () => useQuery(get<Authority>("authority"));

export const inspect = (chain: string, key: string): Promise<Inspection> =>
  call("POST", "certificates/inspect", { chain, key });
export const createAuthority = (name: string, domains: string[]): Promise<Authority> =>
  call("PUT", "authority", { name, domains });
export const signWith = (by: "own" | "self", wanted: NewCertificate): Promise<Certificate> =>
  call("POST", `certificates/${by}`, wanted);
