// Sign-in providers: their settings, and what the API has about them besides the draft.
import { call } from "./client";

/** Where visitors of sites sign in (OpenID Connect). The client secret is stored apart from it. */
export type IdentityProvider = {
  id: string;
  name: string;
  issuer: string;
  clientId: string;
  authorizationUrl: string;
  tokenUrl: string;
  keysUrl: string;
  logoutUrl?: string;
  basicAuth?: boolean;
  scopes: string[];
  groupsClaim: string;
  caPem?: string;
};
/** Visitors must sign in first. Without groups, everybody who can sign in may enter. */
export type SiteSignIn = { providerId: string; groups?: string[] };

export type ClientSecret = { provider: string; tokenUrl: string };

/** What a provider says about itself. */
export type Found = Pick<
  IdentityProvider,
  "issuer" | "authorizationUrl" | "tokenUrl" | "keysUrl" | "logoutUrl" | "basicAuth" | "scopes"
>;

export const lookUp = ({ issuer, caPem }: IdentityProvider): Promise<Found> =>
  call<Found>("POST", "identity/lookup", { issuer, caPem });

/** The secret is only ever sent to the token address it was entered for. */
export const setClientSecret = (provider: IdentityProvider, secret: string): Promise<unknown> =>
  call("PUT", "identity/secrets", { provider: provider.id, tokenUrl: provider.tokenUrl, secret });
