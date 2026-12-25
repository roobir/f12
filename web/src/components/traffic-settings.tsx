// Settings that apply to all sites. They are part of the draft, like everything about traffic.
import { useState } from "react";
import type { Settings, Stored } from "@/api/model";
import { saveDraft, useAction, useDraft } from "@/api/queries";
import { defaults } from "@/lib/defaults";
import { useAllowed } from "@/lib/roles";
import { Failure, Field, Form } from "./form";
import { Card, Loading } from "./layout";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Input, Switch } from "./ui/controls";

export function TrafficSettings() {
  const { data: draft, error } = useDraft();
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  const stored = draft.settings[0] ?? { kind: "settings", id: "settings", version: 0, body: defaults().settings };
  return <SettingsForm key={stored.version} stored={stored} />;
}

function SettingsForm({ stored }: { stored: Stored<"settings"> }) {
  const [body, setBody] = useState<Settings>(stored.body);
  const save = useAction(saveDraft);
  const operator = useAllowed("operator");
  const change = (part: Partial<Settings>) => setBody({ ...body, ...part });
  return (
    <Card title="Traffic">
      <Form onSubmit={() => save.mutate({ save: [{ ...stored, body }] })} error={save.error}>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field
            label="Trusted proxies"
            name="trustedProxies"
            help="Networks of proxies in front of F12, such as a Cloudflare Tunnel. F12 believes the visitor address they report. Anyone listed here can pretend to be any visitor."
          >
            {(c) => (
              <ListInput
                {...c}
                value={body.trustedProxies}
                onChange={(trustedProxies) => change({ trustedProxies })}
                placeholder="172.22.0.0/16"
              />
            )}
          </Field>
          <Field
            label="Public HTTPS port"
            name="publicHttpsPort"
            help="The port visitors use, for redirects from http://."
          >
            {(c) => (
              <Input
                {...c}
                type="number"
                value={body.publicHttpsPort}
                onChange={(e) => change({ publicHttpsPort: Number(e.target.value) })}
              />
            )}
          </Field>
          <Field
            label="Try new settings first for (seconds)"
            name="tryForSecs"
            help="Where a group has several hosts, one gets new settings first. The others follow if it runs without new errors for this long. 0 only checks that it accepts them."
          >
            {(c) => (
              <Input
                {...c}
                type="number"
                min={0}
                max={60}
                value={body.tryForSecs ?? 10}
                onChange={(e) => change({ tryForSecs: Number(e.target.value) })}
              />
            )}
          </Field>
        </div>
        <Switch id="http3" label="HTTP/3" checked={body.http3} onChange={(http3) => change({ http3 })}>
          Faster on mobile networks. Publish the HTTPS port of the container for UDP too.
        </Switch>
        {operator && (
          <div>
            <Button type="submit" disabled={save.isPending || JSON.stringify(body) === JSON.stringify(stored.body)}>
              Save changes
            </Button>
          </div>
        )}
      </Form>
    </Card>
  );
}
