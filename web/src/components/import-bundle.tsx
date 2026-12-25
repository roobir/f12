// The dialog that opens an exported file, shows what is in it and loads it as a draft.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { BundleSummary } from "@/api/types";
import { toBase64 } from "@/lib/files";
import { count, when } from "@/lib/utils";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Input, Select, Switch } from "./ui/controls";

const modes = [
  ["replace", "Replace the draft here"],
  ["merge", "Add to the draft here"],
] as const;

export function ImportBundle({ onDone }: { onDone: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [passphrase, setPassphrase] = useState("");
  const [mode, setMode] = useState("replace");
  const [lab, setLab] = useState(false);
  const send = async <T,>(path: string, more = {}) =>
    call<T>("POST", `bundle/${path}`, { data: await toBase64(file as File), passphrase, ...more });
  const inspect = useAction(() => send<BundleSummary>("inspect"));
  const load = useAction(() => send<{ notes: string[] }>("import", { mode, lab }));

  if (load.data) return <Loaded notes={load.data.notes} onDone={onDone} />;
  if (!inspect.data) {
    return (
      <Form onSubmit={() => inspect.mutate()} error={inspect.error}>
        <Field label="File" help="Exported on the System page of another F12.">
          {(c) => <Input {...c} type="file" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />}
        </Field>
        <Field label="Passphrase of the file">
          {(c) => (
            <Input
              {...c}
              type="password"
              autoComplete="off"
              value={passphrase}
              onChange={(e) => setPassphrase(e.target.value)}
            />
          )}
        </Field>
        <div>
          <Button type="submit" look="go" disabled={inspect.isPending || !file || !passphrase}>
            {inspect.isPending ? "Opening..." : "Show what is in it"}
          </Button>
        </div>
      </Form>
    );
  }
  return (
    <Form onSubmit={() => load.mutate()} error={load.error}>
      <Content of={inspect.data} />
      <Field
        label="Sites and other settings"
        help={
          mode === "replace"
            ? "Everything in the draft goes, and the settings from the file take its place."
            : "Objects that came from the same installation are updated. The traffic settings here stay."
        }
      >
        {(c) => <Select {...c} options={modes} value={mode} onChange={setMode} />}
      </Field>
      <Switch id="lab" label="This is a copy for testing" checked={lab} onChange={setLab}>
        Switches every pool member off, so that this copy sends no visitors to the servers of the original. Certificates
        are not renewed from here.
      </Switch>
      <p>Nothing goes live before you publish it. Certificates and a DNS account that are already here stay.</p>
      <div>
        <Button type="submit" look="go" disabled={load.isPending}>
          {load.isPending ? "Loading..." : "Load as draft"}
        </Button>
      </div>
    </Form>
  );
}

const Content = ({ of }: { of: BundleSummary }) => (
  <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1.5 rounded-md border border-control bg-panel px-3 py-2.5 [&_dt]:text-muted">
    <dt>Exported</dt>
    <dd>
      {when(of.createdAt)} by F12 <code>{of.version}</code>
    </dd>
    <dt>Sites</dt>
    <dd>{of.sites.join(", ") || "None"}</dd>
    <dt>Pools</dt>
    <dd>{of.pools.join(", ") || "None"}</dd>
    <dt>Certificates</dt>
    <dd className="break-words">{of.certificates.join(", ") || "None"}</dd>
    <dt>DNS account</dt>
    <dd>{of.provider || "None"}</dd>
  </dl>
);

const Loaded = ({ notes, onDone }: { notes: string[]; onDone: () => void }) => (
  <div className="grid gap-4">
    <p>The file is loaded as a draft. Use "Review and publish" at the top of the page to make it live.</p>
    {notes.length > 0 && (
      <div>
        <p className="font-medium">{count(notes.length, "thing")} to know:</p>
        <ul className="mt-1 list-disc pl-5">
          {notes.map((note) => (
            <li key={note}>{note}</li>
          ))}
        </ul>
      </div>
    )}
    <div>
      <Button look="go" onClick={onDone}>
        Done
      </Button>
    </div>
  </div>
);
