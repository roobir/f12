// The settings of a sign-in provider that the look-up fills in, and those that only few need.
import type { ReactNode } from "react";
import type { IdentityProvider } from "@/api/identity";
import { Field } from "./form";
import { ListInput } from "./list-input";
import { Switch, Textarea } from "./ui/controls";

export type TextKey =
  "name" | "issuer" | "clientId" | "authorizationUrl" | "tokenUrl" | "keysUrl" | "logoutUrl" | "groupsClaim";
type AddressProps = {
  p: IdentityProvider;
  text: (label: string, key: TextKey, help?: string) => ReactNode;
  change: (part: Partial<IdentityProvider>) => void;
};

export const IdentityDetails = ({ p, text, change }: AddressProps) => (
  <details className="mt-5" open={!p.tokenUrl || undefined}>
    <summary className="cursor-pointer font-medium">Details, filled in by “Look up”</summary>
    <div className="mt-4 grid gap-5 sm:grid-cols-2">
      {text("Sign-in address", "authorizationUrl")}
      {text(
        "Token address",
        "tokenUrl",
        "The client secret belongs to this address. If it changes, enter the secret again.",
      )}
      {text("Address of the keys", "keysUrl")}
      {text("Sign-out address", "logoutUrl", "Optional. Visitors sign out at /.f12/sign-out of a site.")}
      <Field label="Scopes" name="scopes" help="What F12 asks for besides openid, one per line.">
        {(c) => (
          <ListInput {...c} key={p.scopes.join(" ")} value={p.scopes} onChange={(scopes) => change({ scopes })} />
        )}
      </Field>
      {text("Claim with the groups", "groupsClaim", "Usually groups. It must be in the ID token.")}
      <Field
        label="CA of the provider (PEM)"
        name="caPem"
        className="sm:col-span-2"
        help="Only if its certificate comes from your own authority."
      >
        {(c) => (
          <Textarea
            {...c}
            mono
            value={p.caPem ?? ""}
            onChange={(e) => change({ caPem: e.target.value || undefined })}
          />
        )}
      </Field>
    </div>
    <Switch
      id="basic"
      label="Send the client secret in a header"
      checked={p.basicAuth ?? false}
      onChange={(basicAuth) => change({ basicAuth })}
    >
      Some providers want this (client_secret_basic).
    </Switch>
  </details>
);
