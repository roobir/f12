// Where CrowdSec is and what to do with the addresses it lists. Part of the draft, except the key.
import { useState } from "react";
import { type CrowdSec, setCrowdSecKey, testCrowdSec } from "@/api/crowdsec";
import type { Stored } from "@/api/model";
import { saveDraft, useAction } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { Failure, Field, Form } from "./form";
import { Card } from "./layout";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Input, Select, Textarea } from "./ui/controls";

const modes = [
  ["", "Off"],
  ["watch", "Watching: count, block nothing"],
  ["block", "Blocking"],
] as const;
const about = {
  "": "Sites answer everyone.",
  watch: "Shows how many requests would be blocked.",
  block: "Listed addresses get an error page on every site. A site can make an exception under Access.",
};
/** Home networks, because a false alarm about a device there is hard to find. */
const start: CrowdSec = {
  mode: "",
  url: "",
  neverBlock: ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"],
};

export function CrowdSecForm({ stored, keyStored }: { stored: Stored<"settings">; keyStored: boolean }) {
  const [body, setBody] = useState<CrowdSec>({ ...start, ...stored.body.crowdSec });
  const [key, setKey] = useState("");
  const [admin, operator] = [useAllowed("admin"), useAllowed("operator")];
  const before = stored.body.crowdSec?.url === body.url && keyStored;
  const test = useAction(() => testCrowdSec(body, key));
  const save = useAction(async () => {
    await saveDraft({ save: [{ ...stored, body: { ...stored.body, crowdSec: body } }] });
    if (key) await setCrowdSecKey(body.url, key);
  });
  const change = (part: Partial<CrowdSec>) => {
    setBody({ ...body, ...part });
    test.reset(); // it was about the previous values
  };
  const keyHelp = before ? "Stored. Leave empty to keep it." : "F12 never shows it again.";
  return (
    <Card title="Connection">
      <p className="mb-4 text-muted">
        CrowdSec is a separate program that collects addresses that attack others. Create a key for this F12 there with{" "}
        <code>cscli bouncers add f12</code>. Do not share the key with another F12.
      </p>
      <Form onSubmit={() => save.mutate(undefined, { onSuccess: () => setKey("") })} error={save.error}>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Listed addresses" name="crowdSec.mode" help={about[body.mode]}>
            {(c) => (
              <Select
                {...c}
                options={modes}
                value={body.mode}
                onChange={(mode) => change({ mode: mode as CrowdSec["mode"] })}
              />
            )}
          </Field>
          <Field
            label="Never block"
            name="crowdSec.neverBlock"
            help="Networks that may always enter, one per line. Trusted proxies always may."
          >
            {(c) => <ListInput {...c} value={body.neverBlock} onChange={(neverBlock) => change({ neverBlock })} />}
          </Field>
          <Field
            label="Address"
            name="crowdSec.url"
            help="Of its local API. Use https:// unless it runs on the same machine."
          >
            {(c) => (
              <Input
                {...c}
                mono
                value={body.url}
                placeholder="http://crowdsec:8080"
                onChange={(e) => change({ url: e.target.value })}
              />
            )}
          </Field>
          <Field label="Key" name="crowdSec.key" help={admin ? keyHelp : "Only administrators can change it."}>
            {(c) => (
              <Input
                {...c}
                mono
                type="password"
                autoComplete="off"
                disabled={!admin}
                value={key}
                onChange={(e) => {
                  setKey(e.target.value);
                  test.reset();
                }}
              />
            )}
          </Field>
        </div>
        {body.url.startsWith("https://") && (
          <Field label="Own CA certificate" name="crowdSec.caPem" help="Only if a private CA signed its certificate.">
            {(c) => (
              <Textarea
                {...c}
                mono
                rows={3}
                value={body.caPem ?? ""}
                onChange={(e) => change({ caPem: e.target.value || undefined })}
              />
            )}
          </Field>
        )}
        <div className="flex flex-wrap items-center gap-3">
          {operator && (
            <Button type="submit" look="go" disabled={save.isPending}>
              Save changes
            </Button>
          )}
          {admin && (
            <Button onClick={() => test.mutate()} disabled={test.isPending || !body.url || !(key || before)}>
              {test.isPending ? "Testing..." : "Test connection"}
            </Button>
          )}
          {test.isSuccess && (
            <span role="status" className="font-medium">
              CrowdSec accepts the key
            </span>
          )}
        </div>
        <Failure error={test.error} />
      </Form>
    </Card>
  );
}
