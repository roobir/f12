// One certificate: how it is doing, and what can be done with it.
import { useState } from "react";
import { call, sentence } from "@/api/client";
import { useAction } from "@/api/queries";
import { renewByRequest } from "@/api/requests";
import type { Certificate } from "@/api/types";
import { kindName } from "@/lib/key-kinds";
import { count, daysUntil, when } from "@/lib/utils";
import { Failure } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";

const soon: Record<Certificate["source"], number> = {
  acme: 14, // days; F12 renews long before this, so something is wrong
  import: 30, // an authority needs time
  request: 30,
  own: 14,
  self: 30,
};
const sources: Record<Certificate["source"], string> = {
  acme: "Ordered by F12",
  import: "Imported",
  request: "Signed request",
  own: "Own authority",
  self: "Self-signed",
};

type Props = { certificate: Certificate; operator: boolean; onRequest: (id: string) => void; onLook: () => void };

export function CertificateRow({ certificate: c, operator, onRequest, onLook }: Props) {
  const renew = useAction(() => renewByRequest(c.id));
  const retry = useAction(() => call("POST", `certificates/${c.id}/retry`));
  const remove = useAction(() => call("DELETE", `certificates/${c.id}`));
  const again = useAction(() => call("POST", `certificates/${c.id}/renew`));
  const [deleting, setDeleting] = useState(false);
  return (
    <tr className="align-top">
      <td>
        {c.names.map((n) => (
          <code key={n} className="block">
            {n}
          </code>
        ))}
        <Failure error={retry.error ?? remove.error ?? renew.error ?? again.error} />
      </td>
      <td className="max-w-sm">
        <Health certificate={c} />
        {c.status === "ready" && c.sites?.length === 0 && (
          <p className="mt-1 text-[13px] text-muted">No live site uses it.</p>
        )}
        {c.requested && c.status === "ready" && <p className="mt-1 text-[13px] text-muted">A renewal is requested.</p>}
        {c.lastError && (
          <p className="mt-1 text-[13px] text-muted">
            {sentence(c.lastError)} {c.retryAt > 0 && `Next attempt: ${when(c.retryAt)}.`}
          </p>
        )}
      </td>
      <td>{c.notAfter > 0 ? when(c.notAfter) : <span className="text-muted">Not issued</span>}</td>
      <td>
        {sources[c.source]}
        {c.source !== "import" && c.source !== "request" && (
          <span className="block text-muted">{kindName(c.keyKind)}</span>
        )}
      </td>
      <td className="whitespace-nowrap">
        {c.status === "ready" && (
          <Button className="mr-1" aria-label={`Look into ${c.names[0]}`} onClick={onLook}>
            View
          </Button>
        )}
        {operator && c.source === "self" && (
          <Button look="quiet" onClick={() => again.mutate()} disabled={again.isPending}>
            Renew
          </Button>
        )}
        {operator && c.lastError && c.source === "acme" && (
          <Button look="quiet" onClick={() => retry.mutate()} disabled={retry.isPending}>
            Retry now
          </Button>
        )}
        {operator && c.requested && (
          <Button className="mr-1" onClick={() => onRequest(c.id)}>
            Open request
          </Button>
        )}
        {operator && !c.requested && (c.source === "import" || c.source === "request") && (
          <Button
            look="quiet"
            disabled={renew.isPending}
            onClick={() => renew.mutate(undefined, { onSuccess: ({ id }) => onRequest(id) })}
          >
            Renew with a request
          </Button>
        )}
        {operator && (
          <Button
            look="quiet"
            onClick={() => (deleting ? remove.mutate() : setDeleting(true))}
            disabled={remove.isPending}
          >
            {deleting ? "Yes, delete" : "Delete"}
          </Button>
        )}
      </td>
    </tr>
  );
}

function Health({ certificate: c }: { certificate: Certificate }) {
  if (c.status === "pending" && c.source === "request")
    return <State state="draining">Waiting for your authority</State>;
  if (c.status === "pending")
    return c.lastError ? <State state="failed">Order failed</State> : <State state="draining">Being ordered</State>;
  const days = daysUntil(c.notAfter);
  if (days < 0) return <State state="failed">Expired</State>;
  if (days < soon[c.source]) return <State state="draining">Expires in {count(days, "day")}</State>;
  return <State state="healthy">Valid</State>;
}
