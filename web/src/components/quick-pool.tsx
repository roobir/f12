// Adds a pool without leaving the page that needs it. All other settings are on the pool's own page.
import { useState } from "react";
import type { Stored } from "@/api/model";
import { saveDraft, useAction } from "@/api/queries";
import { create } from "@/lib/defaults";
import { simpleCheck } from "@/lib/health-check";
import { lines } from "@/lib/hosts";
import { parseTarget, type Target } from "@/lib/quick";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Input, Select, Switch } from "./ui/controls";
import { Dialog } from "./ui/dialog";

type Props = {
  name: string;
  monitors: Stored<"monitors">[];
  onAdded: (id: string) => void;
  onClose: () => void;
};

/** Says what is wrong with the servers, or null. */
function problemWith(servers: string[], targets: (Target | null)[]): string | null {
  const wrong = servers[targets.indexOf(null)];
  if (wrong) return `“${wrong}” is not the address of a server.`;
  if (new Set(targets.map((t) => t?.secure)).size > 1) return "Use http:// for all servers, or https:// for all.";
  return null;
}

export function QuickPool({ name: suggested, monitors, onAdded, onClose }: Props) {
  const [name, setName] = useState(suggested);
  const [servers, setServers] = useState<string[]>([]);
  const [verify, setVerify] = useState(false);
  const [check] = useState(() => simpleCheck(monitors)); // one ID while the dialog is open
  const [monitorId, setMonitor] = useState(check.monitor.id);
  const saving = useAction(saveDraft);
  const targets = servers.map(parseTarget);
  const problem = problemWith(servers, targets);
  const good = targets.filter((t) => t !== null);
  const secure = good.some((t) => t.secure);
  const options = [...(check.isNew ? [check.monitor] : []), ...monitors].map((m) => [m.id, m.body.name] as const);
  const save = () => {
    const pool = create("pools", { name, monitorId: monitorId || undefined });
    pool.body.members = good.map(({ host, port }) => ({ address: host, port, weight: 1, group: 0, state: "enabled" }));
    pool.body.upstreamTls = { enabled: secure, verify };
    const added = check.isNew && monitorId === check.monitor.id ? [check.monitor, pool] : [pool];
    saving.mutate({ save: added }, { onSuccess: () => onAdded(pool.id) });
  };
  return (
    <Dialog
      open
      onClose={onClose}
      title="Add pool"
      description="The servers that run the app. The new pool is chosen for you."
    >
      <Form onSubmit={save} error={saving.error}>
        <Field label="Name" name="name">
          {(c) => <Input {...c} value={name} onChange={(e) => setName(e.target.value)} />}
        </Field>
        <Field
          label="Servers"
          name="members"
          help={
            problem ? (
              <span className="text-stop">{problem}</span>
            ) : (
              "One per line, such as https://192.168.1.20:8443 or http://app:3000."
            )
          }
        >
          {(c) => (
            <ListInput
              {...c}
              read={lines}
              value={servers}
              onChange={setServers}
              placeholder="http://192.168.1.20:8080"
            />
          )}
        </Field>
        {secure && (
          <Switch id="quick-verify" label="Check the certificate of the servers" checked={verify} onChange={setVerify}>
            Leave this off if they use their own, self-signed certificate.
          </Switch>
        )}
        <Field label="Health monitor" help="Checks the servers and skips those that fail.">
          {(c) => <Select {...c} options={[...options, ["", "None"]]} value={monitorId} onChange={setMonitor} />}
        </Field>
        <div className="flex gap-2">
          <Button
            type="submit"
            look="go"
            disabled={saving.isPending || !name.trim() || good.length === 0 || problem !== null}
          >
            {saving.isPending ? "Adding..." : "Add pool"}
          </Button>
          <Button onClick={onClose}>Cancel</Button>
        </div>
      </Form>
    </Dialog>
  );
}
