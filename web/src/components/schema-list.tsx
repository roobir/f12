// The JSON Schemas of a list. Import and learning write them; here they can be read and changed.
import { useState } from "react";
import type { EndpointList } from "@/api/endpoints";
import { count } from "@/lib/utils";
import { Failure, Field } from "./form";
import { Card } from "./layout";
import { Button } from "./ui/button";
import { Input, Textarea } from "./ui/controls";
import { Dialog } from "./ui/dialog";

type Props = { list: EndpointList; onChange: (part: Partial<EndpointList>) => void };
const start = { type: "object", additionalProperties: false, required: [], properties: {} };

export function SchemaList({ list, onChange }: Props) {
  const schemas = list.schemas ?? {};
  const [open, setOpen] = useState<string | null>(null); // empty for a new one
  const users = (name: string) => list.endpoints.filter((e) => e.body?.schema === name).length;
  const save = (name: string, schema: unknown) => {
    const { [open ?? ""]: _, ...others } = schemas;
    onChange({
      schemas: { ...others, [name]: schema },
      endpoints: list.endpoints.map((e) =>
        open && e.body?.schema === open ? { ...e, body: { ...e.body, schema: name } } : e,
      ),
    });
    setOpen(null);
  };
  return (
    <Card title="Schemas" action={<Button onClick={() => setOpen("")}>Add schema</Button>}>
      <p className="mb-3 max-w-prose text-muted">
        A schema says what JSON looks like: its fields, their types and sizes. It is JSON Schema 2020-12, as in OpenAPI
        3.1. A schema that no endpoint uses is not kept.
      </p>
      {Object.keys(schemas).length > 0 && (
        <ul className="rounded-md border">
          {Object.keys(schemas)
            .toSorted()
            .map((name) => (
              <li key={name} className="flex items-center gap-3 border-t px-3 py-2 first:border-t-0">
                <span className="mr-auto min-w-0">
                  <code className="break-all">{name}</code>{" "}
                  <span className="text-[13px] text-muted">
                    {users(name) > 0 ? `Used by ${count(users(name), "endpoint")}` : "Not used yet"}
                  </span>
                </span>
                <Button onClick={() => setOpen(name)} aria-label={`Open the schema ${name}`}>
                  Open
                </Button>
              </li>
            ))}
        </ul>
      )}
      <Dialog wide open={open !== null} onClose={() => setOpen(null)} title={open || "New schema"}>
        {open !== null && (
          <Edit
            name={open}
            schema={schemas[open] ?? start}
            taken={Object.keys(schemas).filter((n) => n !== open)}
            onSave={save}
          />
        )}
      </Dialog>
    </Card>
  );
}

type EditProps = { name: string; schema: unknown; taken: string[]; onSave: (name: string, schema: unknown) => void };

function Edit({ name: old, schema, taken, onSave }: EditProps) {
  const [name, setName] = useState(old);
  const [text, setText] = useState(() => JSON.stringify(schema, null, 2));
  const [error, setError] = useState<Error | null>(null);
  const save = () => {
    if (!/^[\w.-]{1,128}$/.test(name))
      return setError(new Error("The name can have letters, numbers, dots and dashes."));
    if (taken.includes(name)) return setError(new Error("Another schema has this name."));
    try {
      onSave(name, JSON.parse(text));
    } catch (e) {
      setError(new Error(`This is not JSON: ${(e as Error).message}`));
    }
  };
  return (
    <div className="grid gap-4">
      <Field label="Name">{(c) => <Input {...c} mono value={name} onChange={(e) => setName(e.target.value)} />}</Field>
      <Field label="Schema" help="It has to be complete: references can only point to its own $defs.">
        {(c) => <Textarea {...c} mono rows={20} value={text} onChange={(e) => setText(e.target.value)} />}
      </Field>
      <Failure error={error} />
      <div>
        <Button look="go" onClick={save}>
          Keep schema
        </Button>
      </div>
    </div>
  );
}
