// Where the export goes and what it holds. It takes effect at once and is no part of the draft.
import { useState } from "react";
import { useAction } from "@/api/queries";
import { type Syslog, saveSyslog, testSyslog } from "@/api/syslog";
import { Failure, Field, Form } from "./form";
import { Card } from "./layout";
import { SyslogContent } from "./syslog-content";
import { Button } from "./ui/button";
import { Input, Select, Switch, Textarea } from "./ui/controls";

const protocols = [
  ["udp", "UDP"],
  ["tcp", "TCP"],
  ["tls", "TLS, encrypted"],
] as const;
const formats = [
  ["rfc5424", "RFC 5424"],
  ["json", "JSON"],
] as const;
const about = {
  udp: "Simple, but nobody notices a message that gets lost.",
  tcp: "F12 notices an outage and sends the rest later. Readable on the way.",
  tls: "Like TCP, but nobody can read it on the way, and F12 checks the certificate of the server.",
};
const usualPort = { udp: 514, tcp: 514, tls: 6514 };

type Props = { stored: Syslog; saved: boolean; onSaved: () => void };

export function SyslogForm({ stored, saved, onSaved }: Props) {
  const [body, setBody] = useState(stored);
  const test = useAction(() => testSyslog(body));
  const save = useAction(() => saveSyslog(body).then(onSaved));
  const change = (part: Partial<Syslog>) => {
    setBody({ ...body, ...part });
    test.reset(); // it was about the previous values
  };
  const toProtocol = (protocol: Syslog["protocol"]) =>
    change({ protocol, port: body.port === usualPort[body.protocol] ? usualPort[protocol] : body.port });
  return (
    <Form onSubmit={() => save.mutate()} error={save.error}>
      <Card title="Server">
        <Switch
          id="enabled"
          label="Send to this server"
          checked={body.enabled}
          onChange={(enabled) => change({ enabled })}
        />
        <div className="mt-2 grid gap-5 sm:grid-cols-2">
          <Field label="Server" help="Name or address.">
            {(c) => (
              <Input
                {...c}
                mono
                value={body.host}
                placeholder="siem.example.com"
                onChange={(e) => change({ host: e.target.value })}
              />
            )}
          </Field>
          <Field label="Port">
            {(c) => (
              <Input
                {...c}
                mono
                inputMode="numeric"
                value={body.port || ""}
                onChange={(e) => change({ port: Number(e.target.value) || 0 })}
              />
            )}
          </Field>
          <Field label="Transport" help={about[body.protocol]}>
            {(c) => (
              <Select
                {...c}
                options={protocols}
                value={body.protocol}
                onChange={(p) => toProtocol(p as Syslog["protocol"])}
              />
            )}
          </Field>
          <Field
            label="Format"
            help="RFC 5424 has the values as fields, which most servers read. JSON is one object per message."
          >
            {(c) => (
              <Select
                {...c}
                options={formats}
                value={body.format}
                onChange={(f) => change({ format: f as Syslog["format"] })}
              />
            )}
          </Field>
        </div>
        {body.protocol === "tls" && (
          <Field
            className="mt-5"
            label="Own CA certificate"
            help="Only if a private CA signed the certificate of the server."
          >
            {(c) => (
              <Textarea
                {...c}
                mono
                rows={3}
                placeholder="-----BEGIN CERTIFICATE-----"
                value={body.caPem ?? ""}
                onChange={(e) => change({ caPem: e.target.value || undefined })}
              />
            )}
          </Field>
        )}
        <div className="mt-5 flex flex-wrap items-center gap-3">
          <Button onClick={() => test.mutate()} disabled={test.isPending || !body.host}>
            {test.isPending ? "Sending..." : "Send test message"}
          </Button>
          {test.isSuccess && (
            <span role="status" className="font-medium">
              {body.protocol === "udp" ? "Sent. Check that it arrived, as UDP does not tell." : "The server took it"}
            </span>
          )}
        </div>
        <Failure error={test.error} />
      </Card>
      <SyslogContent body={body} change={change} />
      <div className="flex flex-wrap items-center gap-3">
        <Button type="submit" look="go" disabled={save.isPending || body === stored}>
          {save.isPending ? "Saving..." : "Save changes"}
        </Button>
        {saved && body === stored && (
          <span role="status" className="font-medium">
            Saved. It works at once and needs no publishing.
          </span>
        )}
      </div>
    </Form>
  );
}
