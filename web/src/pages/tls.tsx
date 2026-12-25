// TLS profiles: the list and the editor.
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ListInput } from "@/components/list-input";
import { ObjectList } from "@/components/object-list";
import { Input, Select, Textarea } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";

const versions = [
  ["1.2", "TLS 1.2 and later"],
  ["1.3", "TLS 1.3 only"],
] as const;

export const TLSProfiles = () => (
  <ObjectList
    kind="tls"
    title="TLS profiles"
    what="TLS profile"
    about="A profile sets how visitors connect: the oldest TLS version, HSTS and client certificates. Sites without one use safe defaults."
    head={["Accepts", "Client certificate", "Used by"]}
    cells={(t, draft) => [
      versions.find(([v]) => v === t.minVersion)?.[1],
      t.clientCaPem ? "Required" : "Not asked for",
      draft.sites
        .filter((s) => s.body.tlsId === t.id)
        .map((s) => s.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

export function TLSEditor({ id }: { id: string }) {
  const editor = useEditor("tls", id, "/tls");
  const users = editor && editor !== "missing" ? editor.draft.sites.filter((s) => s.body.tlsId === id) : [];
  return (
    <EditorPage what="TLS profile" home="/tls" editor={editor} usedBy={users.map((s) => s.body.name)}>
      {(ready) => <TLSFields {...ready} />}
    </EditorPage>
  );
}

export function TLSFields({ body: t, change }: Pick<Editor<"tls">, "body" | "change">) {
  return (
    <Card>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Name" name="name">
          {(c) => <Input {...c} value={t.name} onChange={(e) => change({ name: e.target.value })} required />}
        </Field>
        <Field label="Accept" name="minVersion">
          {(c) => (
            <Select {...c} options={versions} value={t.minVersion} onChange={(minVersion) => change({ minVersion })} />
          )}
        </Field>
        <Field
          label="HSTS (seconds)"
          name="hstsSecs"
          help="Browsers then refuse plain HTTP for this long, and you cannot take it back early. 0 is off; 31536000 is a year."
        >
          {(c) => (
            <Input
              {...c}
              type="number"
              min={0}
              value={t.hstsSecs}
              onChange={(e) => change({ hstsSecs: Number(e.target.value) })}
            />
          )}
        </Field>
        <Field label="TLS 1.2 ciphers" name="ciphers" help="Optional, one per line, in OpenSSL notation.">
          {(c) => <ListInput {...c} value={t.ciphers ?? []} onChange={(ciphers) => change({ ciphers })} />}
        </Field>
        <Field
          label="Client CA (PEM)"
          name="clientCaPem"
          className="sm:col-span-2"
          help="If set, only visitors with a certificate from this authority get in."
        >
          {(c) => (
            <Textarea
              {...c}
              mono
              rows={6}
              value={t.clientCaPem ?? ""}
              onChange={(e) => change({ clientCaPem: e.target.value || undefined })}
            />
          )}
        </Field>
      </div>
    </Card>
  );
}
