// The form for a certificate that F12 signs itself, with its own authority or without any.
import { useState } from "react";
import { signWith } from "@/api/certificates";
import { useAction } from "@/api/queries";
import type { KeyKind } from "@/api/requests";
import { keyKinds } from "@/lib/key-kinds";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

const lengths = [
  ["398", "1 year"],
  ["825", "2 years and 3 months (the longest that Apple devices accept)"],
  ["3650", "10 years"],
] as const;

type Props = { by: "own" | "self"; domains?: string[]; names?: string[]; onMade: () => void };

export function LocalCertificate({ by, domains = [], names: suggested = [], onMade }: Props) {
  const [names, setNames] = useState(suggested);
  const [kind, setKind] = useState<KeyKind>("ecdsa-p256");
  const [days, setDays] = useState("398");
  const make = useAction(() => signWith(by, { names, kind, ...(by === "self" && { days: Number(days) }) }));
  const help =
    by === "own"
      ? `One per line: hostnames, *.names or IP addresses within ${domains.join(", ")}.`
      : "One per line: hostnames, *.names or IP addresses.";
  return (
    <Form onSubmit={() => make.mutate(undefined, { onSuccess: onMade })} error={make.error}>
      <Field label="Names" help={help}>
        {(c) => (
          <ListInput {...c} value={names} onChange={setNames} placeholder={`*.${domains[0] ?? "home.example"}`} />
        )}
      </Field>
      {by === "self" ? (
        <Field label="Valid for" help="F12 reminds you 30 days before the end. Renewing it means a new warning.">
          {(c) => <Select {...c} options={lengths} value={days} onChange={setDays} />}
        </Field>
      ) : (
        <p className="text-muted">
          Valid for 90 days. F12 makes the next one after 60, and your devices notice nothing.
        </p>
      )}
      <Field label="Key" help="Made here and stored encrypted.">
        {(c) => <Select {...c} options={keyKinds} value={kind} onChange={(value) => setKind(value as KeyKind)} />}
      </Field>
      <div>
        <Button type="submit" look="go" disabled={make.isPending || names.length === 0}>
          {make.isPending ? "Making it..." : "Create certificate"}
        </Button>
      </div>
    </Form>
  );
}
