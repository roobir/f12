// The settings of a sign-in provider. Most of them come from the provider itself.
import { type Found, lookUp } from "@/api/identity";
import type { Site } from "@/api/model";
import { useAction, useClientSecrets } from "@/api/queries";
import type { Editor } from "@/lib/editor";
import { useAllowed } from "@/lib/roles";
import { returnAddresses } from "@/lib/visitors";
import { Failure, Field } from "./form";
import { IdentityDetails, type TextKey } from "./identity-details";
import { Card } from "./layout";
import { ReturnAddresses } from "./return-addresses";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { editor: Editor<"identity">; sites: Site[]; secret: string; onSecret: (secret: string) => void };

export function IdentityFields({ editor: { body: p, change, draft }, sites, secret, onSecret }: Props) {
  const admin = useAllowed("admin");
  const stored = useClientSecrets(useAllowed("operator")).data?.some(
    (s) => s.provider === p.id && s.tokenUrl === p.tokenUrl,
  );
  const look = useAction<void, Found>(() => lookUp(p));
  const text = (label: string, key: TextKey, help?: string) => (
    <Field label={label} name={key} help={help}>
      {(c) => (
        <Input {...c} mono={key !== "name"} value={p[key] ?? ""} onChange={(e) => change({ [key]: e.target.value })} />
      )}
    </Field>
  );
  const port = draft.settings[0]?.body.publicHttpsPort ?? 443;
  return (
    <>
      <Card title="Provider">
        <div className="grid gap-5 sm:grid-cols-2">
          {text("Name", "name", "Such as Radish.")}
          <div>
            {text("Address", "issuer", "Called issuer. F12 can look up everything else there.")}
            {admin && (
              <Button
                className="mt-2"
                disabled={look.isPending || !p.issuer}
                onClick={() => look.mutate(undefined, { onSuccess: change })}
              >
                {look.isPending ? "Looking up..." : "Look up"}
              </Button>
            )}
            {look.isSuccess && (
              <span role="status" className="ml-3 font-medium">
                Found
              </span>
            )}
          </div>
          <Failure error={look.error} />
        </div>
        <IdentityDetails p={p} text={text} change={change} />
      </Card>
      <Card title="F12 at this provider">
        <p className="mb-4 text-muted">
          Create a confidential client (a web application) for F12 there, and enter what you get. Several sites can
          share it.
        </p>
        <div className="grid gap-5 sm:grid-cols-2">
          {text("Client ID", "clientId")}
          <Field
            label="Client secret"
            help={
              !admin
                ? "Only administrators can change it."
                : stored
                  ? "Stored. Leave empty to keep it."
                  : "Sites cannot use this provider without it. F12 never shows it again."
            }
          >
            {(c) => (
              <Input
                {...c}
                mono
                type="password"
                autoComplete="off"
                disabled={!admin}
                value={secret}
                onChange={(e) => onSecret(e.target.value)}
              />
            )}
          </Field>
        </div>
        <ReturnAddresses
          addresses={returnAddresses(
            sites.flatMap((s) => s.hostnames),
            port,
          )}
        />
        {sites.length === 0 && (
          <p className="mt-4 text-[13px] text-muted">
            The redirect URI depends on the site. It is shown here, and at the site, once a site uses this provider.
          </p>
        )}
      </Card>
    </>
  );
}
