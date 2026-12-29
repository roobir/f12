// The settings of one endpoint: its address, what it takes, and how strictly the filter searches it.
import type { Endpoint } from "@/api/endpoints";
import { commonMethods, newParameter, places, types } from "@/lib/endpoints";
import { words } from "@/lib/hosts";
import { BodyFields } from "./body-fields";
import { Field } from "./form";
import { ListInput } from "./list-input";
import { ParameterRows } from "./parameter-rows";
import { Input, Select, Switch } from "./ui/controls";

const levels = [
  ["0", "Like the site"],
  ["1", "1: few false alarms"],
  ["2", "2"],
  ["3", "3: strict"],
  ["4", "4: strictest"],
] as const;

type Props = { id: string; endpoint: Endpoint; schemas: string[]; change: (more: Partial<Endpoint>) => void };

export function EndpointFields({ id, endpoint: e, schemas, change }: Props) {
  const others = e.methods.filter((m) => !(commonMethods as readonly string[]).includes(m));
  const toggle = (m: string, on: boolean) =>
    change({ methods: on ? [...e.methods, m] : e.methods.filter((x) => x !== m) });
  return (
    <div className="grid gap-6">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="Path"
          name={`${id}-path`}
          help="{id} stands for one part, and * at the end for everything below: /users/{id}/files or /static/*"
        >
          {(c) => <Input {...c} mono value={e.path} onChange={(x) => change({ path: x.target.value })} required />}
        </Field>
        <Field label="Note" name={`${id}-about`}>
          {(c) => (
            <Input {...c} value={e.about ?? ""} onChange={(x) => change({ about: x.target.value || undefined })} />
          )}
        </Field>
        <fieldset>
          <legend className="mb-1.5 font-medium">Methods</legend>
          <div className="flex flex-wrap gap-x-4 gap-y-2">
            {commonMethods.map((m) => (
              <label key={m} className="flex items-center gap-1.5 font-mono text-[13px]">
                <input type="checkbox" checked={e.methods.includes(m)} onChange={(x) => toggle(m, x.target.checked)} />
                {m}
              </label>
            ))}
          </div>
        </fieldset>
        <Field label="Other methods" name={`${id}-methods`} help="Such as PROPFIND. GET also allows HEAD.">
          {(c) => (
            <Input
              {...c}
              mono
              defaultValue={others.join(" ")}
              onChange={(x) =>
                change({
                  methods: [
                    ...e.methods.filter((m) => (commonMethods as readonly string[]).includes(m)),
                    ...words(x.target.value.toUpperCase()),
                  ],
                })
              }
            />
          )}
        </Field>
      </div>
      <Switch
        id={`${id}-learning`}
        label="Learning"
        checked={e.learning ?? false}
        onChange={(on) => change({ learning: on || undefined })}
      >
        Requests that do not fit this endpoint are only reported.
      </Switch>
      <section className="border-t pt-5">
        <ParameterRows
          title="Parameters"
          add="Add parameter"
          types={types}
          places={places}
          list={e.parameters ?? []}
          make={() => newParameter("query")}
          onChange={(parameters) => change({ parameters: parameters.length > 0 ? parameters : undefined })}
        />
        <Switch
          id={`${id}-any`}
          label="Allow other parameters in the address"
          checked={e.anyParameter ?? false}
          onChange={(on) => change({ anyParameter: on || undefined })}
        >
          Unknown headers and cookies always pass; the attack filter searches them.
        </Switch>
      </section>
      <BodyFields id={id} body={e.body} schemas={schemas} onChange={(body) => change({ body })} />
      <div className="grid gap-5 border-t pt-5 sm:grid-cols-2">
        <Field label="Filter level here" name={`${id}-level`} help="A sign-in page can stand a stricter level.">
          {(c) => (
            <Select
              {...c}
              options={levels}
              value={String(e.level ?? 0)}
              onChange={(level) => change({ level: Number(level) || undefined })}
            />
          )}
        </Field>
        <Field label="Rules that are off here" name={`${id}-rules`} help="Their numbers, from an attack in the list.">
          {(c) => (
            <ListInput
              {...c}
              value={(e.rulesOff ?? []).map(String)}
              onChange={(rules) => change({ rulesOff: rules.map(Number).filter(Number.isInteger) })}
            />
          )}
        </Field>
      </div>
    </div>
  );
}
