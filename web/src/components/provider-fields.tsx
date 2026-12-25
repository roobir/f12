// Which DNS service, and what F12 needs to use it.
import type { Provider } from "@/api/acme";
import { Field } from "./form";
import { Input, Select } from "./ui/controls";

export type Access = { provider: string; fields: Record<string, string> };
type Props = {
  providers: Provider[];
  value: Access;
  /** The provider whose secrets are stored, so that they can stay empty here. */
  stored?: string;
  onChange: (part: Access) => void;
};

export function ProviderFields({ providers, value, stored, onChange }: Props) {
  const provider = providers.find((p) => p.id === value.provider);
  return (
    <>
      <Field label="DNS provider" help={provider?.help}>
        {(c) => (
          <Select
            {...c}
            options={providers.map((p) => [p.id, p.label] as const)}
            value={value.provider}
            onChange={(id) => onChange({ provider: id, fields: {} })}
          />
        )}
      </Field>
      {provider?.fields.map((f) => (
        <Field
          key={`${value.provider} ${f.name}`}
          label={f.label}
          help={
            f.secret && stored === value.provider
              ? "Stored. Leave empty to keep it, unless you change another field here."
              : undefined
          }
        >
          {(c) => (
            <Input
              {...c}
              mono
              type={f.secret ? "password" : "text"}
              autoComplete="off"
              value={value.fields[f.name] ?? ""}
              onChange={(e) =>
                onChange({ provider: value.provider, fields: { ...value.fields, [f.name]: e.target.value } })
              }
            />
          )}
        </Field>
      ))}
    </>
  );
}
