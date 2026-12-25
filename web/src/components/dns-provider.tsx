// The DNS services that prove who owns a domain: one for everything, and others for some domains.
import { useState } from "react";
import type { Account, Provider } from "@/api/acme";
import { useAccount, useProviders } from "@/api/acme";
import { useAction } from "@/api/queries";
import { Failure } from "./form";
import { Loading } from "./layout";
import { DomainProvider, directories, MainProvider, saveAccount } from "./provider-form";
import { State } from "./state";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

/** Shows what is stored; the form is only there the first time and for a change. */
export function DNSProvider() {
  const providers = useProviders();
  const account = useAccount(true);
  const [editing, setEditing] = useState(false);
  const [saved, setSaved] = useState(false);
  if (!providers.data || !account.data) {
    const error = providers.error ?? account.error;
    return error ? <Failure error={error} /> : <Loading />;
  }
  const stored = account.data.account;
  if (stored && !editing) {
    return <Summary account={stored} providers={providers.data} saved={saved} onChange={() => setEditing(true)} />;
  }
  const done = () => {
    setSaved(true);
    setEditing(false);
  };
  return (
    <MainProvider
      providers={providers.data}
      stored={stored}
      onSaved={done}
      onCancel={stored && (() => setEditing(false))}
    />
  );
}

type SummaryProps = { account: Account; providers: Provider[]; saved: boolean; onChange: () => void };

function Summary({ account, providers, saved, onChange }: SummaryProps) {
  const [open, setOpen] = useState<string | null>(null); // the service in the dialog, or "new"
  const remove = useAction((id: string) =>
    saveAccount({ ...account, services: account.services?.filter((s) => s.id !== id) }),
  );
  const nameOf = (id: string) => providers.find((p) => p.id === id)?.label ?? id;
  const services = account.services ?? [];
  const name = nameOf(account.provider);
  const authority = directories.find(([url]) => url === account.directory)?.[1] ?? account.directory;
  const close = () => setOpen(null);
  return (
    <>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p role="status">
            <State state="healthy">
              {saved ? "Saved. " : ""}F12 uses {name}
              {services.length > 0 && " for all domains that are not listed below"}.
            </State>
          </p>
          <p className="mt-1 text-muted">
            Certificates come from {authority}. The access to {name} is tried when a certificate is ordered.
          </p>
        </div>
        <Button onClick={onChange}>Change</Button>
      </div>
      {services.length > 0 && (
        <ul className="mt-4 rounded-md border">
          {services.map((s) => (
            <li key={s.id} className="flex flex-wrap items-center gap-2 border-t px-3 py-1.5 first:border-t-0">
              <span className="mr-auto min-w-0 break-words">
                <span className="font-medium">{s.domains.join(", ")}</span>{" "}
                <span className="text-muted">uses {nameOf(s.provider)}</span>
              </span>
              <Button look="quiet" aria-label={`Change ${s.domains[0]}`} onClick={() => setOpen(s.id)}>
                Change
              </Button>
              <Button
                look="quiet"
                aria-label={`Remove ${s.domains[0]}`}
                disabled={remove.isPending}
                onClick={() => remove.mutate(s.id)}
              >
                Remove
              </Button>
            </li>
          ))}
        </ul>
      )}
      <Failure error={remove.error} />
      <div className="mt-4 flex flex-wrap items-center gap-3">
        <Button onClick={() => setOpen("new")}>Add provider for a domain</Button>
        <span className="text-[13px] text-muted">
          For domains at another DNS service. F12 chooses by the names in a certificate, also when it renews.
        </span>
      </div>
      <Dialog open={open !== null} onClose={close} title="DNS provider for some domains">
        <DomainProvider
          providers={providers}
          account={account}
          service={services.find((s) => s.id === open)}
          onSaved={close}
          onCancel={close}
        />
      </Dialog>
    </>
  );
}
