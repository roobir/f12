// Signing in to F12 itself with a provider.
import { call } from "./client";
import type { Role } from "./types";

export type AdminRoles = Partial<Record<Role, string[]>>;
export type AdminSignIn = {
  on: boolean;
  providerId?: string;
  provider?: string;
  issuer?: string;
  address?: string;
  roles?: AdminRoles;
};
/** Empty while only passwords work. */
export type SignInChoice = { name?: string; start?: string };

export const setAdminSignIn = (settings: {
  providerId: string;
  address: string;
  roles: AdminRoles;
  /** What the form showed, so that a change by somebody else in between does not pass unseen. */
  seen: { issuer: string; clientId: string; groupsClaim: string; caPem: string };
}): Promise<unknown> => call("PUT", "admin-sign-in", settings);
export const dropAdminSignIn = (): Promise<unknown> => call("DELETE", "admin-sign-in");

/** Where the provider sends administrators back to, as in internal/api/admin_flow.go. */
export const adminReturnAddress = (address: string): string => {
  const origin = URL.canParse(address) ? new URL(address).origin : address;
  return `${origin}/api/v1/session/callback`;
};
