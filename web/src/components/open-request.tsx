// The dialog of a request that waits for an authority: hand it over, and bring the answer back.
import { type ReactNode, useState } from "react";
import { useAction, useRequest } from "@/api/queries";
import { dropRequest, installSigned } from "@/api/requests";
import { readCertificate, saveText } from "@/lib/files";
import { CopyButton } from "./copy-button";
import { Failure, Field, Form } from "./form";
import { Loading } from "./layout";
import { Button } from "./ui/button";
import { Textarea } from "./ui/controls";

type Props = { id: string; renewal: boolean; onDone: () => void };

export function OpenRequest({ id, renewal, onDone }: Props) {
  const { data: request, error } = useRequest(id);
  const [chain, setChain] = useState("");
  const [dropping, setDropping] = useState(false);
  const install = useAction(() => installSigned(id, chain));
  const drop = useAction(() => dropRequest(id));
  if (!request) return error ? <Failure error={error} /> : <Loading />;
  const file = `${request.names[0]?.replace("*", "wildcard")}.csr`;
  const done = { onSuccess: onDone };
  return (
    <div className="grid gap-6">
      <Step n={1} title="Send this request to your certificate authority">
        <Textarea readOnly mono rows={6} aria-label="Request text" value={request.csr} />
        <div className="mt-2 flex flex-wrap gap-2">
          <CopyButton text={request.csr} label="Copy request" />
          <Button onClick={() => saveText(request.csr, file)}>Download {file}</Button>
        </div>
        <p className="mt-2 text-[13px] text-muted">
          It is for {request.names.join(", ")} and holds no secret.{" "}
          {renewal && "The certificate in use stays until the new one is here."} You can close this and come back later.
        </p>
      </Step>
      <Step n={2} title="Bring back what they signed">
        <Form onSubmit={() => install.mutate(undefined, done)} error={install.error}>
          <Field label="Certificate and chain (PEM)" help="Any order is fine. Include the intermediate certificates.">
            {(c) => (
              <Textarea
                {...c}
                mono
                rows={5}
                value={chain}
                onChange={(e) => setChain(e.target.value)}
                placeholder="-----BEGIN CERTIFICATE-----"
              />
            )}
          </Field>
          <input
            type="file"
            multiple
            aria-label="Certificate files"
            accept=".pem,.crt,.cer,.der"
            className="text-[13px] text-muted file:mr-3 file:rounded-md file:border file:border-control file:bg-panel file:px-3 file:py-1.5 file:text-text"
            onChange={async (e) => {
              const files = await Promise.all([...(e.target.files ?? [])].map(readCertificate));
              setChain(files.join("\n"));
            }}
          />
          <div className="flex flex-wrap gap-2">
            <Button type="submit" look="go" disabled={install.isPending || !chain.trim()}>
              {install.isPending ? "Installing..." : "Install certificate"}
            </Button>
            <Button
              look="danger"
              className="ml-auto"
              disabled={drop.isPending}
              onClick={() => (dropping ? drop.mutate(undefined, done) : setDropping(true))}
            >
              {dropping ? "Yes, delete it with its key" : "Delete request"}
            </Button>
          </div>
        </Form>
        <Failure error={drop.error} />
      </Step>
    </div>
  );
}

const Step = ({ n, title, children }: { n: number; title: string; children: ReactNode }) => (
  <section>
    <h3 className="mb-2 flex items-center gap-2 font-medium">
      <span className="grid size-6 place-items-center rounded-full border border-accent font-mono text-[12px] text-accent">
        {n}
      </span>
      {title}
    </h3>
    {children}
  </section>
);
