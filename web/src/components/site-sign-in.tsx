// Whether visitors of a site have to sign in, and who may enter.
import type { SiteSignIn as SignIn } from "@/api/identity";
import type { Site } from "@/api/model";
import { lines } from "@/lib/hosts";
import { returnAddresses } from "@/lib/visitors";
import { Field } from "./form";
import { Card } from "./layout";
import { ListInput } from "./list-input";
import { ReturnAddresses } from "./return-addresses";
import { Select } from "./ui/controls";

type Props = {
  site: Site;
  providers: readonly (readonly [string, string])[];
  port: number;
  change: (part: Partial<Site>) => void;
};

export function SiteSignIn({ site, providers, port, change }: Props) {
  const { signIn } = site;
  const set = (part: Partial<SignIn>) => signIn && change({ signIn: { ...signIn, ...part } });
  return (
    <Card id="sign-in" title="Sign-in">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="Visitors sign in with"
          name="signIn"
          help={
            providers.length > 1
              ? "Nobody reaches the app without signing in. Rules can make exceptions, for example for webhooks."
              : "Add a sign-in provider first, such as Radish, Keycloak or Entra ID."
          }
        >
          {(c) => (
            <Select
              {...c}
              options={providers}
              value={signIn?.providerId ?? ""}
              onChange={(id) => change({ signIn: id ? { ...signIn, providerId: id } : undefined })}
            />
          )}
        </Field>
        {signIn && (
          <Field
            label="Allowed groups"
            help="One per line, spelled as the provider does. Empty allows everybody who can sign in."
          >
            {(c) => (
              <ListInput {...c} read={lines} value={signIn.groups ?? []} onChange={(groups) => set({ groups })} />
            )}
          </Field>
        )}
      </div>
      {signIn && <ReturnAddresses addresses={returnAddresses(site.hostnames, port)} />}
    </Card>
  );
}
