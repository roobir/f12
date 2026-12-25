// Certificates that an authority signs by hand.
import { call } from "./client";

export type KeyKind = "ecdsa-p256" | "ecdsa-p384" | "rsa-2048" | "rsa-3072" | "rsa-4096";
export type Subject = { organization?: string; unit?: string; locality?: string; state?: string; country?: string };
export type NewRequest = { names: string[]; kind: KeyKind; subject: Subject };
export type OpenRequest = NewRequest & { csr: string };

export const createRequest = (request: NewRequest): Promise<{ id: string }> =>
  call("POST", "certificates/requests", request);
export const renewByRequest = (id: string): Promise<{ id: string }> => call("POST", `certificates/${id}/request`);
export const installSigned = (id: string, chain: string): Promise<unknown> =>
  call("PUT", `certificates/${id}/signed`, { chain });
export const dropRequest = (id: string): Promise<unknown> => call("DELETE", `certificates/${id}/request`);
