// Adding a host: say what it is for, then carry its compose file over.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useStatus } from "@/api/queries";
import type { JoinCode } from "@/api/types";
import { composeFile } from "@/lib/compose";
import { when } from "@/lib/utils";
import { CopyButton } from "./copy-button";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { groups: string[]; onAdded: (code: JoinCode) => void };

export function AddHost({ groups, onAdded }: Props) {
  const [form, setForm] = useState({ name: "", group: "default", address: location.hostname });
  const add = useAction(() => call<JoinCode>("POST", "hosts", form));
  const text = (key: keyof typeof form) => ({
    value: form[key],
    onChange: (e: { target: { value: string } }) => setForm({ ...form, [key]: e.target.value.trim().toLowerCase() }),
  });
  return (
    <Form onSubmit={() => add.mutate(undefined, { onSuccess: onAdded })} error={add.error}>
      <Field label="Name" help="How this page and the audit log call the new host.">
        {(c) => <Input {...c} {...text("name")} placeholder="edge-1" autoComplete="off" autoFocus />}
      </Field>
      <Field
        label="Group"
        help="The new host only gets the sites and certificates of its group. Use a group of its own for hosts that face the internet, such as dmz."
      >
        {(c) => (
          <>
            <Input {...c} {...text("group")} list="host-groups" autoComplete="off" />
            <datalist id="host-groups">
              {groups.map((group) => (
                <option key={group} value={group} />
              ))}
            </datalist>
          </>
        )}
      </Field>
      <Field
        label="Address of this control host"
        help="As the new host reaches it, on port 8182 unless you add another one. Publish that port on this container."
      >
        {(c) => <Input {...c} {...text("address")} mono autoComplete="off" />}
      </Field>
      <div>
        <Button type="submit" look="go" disabled={add.isPending || !form.name || !form.group || !form.address}>
          Create join code
        </Button>
      </div>
    </Form>
  );
}

/** The two ways to start a host. Both use the same code, which is therefore above them and can be copied alone. */
export function StartHost({ code, onDone }: { code: JoinCode; onDone: () => void }) {
  const { data: status } = useStatus();
  const [way, setWay] = useState<"proxmox" | "docker">("proxmox");
  const compose = composeFile(status?.version ?? "0.1", code.code);
  const option = (value: typeof way, label: string) => (
    <Button aria-pressed={way === value} onClick={() => setWay(value)} className="flex-1 aria-pressed:border-text">
      {label}
    </Button>
  );
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-4">
      <section aria-label="Join code">
        <h3 className="mb-1.5 font-medium">Join code</h3>
        <div className="flex flex-wrap items-center gap-2">
          <code className="min-w-0 flex-1 truncate rounded-md border border-control bg-input px-3 py-1.5 select-all">
            {code.code}
          </code>
          <CopyButton text={code.code} label="Copy code" />
        </div>
        <p className="mt-1.5 text-muted">It works once, until {when(code.until)}. Whoever has it can join.</p>
      </section>
      <fieldset aria-label="Where the new host runs" className="flex gap-2">
        {option("proxmox", "LXC on Proxmox")}
        {option("docker", "Docker")}
      </fieldset>
      {way === "proxmox" ? (
        <>
          <p>In the shell of the Proxmox host, run this and paste the code when it asks:</p>
          <pre className="overflow-auto rounded-md border border-control bg-panel p-3 text-xs select-all">
            bash f12-lxc.sh --role proxy
          </pre>
        </>
      ) : (
        <>
          <p>
            On the new host, save this as <code>compose.yaml</code> and run <code>docker compose up -d</code>. The code
            is already in it.
          </p>
          <pre className="max-h-56 overflow-auto rounded-md border border-control bg-panel p-3 text-xs select-all">
            {compose}
          </pre>
          <div>
            <CopyButton text={compose} label="Copy compose file" />
          </div>
        </>
      )}
      <div className="flex flex-wrap items-center gap-3 border-t pt-4">
        <Button onClick={onDone}>Done</Button>
        <span className="text-muted">The host appears on this page within seconds of starting.</span>
      </div>
    </div>
  );
}
