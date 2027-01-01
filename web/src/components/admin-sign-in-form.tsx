// Choosing the provider for administrators, and which of its groups may do what.
import { useState } from "react";
import { Link } from "wouter";
import { type AdminRoles, type AdminSignIn, adminReturnAddress, setAdminSignIn } from "@/api/admin-sign-in";
import type { Bodies } from "@/api/model";
import { useAction } from "@/api/queries";
import { roles } from "@/lib/roles";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { ReturnAddresses } from "./return-addresses";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

/** Names of groups can hold spaces, so only a new line separates them. */
const lines = (text: string): string[] =>
  text
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

type Props = { now: AdminSignIn; providers: Bodies["identity"][]; onDone: () => void };

export function AdminSignInForm({ now, providers, onDone }: Props) {
  const [providerId, setProvider] = useState(now.providerId ?? providers[0]?.id ?? "");
  const [address, setAddress] = useState(now.address ?? window.location.origin);
  const [groups, setGroups] = useState<AdminRoles>(now.roles ?? {});
  const provider = providers.find((p) => p.id === providerId);
  const save = useAction(() => {
    const { issuer = "", clientId = "", groupsClaim = "", caPem = "" } = provider ?? {};
    return setAdminSignIn({ providerId, address, roles: groups, seen: { issuer, clientId, groupsClaim, caPem } });
  });
  if (providers.length === 0) {
    return (
      <>
        <p className="mb-4 text-muted">
          First add a provider, such as Radish, Keycloak or Entra ID, with its client ID and secret. Sites can use the
          same one.
        </p>
        <Button asChild look="go">
          <Link href="/identity/new">Add a sign-in provider</Link>
        </Button>
      </>
    );
  }
  return (
    <Form onSubmit={() => save.mutate(undefined, { onSuccess: onDone })} error={save.error}>
      <Field label="Provider" help={provider && `People sign in at ${provider.issuer}. Check that this is yours.`}>
        {(c) => (
          <Select {...c} options={providers.map((p) => [p.id, p.name])} value={providerId} onChange={setProvider} />
        )}
      </Field>
      {provider && (
        <p className="text-[13px] text-muted">
          F12 signs in there as <code className="break-all">{provider.clientId}</code>, reads groups from{" "}
          <code className="break-all">{provider.groupsClaim}</code> and trusts{" "}
          {provider.caPem ? <strong>the provider's own CA</strong> : "public certificates only"}. Operators can edit
          these, so check them too.
        </p>
      )}
      <Field label="Address of F12" help="As people open it in their browser.">
        {(c) => <Input {...c} mono value={address} onChange={(e) => setAddress(e.target.value)} required />}
      </Field>
      <ReturnAddresses addresses={[adminReturnAddress(address)]} />
      <fieldset className="grid gap-4">
        <legend className="mb-1 font-medium">Groups at the provider</legend>
        <p className="text-[13px] text-muted">
          One per line, exactly as the provider spells them. Who is in none of them cannot sign in. Who is in several
          gets the highest role.
        </p>
        {roles.toReversed().map((r) => (
          <Field key={r.value} label={r.label} help={r.about}>
            {(c) => (
              <ListInput
                {...c}
                rows={2}
                read={lines}
                value={groups[r.value] ?? []}
                onChange={(names) => setGroups({ ...groups, [r.value]: names })}
              />
            )}
          </Field>
        ))}
      </fieldset>
      <p className="text-[13px] text-muted">
        F12 asks the provider again every 4 hours. Someone who leaves a group loses access by then at the latest.
      </p>
      <div>
        <Button type="submit" look="go" disabled={save.isPending}>
          {save.isPending ? "Asking the provider..." : now.on ? "Save" : "Turn on"}
        </Button>
      </div>
    </Form>
  );
}
