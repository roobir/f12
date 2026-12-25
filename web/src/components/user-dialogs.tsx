// The windows of the users page: add someone, change a role, hand over a password.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { Handover, Role, User } from "@/api/types";
import { when } from "@/lib/utils";
import { CopyButton } from "./copy-button";
import { Field, Form } from "./form";
import { RoleChoice } from "./role-choice";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function AddUser({ onAdded }: { onAdded: (handover: Handover) => void }) {
  const [name, setName] = useState("");
  const [role, setRole] = useState<Role>("reader");
  const add = useAction(() => call<Handover>("POST", "users", { name, role }));
  return (
    <Form onSubmit={() => add.mutate(undefined, { onSuccess: onAdded })} error={add.error}>
      <Field label="User name" help="F12 makes a temporary password, which you pass on.">
        {(c) => <Input {...c} value={name} onChange={(e) => setName(e.target.value)} autoComplete="off" autoFocus />}
      </Field>
      <RoleChoice value={role} onChange={setRole} />
      <div>
        <Button type="submit" look="go" disabled={add.isPending || !name.trim()}>
          Add user
        </Button>
      </div>
    </Form>
  );
}

export function ChangeRole({ user, onChanged }: { user: User; onChanged: () => void }) {
  const [role, setRole] = useState(user.role);
  const change = useAction(() => call("PUT", `users/${user.id}/role`, { role }));
  return (
    <Form onSubmit={() => change.mutate(undefined, { onSuccess: onChanged })} error={change.error}>
      <RoleChoice value={role} onChange={setRole} />
      <div>
        <Button type="submit" look="go" disabled={change.isPending || role === user.role}>
          Change role
        </Button>
      </div>
    </Form>
  );
}

export function HandOver({ handover, onDone }: { handover: Handover; onDone: () => void }) {
  return (
    <div className="grid gap-4">
      <output className="rounded-md border border-control bg-panel px-3 py-2.5 text-center font-mono text-base break-all select-all">
        {handover.password}
      </output>
      <p className="text-muted">
        Give it to {handover.name} in a safe way. It works until {when(handover.until)} and has to be replaced at the
        first sign-in.
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <CopyButton text={handover.password} label="Copy password" />
        <Button onClick={onDone}>Done</Button>
      </div>
    </div>
  );
}
