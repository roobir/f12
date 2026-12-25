// The dialog that orders a certificate from the certificate authority.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { KeyKind } from "@/api/requests";
import { wildcardFor } from "@/lib/hosts";
import { keyKinds } from "@/lib/key-kinds";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

/** Orders a certificate. For a given host it suggests the wildcard, which covers later sites too. */
export function OrderCertificate({ host, onOrdered }: { host?: string; onOrdered: () => void }) {
  const [names, setNames] = useState(host ? [wildcardFor(host)] : []);
  const [kind, setKind] = useState<KeyKind>("ecdsa-p256");
  const order = useAction(() => call("POST", "certificates", { names, kind }));
  return (
    <Form onSubmit={() => order.mutate(undefined, { onSuccess: onOrdered })} error={order.error}>
      <Field
        label="Names"
        help="One per line. *.example.com covers app.example.com, but not a.b.example.com or example.com itself."
      >
        {(c) => <ListInput {...c} value={names} onChange={setNames} placeholder={"*.example.com\nexample.com"} />}
      </Field>
      <Field label="Key" help="Every renewal makes a new key of the same kind.">
        {(c) => <Select {...c} options={keyKinds} value={kind} onChange={(value) => setKind(value as KeyKind)} />}
      </Field>
      <div>
        <Button type="submit" look="go" disabled={order.isPending || names.length === 0}>
          {order.isPending ? "Ordering..." : "Order certificate"}
        </Button>
      </div>
    </Form>
  );
}
