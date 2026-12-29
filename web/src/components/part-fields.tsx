// The settings of one part of an app: which requests it is about, and what is normal in them.
import type { AppPart } from "@/api/model";
import { Field } from "./form";
import { ListInput } from "./list-input";
import { Input, Select, Switch } from "./ui/controls";

const kinds = [
  ["prefix", "Starts with"],
  ["exact", "Is exactly"],
  ["regex", "Matches the expression"],
] as const;

type PartProps = { id: string; part: AppPart; change: (more: Partial<AppPart>) => void };

export function PartFields({ id, part: p, change }: PartProps) {
  const list = (key: "methods" | "types" | "headers" | "fields" | "parameters", label: string, help: string) => (
    <Field label={label} name={`${id}-${key}`} help={help}>
      {(c) => <ListInput {...c} value={p[key] ?? []} onChange={(value) => change({ [key]: value })} />}
    </Field>
  );
  return (
    <div className="grid gap-5">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Name of this part" name={`${id}-name`}>
          {(c) => <Input {...c} value={p.name} onChange={(e) => change({ name: e.target.value })} />}
        </Field>
        <Field label="Path" name={`${id}-path`}>
          {(c) => (
            <div className="flex gap-2">
              <Select
                aria-label="How to compare the path"
                className="w-auto flex-none"
                options={kinds}
                value={p.pathKind}
                onChange={(kind) => change({ pathKind: kind as AppPart["pathKind"] })}
              />
              <Input {...c} mono value={p.path} onChange={(e) => change({ path: e.target.value })} required />
            </div>
          )}
        </Field>
        {list("methods", "Only with these methods", "Such as POST. Empty means any.")}
        {list("types", "Only with these content types", "Such as application/json. Empty means any.")}
      </div>
      <div className="grid gap-5 border-t pt-5 sm:grid-cols-2">
        {list(
          "fields",
          "Fields of the body not to search",
          "Fields of JSON start with json, such as json.content. A * stands for anything: json.messages.*",
        )}
        {list("parameters", "Parameters of the address not to search", "Such as query for /search?query=...")}
        <Field
          label="Rules that are off here"
          name={`${id}-rules`}
          help="Their numbers, from the learning report or an attack."
        >
          {(c) => (
            <ListInput
              {...c}
              value={(p.rules ?? []).map(String)}
              onChange={(rules) => change({ rules: rules.map(Number).filter(Number.isInteger) })}
            />
          )}
        </Field>
        {list(
          "headers",
          "Headers to allow here",
          "Such as content-encoding, content-range, if, lock-token or x-http-method-override.",
        )}
      </div>
      <div>
        <Switch
          id={`${id}-names`}
          label="The path contains names of files"
          checked={p.fileNames ?? false}
          onChange={(fileNames) => change({ fileNames })}
        >
          People may then have files with names such as .env or nginx.conf.
        </Switch>
        <Switch
          id={`${id}-body`}
          label="Do not search the body at all"
          checked={p.body ?? false}
          onChange={(body) => change({ body })}
        >
          For stored files. No attack in the body is found here, so add a method and a content type above if you can.
        </Switch>
      </div>
    </div>
  );
}
