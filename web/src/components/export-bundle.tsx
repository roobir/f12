// The dialog that makes the encrypted file and saves it.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useMe } from "@/api/queries";
import { fromBase64, save } from "@/lib/files";
import { CodeInput } from "./code-input";
import { Field, Form } from "./form";
import { PasswordField } from "./password-field";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function ExportBundle({ onDone }: { onDone: () => void }) {
  const { data: me } = useMe();
  const [passphrase, setPassphrase] = useState("");
  const [again, setAgain] = useState("");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const make = useAction(() => call<{ data: string }>("POST", "bundle/export", { passphrase, password, code }));
  const differs = again !== "" && again !== passphrase;
  const submit = () =>
    make.mutate(undefined, {
      onSuccess: ({ data }) => {
        save(fromBase64(data), `f12-${new Date().toISOString().slice(0, 10)}.bundle`);
        onDone();
      },
    });
  return (
    <Form onSubmit={submit} error={make.error}>
      <Field
        label="Passphrase for the file"
        help="At least 12 characters. Nobody can open the file without it, so keep it somewhere safe."
      >
        {(c) => (
          <Input
            {...c}
            type="password"
            autoComplete="new-password"
            value={passphrase}
            onChange={(e) => setPassphrase(e.target.value)}
            autoFocus
          />
        )}
      </Field>
      <Field label="Passphrase again" help={differs && <span className="text-stop">The two are not the same.</span>}>
        {(c) => (
          <Input
            {...c}
            type="password"
            autoComplete="new-password"
            value={again}
            onChange={(e) => setAgain(e.target.value)}
          />
        )}
      </Field>
      <PasswordField value={password} onChange={setPassword} />
      {me?.secondFactor && <CodeInput value={code} onChange={setCode} />}
      <div>
        <Button
          type="submit"
          look="go"
          disabled={make.isPending || !passphrase || again !== passphrase || !password || (me?.secondFactor && !code)}
        >
          {make.isPending ? "Encrypting..." : "Export"}
        </Button>
      </div>
    </Form>
  );
}
