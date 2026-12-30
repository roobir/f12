// Reads the description of an API, from a file or pasted. Nothing is saved.
import { useState } from "react";
import { call } from "@/api/client";
import type { Imported } from "@/api/endpoints";
import { useAction } from "@/api/queries";
import { toBase64 } from "@/lib/files";
import { count } from "@/lib/utils";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Input, Textarea } from "./ui/controls";

export function ReadOpenAPI({ onRead }: { onRead: (found: Imported) => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [text, setText] = useState("");
  const read = useAction(async () => {
    const pasted = text.trim() !== "";
    const data = await toBase64(pasted ? new Blob([text]) : (file as File));
    const found = await call<Imported>("POST", "endpoints/import", { data });
    const name = found.list.name || (pasted ? "" : (file as File).name.replace(/\.\w+$/, ""));
    onRead({ ...found, list: { ...found.list, name } });
  });
  return (
    <Form onSubmit={() => read.mutate()} error={read.error}>
      <Field label="File" help="Many apps offer it at /openapi.json or /swagger.json.">
        {(c) => (
          <Input {...c} type="file" accept=".json,.yaml,.yml" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
        )}
      </Field>
      <Field label="Or paste it">
        {(c) => (
          <Textarea {...c} mono rows={6} spellCheck={false} value={text} onChange={(e) => setText(e.target.value)} />
        )}
      </Field>
      <div>
        <Button type="submit" look="go" disabled={(!file && !text.trim()) || read.isPending}>
          {read.isPending ? "Reading..." : "Read"}
        </Button>
      </div>
    </Form>
  );
}

/** What F12 could not take over. */
export const ImportNotes = ({ notes }: { notes: string[] }) =>
  notes.length > 0 && (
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
  );
