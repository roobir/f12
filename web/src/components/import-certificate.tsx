// The dialog that imports a certificate and its key.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Textarea } from "./ui/controls";

export function ImportCertificate({ onImported }: { onImported: () => void }) {
  const [chain, setChain] = useState("");
  const [key, setKey] = useState("");
  const add = useAction(() => call("POST", "certificates/import", { chain, key }));
  return (
    <Form onSubmit={() => add.mutate(undefined, { onSuccess: onImported })} error={add.error}>
      <Field label="Certificate and chain (PEM)" help="Your certificate first, then the intermediate ones.">
        {(c) => (
          <Textarea
            {...c}
            mono
            rows={6}
            value={chain}
            onChange={(e) => setChain(e.target.value)}
            placeholder="-----BEGIN CERTIFICATE-----"
          />
        )}
      </Field>
      <Field label="Private key (PEM)" help="Stored encrypted, and never shown again.">
        {(c) => (
          <Textarea {...c} mono rows={6} value={key} onChange={(e) => setKey(e.target.value)} autoComplete="off" />
        )}
      </Field>
      <div>
        <Button type="submit" look="go" disabled={add.isPending || !chain || !key}>
          {add.isPending ? "Importing..." : "Import certificate"}
        </Button>
      </div>
    </Form>
  );
}
