// Ordering certificates: the DNS services, and the account at the certificate authority.
import { useQuery } from "@tanstack/react-query";
import { get } from "./queries";

export type Provider = {
  id: string;
  label: string;
  help: string;
  fields: { name: string; label: string; secret: boolean }[];
  /** Names of the fields with several lines. */
  long?: string[];
};
export type Account = {
  email: string;
  directory: string;
  provider: string;
  fields: Record<string, string>;
  resolvers: string[] | null;
  /** Other providers for some domains; the one above has the rest. */
  services?: DNSService[];
};
export type DNSService = { id: string; domains: string[]; provider: string; fields: Record<string, string> };
export type AccountAnswer = { configured: boolean; account?: Account };

export const useProviders = () => useQuery(get<Provider[]>("acme/providers"));
export const useAccount = (enabled: boolean) => useQuery(get<AccountAnswer>("acme/account", { enabled }));
