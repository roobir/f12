// The sign-in form: name and password first, then a one-time code from those who use them.
import { useState } from "react";
import { ApiError, call } from "@/api/client";
import { useAction } from "@/api/queries";
import { CodeInput } from "@/components/code-input";
import { Field, Form } from "@/components/form";
import { Gate } from "@/components/gate";
import { ProviderButton } from "@/components/provider-button";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/controls";

const needsCode = (error: Error | null) => error instanceof ApiError && error.codeNeeded;

export function SignIn() {
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [asksCode, setAsksCode] = useState(false);
  const signIn = useAction((sent: string) => call("POST", "session", { name, password, code: sent }));
  const submit = () =>
    signIn.mutate(code, {
      onError: (error) => {
        if (needsCode(error)) setAsksCode(true);
        setCode("");
      },
    });
  // Being asked for a code is the next step; only a wrong code is a mistake.
  const error = needsCode(signIn.error) && signIn.variables === "" ? null : signIn.error;
  const startAgain = () => {
    signIn.reset();
    setAsksCode(false);
    setPassword("");
    setCode("");
  };
  return (
    <Gate title={`Sign in${asksCode ? ` as ${name.trim()}` : ""}`} picture>
      {!asksCode && <ProviderButton />}
      <Form onSubmit={submit} error={error}>
        {asksCode ? (
          <CodeInput value={code} onChange={setCode} autoFocus />
        ) : (
          <>
            <Field label="User name">
              {(c) => (
                <Input
                  {...c}
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  autoComplete="username"
                  autoFocus
                  required
                />
              )}
            </Field>
            <Field label="Password">
              {(c) => (
                <Input
                  {...c}
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  required
                />
              )}
            </Field>
          </>
        )}
        <div className="flex flex-wrap gap-2">
          <Button
            type="submit"
            look="go"
            className="flex-1"
            disabled={signIn.isPending || !name || !password || (asksCode && !code)}
          >
            {signIn.isPending ? "Signing in..." : "Sign in"}
          </Button>
          {asksCode && <Button onClick={startAgain}>Start again</Button>}
        </div>
      </Form>
    </Gate>
  );
}
