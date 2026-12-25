// The addresses that a sign-in provider has to know, as in internal/compile/signin.go.
import type { Site } from "@/api/model";

/** Where the provider sends visitors back to. It must allow exactly these addresses. */
export const returnAddresses = (hostnames: string[], port: number): string[] =>
  hostnames.map((host) => `https://${host}${port === 443 || port === 0 ? "" : `:${port}`}/.f12/callback`);

export const sitesOf = (provider: string, sites: { body: Site }[]): Site[] =>
  sites.map((s) => s.body).filter((s) => s.signIn?.providerId === provider);
