// The dialog that imports a certificate and its key. It shows what is in them before anything is saved.
import { useState } from "react";
import { type Inspection, inspect } from "@/api/certificates";
import { call, sentence } from "@/api/client";
import { useAction } from "@/api/queries";
import { CertificateFacts } from "./certificate-facts";
import { UsedBy } from "./certificate-look";
import { Failure, Field, Form } from "./form";
import { Button } from "./ui/button";
import { Textarea } from "./ui/controls";

export function ImportCertificate({ onImported }: { onImported: () => void }) {
  const [chain, setChain] = useState("");
  const [key, setKey] = useState("");
  const [found, setFound] = useState<Inspection | null>(null);
  const look = useAction(() => inspect(chain, key));
  const add = useAction(() => call("POST", "certificates/import", { chain, key }));
  if (found) {
    return (
      <div className="grid gap-5">
        <CertificateFacts chain={found.chain} />
        <UsedBy sites={found.sites} />
        {found.problem && (
          <p role="alert" className="rounded-md border border-stop px-3 py-2 font-medium text-stop">
            {sentence(found.problem)}
          </p>
        )}
        <Failure error={add.error} />
        <div className="flex gap-2">
          <Button
            look="go"
            disabled={add.isPending || found.problem !== ""}
            onClick={() => add.mutate(undefined, { onSuccess: onImported })}
          >
            {add.isPending ? "Importing..." : "Import certificate"}
          </Button>
          <Button onClick={() => setFound(null)}>Back</Button>
        </div>
      </div>
    );
  }
  return (
    <Form onSubmit={() => look.mutate(undefined, { onSuccess: setFound })} error={look.error}>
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
        <Button type="submit" look="go" disabled={look.isPending || !chain || !key}>
          {look.isPending ? "Reading..." : "Look at it first"}
        </Button>
      </div>
    </Form>
  );
}
