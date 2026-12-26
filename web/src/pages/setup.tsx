// First run, step 1: the administrator. The code proves that this person controls the container.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { View } from "@/api/types";
import { Field, Form } from "@/components/form";
import { Gate } from "@/components/gate";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/controls";

const views: { value: View; label: string; about: string }[] = [
  { value: "quick", label: "Quick", about: "One form per site. Good for a home server." },
  { value: "enterprise", label: "Enterprise", about: "Pools, monitors, rules and TLS profiles as separate objects." },
];

export function Setup() {
  const [form, setForm] = useState({ token: "", name: "admin", password: "", view: "quick" as View });
  const create = useAction(async () => {
    await call("POST", "setup", form);
    history.replaceState(null, "", "/welcome"); // where the interface opens once it is signed in
  });
  const text = (key: "token" | "name" | "password") => ({
    value: form[key],
    onChange: (e: { target: { value: string } }) => setForm({ ...form, [key]: e.target.value }),
  });
  return (
    <Gate title="Set up F12" about="Create the first administrator." wide>
      <Form onSubmit={() => create.mutate()} error={create.error}>
        <Field
          label="Setup code"
          help={
            <>
              This prints it: <code className="text-text">docker compose exec f12 f12 setup-code</code>. In an LXC
              container it is <code className="text-text">f12 setup-code</code>, and on the Proxmox host{" "}
              <code className="text-text">pct exec ID f12 setup-code</code>.
            </>
          }
        >
          {(c) => <Input {...c} mono {...text("token")} autoComplete="off" autoFocus required />}
        </Field>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="User name">{(c) => <Input {...c} {...text("name")} autoComplete="username" required />}</Field>
          <Field label="Password" help="At least 12 characters.">
            {(c) => <Input {...c} type="password" {...text("password")} autoComplete="new-password" required />}
          </Field>
        </div>
        <fieldset>
          <legend className="mb-1.5 font-medium">View</legend>
          <div className="grid gap-2 sm:grid-cols-2">
            {views.map((v) => (
              <label
                key={v.value}
                className="cursor-pointer rounded-lg border border-control p-3 has-checked:border-accent has-checked:bg-panel"
              >
                <input
                  type="radio"
                  name="view"
                  className="mr-2 accent-accent"
                  checked={form.view === v.value}
                  onChange={() => setForm({ ...form, view: v.value })}
                />
                <span className="font-medium">{v.label}</span>
                <span className="mt-1 block text-[13px] text-muted">{v.about}</span>
              </label>
            ))}
          </div>
          <p className="mt-1.5 text-[13px] text-muted">You can switch at any time.</p>
        </fieldset>
        <Button type="submit" look="go" disabled={create.isPending || !form.token || !form.name || !form.password}>
          {create.isPending ? "Creating..." : "Create administrator"}
        </Button>
      </Form>
    </Gate>
  );
}
