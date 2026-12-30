// Makes a list from the description of an API, and shows what comes out before it is added.
import { useState } from "react";
import type { EndpointList, Imported } from "@/api/endpoints";
import { count } from "@/lib/utils";
import { Failure, Field, Form } from "./form";
import { ImportNotes, ReadOpenAPI } from "./read-openapi";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { busy: boolean; error: Error | null; onAdd: (list: EndpointList) => void };

export function ImportOpenAPI({ busy, error, onAdd }: Props) {
  const [found, setFound] = useState<Imported | null>(null);
  if (!found) return <ReadOpenAPI onRead={setFound} />;
  const { list, notes } = found;
  const schemas = Object.keys(list.schemas ?? {}).length;
  return (
    <Form onSubmit={() => onAdd({ ...list, name: list.name.trim() })} error={null}>
      <p>
        {count(list.endpoints.length, "endpoint")}
        {schemas > 0 && ` and ${count(schemas, "schema")} for their content`}. All of them start in learning, so nothing
        is refused before you decide it.
      </p>
      <Field label="Name of the list">
        {(c) => (
          <Input
            {...c}
            value={list.name}
            onChange={(e) => setFound({ notes, list: { ...list, name: e.target.value } })}
            required
          />
        )}
      </Field>
      <ImportNotes notes={notes} />
      <Failure error={error} />
      <div>
        <Button type="submit" look="go" disabled={busy || !list.name.trim()}>
          Add to the draft
        </Button>
      </div>
    </Form>
  );
}
