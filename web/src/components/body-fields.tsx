// What an endpoint takes as its content: nothing, JSON, a form or a file.
import type { EndpointBody } from "@/api/endpoints";
import { fieldTypes, newParameter } from "@/lib/endpoints";
import { Field } from "./form";
import { ListInput } from "./list-input";
import { ParameterRows } from "./parameter-rows";
import { Input, Select, Switch } from "./ui/controls";

type Props = {
  id: string;
  body?: EndpointBody;
  schemas: string[];
  onChange: (body: EndpointBody | undefined) => void;
};

export function BodyFields({ id, body: b, schemas, onChange }: Props) {
  const change = (more: Partial<EndpointBody>) => b && onChange({ ...b, ...more });
  const form = b?.types.some((t) => t.includes("form") || t.includes("*"));
  const json = b?.types.some((t) => t.includes("json") || t.includes("*"));
  return (
    <section className="grid gap-5 border-t pt-5">
      <Switch
        id={`${id}-body`}
        label="Takes content"
        checked={b !== undefined}
        onChange={(on) => onChange(on ? { types: ["application/json"] } : undefined)}
      >
        When off, a request with a body is refused.
      </Switch>
      {b && (
        <>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field
              label="Content types"
              name={`${id}-types`}
              help="Such as application/json, multipart/form-data or image/*"
            >
              {(c) => <ListInput {...c} value={b.types} onChange={(types) => change({ types })} />}
            </Field>
            <Field label="Largest size (KB)" name={`${id}-max`} help="Empty means no limit of its own.">
              {(c) => (
                <Input
                  {...c}
                  type="number"
                  min={1}
                  value={b.maxKb ?? ""}
                  onChange={(e) => change({ maxKb: Number(e.target.value) || undefined })}
                />
              )}
            </Field>
            {json && (
              <>
                <Field
                  label="Schema for JSON"
                  name={`${id}-schema`}
                  help="Content that does not fit is refused, and so is content that is larger than the filter reads."
                >
                  {(c) => (
                    <Select
                      {...c}
                      options={[["", "Any JSON"], ...schemas.map((s) => [s, s] as const)]}
                      value={b.schema ?? ""}
                      onChange={(schema) => change({ schema: schema || undefined })}
                    />
                  )}
                </Field>
                <Field
                  label="Fields in base64"
                  name={`${id}-base64`}
                  help="The filter also searches what is in them. They start with json, such as json.file or json.items.*.data"
                >
                  {(c) => (
                    <ListInput
                      {...c}
                      value={b.base64 ?? []}
                      onChange={(base64) => change({ base64: base64.length > 0 ? base64 : undefined })}
                    />
                  )}
                </Field>
              </>
            )}
          </div>
          {form && (
            <div>
              <ParameterRows
                title="Fields of the form"
                add="Add field"
                types={fieldTypes}
                list={b.fields ?? []}
                make={() => newParameter()}
                onChange={(fields) => change({ fields: fields.length > 0 ? fields : undefined })}
              />
              <Switch
                id={`${id}-any-field`}
                label="Allow other fields"
                checked={b.anyField ?? false}
                onChange={(on) => change({ anyField: on || undefined })}
              />
            </div>
          )}
          <Switch
            id={`${id}-required`}
            label="Content has to be there"
            checked={b.required ?? false}
            onChange={(on) => change({ required: on || undefined })}
          />
        </>
      )}
    </section>
  );
}
