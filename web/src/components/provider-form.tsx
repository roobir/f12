// The two forms for DNS providers: the main one with the certificate authority, and one for some domains.
import { useState } from "react";
import type { Account, DNSService, Provider } from "@/api/acme";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { ProviderFields } from "./provider-fields";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

const staging = "https://acme-staging-v02.api.letsencrypt.org/directory";
export const directories = [
  ["", "Let's Encrypt"],
  [staging, "Let's Encrypt staging (test certificates)"],
] as const;

export const saveAccount = (account: Account) =>
  call("PUT", "acme/account", { ...account, resolvers: account.resolvers ?? [] });

type Props = { providers: Provider[]; onSaved: () => void; onCancel?: () => void };

export function MainProvider({ providers, stored, onSaved, onCancel }: Props & { stored?: Account }) {
  const first = providers[0]?.id ?? "";
  const [form, setForm] = useState<Account>(
    stored ?? { email: "", directory: "", provider: first, fields: {}, resolvers: [] },
  );
  const save = useAction(async () => {
    await saveAccount(form);
    onSaved(); // here, as the form can be gone before everything on screen has been read again
  });
  const set = (part: Partial<Account>) => setForm({ ...form, ...part });
  const custom = form.directory && form.directory !== staging ? [[form.directory, form.directory] as const] : [];
  return (
    <Form onSubmit={() => save.mutate()} error={save.error}>
      <div className="grid gap-5 sm:grid-cols-2">
        <ProviderFields providers={providers} value={form} stored={stored?.provider} onChange={set} />
        <Field label="Certificate authority">
          {(c) => (
            <Select
              {...c}
              options={[...directories, ...custom]}
              value={form.directory}
              onChange={(directory) => set({ directory })}
            />
          )}
        </Field>
      </div>
      <details open={Boolean(stored?.email || stored?.resolvers?.length)}>
        <summary className="cursor-pointer text-muted hover:text-text">More settings, all optional</summary>
        <div className="mt-4 grid gap-5 sm:grid-cols-2">
          <Field label="Email" help="For the account at the certificate authority.">
            {(c) => <Input {...c} type="email" value={form.email} onChange={(e) => set({ email: e.target.value })} />}
          </Field>
          <Field
            label="DNS servers"
            help="One per line. F12 asks them which servers hold your domain. Empty uses public ones, which is right for most."
          >
            {(c) => <ListInput {...c} value={form.resolvers ?? []} onChange={(resolvers) => set({ resolvers })} />}
          </Field>
        </div>
      </details>
      <Buttons busy={save.isPending} onCancel={onCancel} />
    </Form>
  );
}

type DomainProps = Props & { account: Account; service?: DNSService };

export function DomainProvider({ providers, account, service, onSaved, onCancel }: DomainProps) {
  const [form, setForm] = useState<DNSService>(
    service ?? { id: crypto.randomUUID(), domains: [], provider: providers[0]?.id ?? "", fields: {} },
  );
  const save = useAction(async () => {
    const others = (account.services ?? []).filter((s) => s.id !== form.id);
    await saveAccount({ ...account, services: [...others, form] });
    onSaved();
  });
  const set = (part: Partial<DNSService>) => setForm({ ...form, ...part });
  // People think of the certificate, "*.example.com", where only its domain is meant.
  const setDomains = (names: string[]) => set({ domains: names.map((n) => n.toLowerCase().replace(/^\*\./, "")) });
  return (
    <Form onSubmit={() => save.mutate()} error={save.error}>
      <Field label="Domains" help="One per line, such as example.com. Everything below them is included.">
        {(c) => <ListInput {...c} value={form.domains} onChange={setDomains} placeholder="example.com" />}
      </Field>
      <div className="grid gap-5 sm:grid-cols-2">
        <ProviderFields providers={providers} value={form} stored={service?.provider} onChange={set} />
      </div>
      <Buttons busy={save.isPending} onCancel={onCancel} />
    </Form>
  );
}

const Buttons = ({ busy, onCancel }: { busy: boolean; onCancel?: () => void }) => (
  <div className="flex gap-2">
    <Button type="submit" look="go" disabled={busy}>
      {busy ? "Saving..." : "Save DNS provider"}
    </Button>
    {onCancel && <Button onClick={onCancel}>Cancel</Button>}
  </div>
);
