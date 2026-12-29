// Opens the description of an API and shows what comes out before it is added.
import { useState } from "react";
import { call } from "@/api/client";
import type { EndpointList, Imported } from "@/api/endpoints";
import { useAction } from "@/api/queries";
import { toBase64 } from "@/lib/files";
import { count } from "@/lib/utils";
import { Failure, Field, Form } from "./form";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { busy: boolean; error: Error | null; onAdd: (list: EndpointList) => void };

export function ImportOpenAPI({ busy, error, onAdd }: Props) {
  const [file, setFile] = useState<File | null>(null);
  const [name, setName] = useState("");
  const read = useAction(async () => {
    const found = await call<Imported>("POST", "endpoints/import", { data: await toBase64(file as File) });
    setName(found.list.name || (file as File).name.replace(/\.\w+$/, ""));
    return found;
  });
  if (!read.data) {
    return (
      <Form onSubmit={() => read.mutate()} error={read.error}>
        <Field label="File" help="Many apps offer it at /openapi.json or /swagger.json.">
          {(c) => (
            <Input
              {...c}
              type="file"
              accept=".json,.yaml,.yml"
              onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            />
          )}
        </Field>
        <div>
          <Button type="submit" look="go" disabled={!file || read.isPending}>
            {read.isPending ? "Reading..." : "Read the file"}
          </Button>
        </div>
      </Form>
    );
  }
  const { list, notes } = read.data;
  const schemas = Object.keys(list.schemas ?? {}).length;
  return (
    <Form onSubmit={() => onAdd({ ...list, name: name.trim() })} error={null}>
      <p>
        {count(list.endpoints.length, "endpoint")}
        {schemas > 0 && ` and ${count(schemas, "schema")} for their content`}. All of them start in learning, so nothing
        is refused before you decide it.
      </p>
      <Field label="Name of the list">
        {(c) => <Input {...c} value={name} onChange={(e) => setName(e.target.value)} required />}
      </Field>
      {notes.length > 0 && (
        <details open={notes.length <= 5}>
          <summary className="cursor-pointer font-medium">{count(notes.length, "thing")} to know</summary>
          <ul className="mt-1 grid max-h-60 list-disc gap-1 overflow-y-auto pl-5 text-[13px]">
            {notes.map((note) => (
              <li key={note} className="break-words">
                {note}
              </li>
            ))}
          </ul>
        </details>
      )}
      <Failure error={error} />
      <div>
        <Button type="submit" look="go" disabled={busy || !name.trim()}>
          Add to the draft
        </Button>
      </div>
    </Form>
  );
}
