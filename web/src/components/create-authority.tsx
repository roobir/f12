// The form that sets up F12's own authority, or replaces it by a new one for other domains.
import { useState } from "react";
import { createAuthority } from "@/api/certificates";
import { useAction } from "@/api/queries";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { domains?: string[]; onCreated: () => void };

export function CreateAuthority({ domains: before, onCreated }: Props) {
  const [domains, setDomains] = useState(before ?? []);
  const [name, setName] = useState("");
  const create = useAction(() => createAuthority(name, domains));
  return (
    <Form onSubmit={() => create.mutate(undefined, { onSuccess: onCreated })} error={create.error}>
      <p className="rounded-md border border-pending px-3 py-2">
        <strong>Not for public sites.</strong> Whoever gets hold of its key can pretend to be any site below these
        domains, on every device that trusts it. So enter only what you need.
      </p>
      <Field
        label="Domains"
        help="One per line, with everything below them. Networks such as 192.168.1.0/24 are for sites without a name."
      >
        {(c) => <ListInput {...c} value={domains} onChange={setDomains} placeholder="home.example" />}
      </Field>
      <Field
        label="Name (optional)"
        help="Your devices show it as “F12 sites: ...”. Without one, it is the first domain."
      >
        {(c) => <Input {...c} maxLength={50} value={name} onChange={(e) => setName(e.target.value)} />}
      </Field>
      {before && (
        <p>
          The limit is part of the certificate, so this makes a new authority. F12 signs all its certificates again, and{" "}
          <strong>every device warns until it trusts the new one</strong>.
        </p>
      )}
      <div>
        <Button type="submit" look="go" disabled={create.isPending || domains.length === 0}>
          {create.isPending ? "Creating..." : before ? "Replace the authority" : "Create authority"}
        </Button>
      </div>
    </Form>
  );
}
