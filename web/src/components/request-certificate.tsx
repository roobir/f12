// The dialog that makes a key and a certificate request (CSR) for an authority of your own.
import { useState } from "react";
import { useAction } from "@/api/queries";
import { createRequest, type KeyKind, type Subject } from "@/api/requests";
import { keyKinds } from "@/lib/key-kinds";
import { Field, Form } from "./form";
import { ListInput } from "./list-input";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

const details: readonly (readonly [keyof Subject, string])[] = [
  ["organization", "Organization"],
  ["unit", "Department"],
  ["locality", "City"],
  ["state", "State or province"],
];

export function RequestCertificate({ onCreated }: { onCreated: (id: string) => void }) {
  const [names, setNames] = useState<string[]>([]);
  const [kind, setKind] = useState<KeyKind>("ecdsa-p256");
  const [subject, setSubject] = useState<Subject>({});
  const create = useAction(() => createRequest({ names, kind, subject }));
  return (
    <Form onSubmit={() => create.mutate(undefined, { onSuccess: ({ id }) => onCreated(id) })} error={create.error}>
      <Field label="Names" help="One per line, the most important one first. *.example.com is allowed.">
        {(c) => <ListInput {...c} value={names} onChange={setNames} placeholder="pay.example.com" />}
      </Field>
      <Field label="Key" help="Made here and stored encrypted. It never leaves F12.">
        {(c) => <Select {...c} options={keyKinds} value={kind} onChange={(value) => setKind(value as KeyKind)} />}
      </Field>
      <fieldset>
        <legend className="mb-3 font-medium">Organization, if your authority asks for it</legend>
        <div className="grid gap-4 sm:grid-cols-2">
          {details.map(([key, label]) => (
            <Field key={key} label={label}>
              {(c) => (
                <Input
                  {...c}
                  maxLength={64}
                  value={subject[key] ?? ""}
                  onChange={(e) => setSubject({ ...subject, [key]: e.target.value })}
                />
              )}
            </Field>
          ))}
          <Field label="Country" help="Two letters, such as AE.">
            {(c) => (
              <Input
                {...c}
                maxLength={2}
                className="w-20"
                value={subject.country ?? ""}
                onChange={(e) => setSubject({ ...subject, country: e.target.value.toUpperCase() })}
              />
            )}
          </Field>
        </div>
      </fieldset>
      <div>
        <Button type="submit" look="go" disabled={create.isPending || names.length === 0}>
          {create.isPending ? "Creating..." : "Create request"}
        </Button>
      </div>
    </Form>
  );
}
