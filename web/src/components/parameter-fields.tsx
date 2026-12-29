// The settings of one parameter: where it is, its type, and which values it can have.
import type { Parameter } from "@/api/endpoints";
import { lines } from "@/lib/hosts";
import { Field } from "./form";
import { ListInput } from "./list-input";
import type { Options } from "./parameter-rows";
import { Input, Select, Switch } from "./ui/controls";

type Props = {
  id: string;
  p: Parameter;
  types: Options;
  places?: Options;
  change: (more: Partial<Parameter>) => void;
};

export function ParameterFields({ id, p, types, places, change }: Props) {
  const number = (key: "min" | "max") => ({
    type: "number",
    value: p[key] ?? "",
    onChange: (e: { target: { value: string } }) =>
      change({ [key]: e.target.value === "" ? undefined : Number(e.target.value) }),
  });
  const limited = p.in !== "path" && ["text", "whole", "base64"].includes(p.type);
  const unit = p.type === "whole" ? "value" : "length";
  return (
    <div className="grid gap-4 border-t p-3 sm:grid-cols-2">
      <Field label="Name">
        {(c) => <Input {...c} mono value={p.name} onChange={(e) => change({ name: e.target.value })} />}
      </Field>
      {places && (
        <Field label="Where">
          {(c) => (
            <Select {...c} options={places} value={p.in ?? ""} onChange={(v) => change({ in: v as Parameter["in"] })} />
          )}
        </Field>
      )}
      <Field label="Type">
        {(c) => (
          <Select
            {...c}
            options={types}
            value={p.type}
            onChange={(type) => change({ type, min: undefined, max: undefined })}
          />
        )}
      </Field>
      {limited && (
        <>
          <Field label={`Smallest ${unit}`}>{(c) => <Input {...c} {...number("min")} />}</Field>
          <Field label={`Largest ${unit}`}>{(c) => <Input {...c} {...number("max")} />}</Field>
        </>
      )}
      {p.type !== "file" && (
        <>
          <Field label="Only these values" help="One in each line. Empty means any.">
            {(c) => (
              <ListInput
                {...c}
                read={lines}
                value={p.values ?? []}
                onChange={(values) => change({ values: values.length > 0 ? values : undefined })}
              />
            )}
          </Field>
          <Field label="Pattern" help="An expression for the whole value, such as [a-z]{2}">
            {(c) => (
              <Input
                {...c}
                mono
                value={p.pattern ?? ""}
                onChange={(e) => change({ pattern: e.target.value || undefined })}
              />
            )}
          </Field>
        </>
      )}
      <div className="sm:col-span-2">
        {p.in !== "path" && (
          <Switch
            id={`${id}-required`}
            label="Has to be there"
            checked={p.required ?? false}
            onChange={(on) => change({ required: on || undefined })}
          />
        )}
        {(p.in === "query" || !p.in) && p.type !== "file" && (
          <Switch
            id={`${id}-many`}
            label="Can be there more than once"
            checked={p.many ?? false}
            onChange={(on) => change({ many: on || undefined })}
          />
        )}
      </div>
    </div>
  );
}
