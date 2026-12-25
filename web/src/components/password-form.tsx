// The form to change one's own password. Afterwards the server ends the session.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function PasswordForm({ temporary = false }: { temporary?: boolean }) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const change = useAction(() => call("PUT", "me/password", { current, new: next }));
  return (
    <Form onSubmit={() => change.mutate()} error={change.error}>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label={temporary ? "Temporary password" : "Current password"}>
          {(c) => (
            <Input
              {...c}
              type="password"
              autoComplete="current-password"
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
            />
          )}
        </Field>
        <Field
          label="New password"
          help={`At least 12 characters. ${temporary ? "You then sign in with it." : "You are signed out everywhere and sign in again with it."}`}
        >
          {(c) => (
            <Input
              {...c}
              type="password"
              autoComplete="new-password"
              value={next}
              onChange={(e) => setNext(e.target.value)}
            />
          )}
        </Field>
      </div>
      <div>
        <Button type="submit" look={temporary ? "go" : undefined} disabled={change.isPending || !current || !next}>
          {temporary ? "Save password" : "Change password"}
        </Button>
      </div>
    </Form>
  );
}
