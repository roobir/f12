// The card on the users page for signing in to F12 with a provider.
import { useState } from "react";
import { dropAdminSignIn } from "@/api/admin-sign-in";
import { useAction, useAdminSignIn, useDraft } from "@/api/queries";
import { roles } from "@/lib/roles";
import { AdminSignInForm } from "./admin-sign-in-form";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export function AdminSignInCard() {
  const { data: now, error } = useAdminSignIn();
  const draft = useDraft().data;
  const [open, setOpen] = useState(false);
  const [asked, setAsked] = useState(false);
  const off = useAction(dropAdminSignIn);
  if (!now || !draft) return error ? <Failure error={error} /> : <Loading />;
  return (
    <Card title="Sign in with a provider">
      <State state={now.on ? "healthy" : "unknown"}>{now.on ? `On, with ${now.provider}` : "Off"}</State>
      <p className="mt-2 mb-4 max-w-prose text-muted">
        People then use the account they already have, and their groups there decide what they may do here. Passwords
        keep working, and one administrator always keeps one, for the day that the provider is down.
      </p>
      {now.on && (
        <dl className="mb-4 grid max-w-prose gap-x-6 gap-y-1 sm:grid-cols-[auto_1fr]">
          <dt className="text-muted">Provider</dt>
          <dd className="break-all">{now.issuer}</dd>
          {roles
            .filter((r) => now.roles?.[r.value]?.length)
            .map((r) => (
              <Entry key={r.value} label={r.label} groups={now.roles?.[r.value] ?? []} />
            ))}
        </dl>
      )}
      <div className="flex flex-wrap gap-2">
        <Button look={now.on ? undefined : "go"} onClick={() => setOpen(true)}>
          {now.on ? "Change" : "Set up"}
        </Button>
        {now.on && (
          <Button
            look="quiet"
            disabled={off.isPending}
            onClick={() => (asked ? off.mutate(undefined, { onSettled: () => setAsked(false) }) : setAsked(true))}
          >
            {asked ? "Yes, sign these people out and turn it off" : "Turn off"}
          </Button>
        )}
      </div>
      <Failure error={off.error} />
      <Dialog open={open} onClose={() => setOpen(false)} title="Sign in to F12 with a provider">
        <AdminSignInForm now={now} providers={draft.identity.map((p) => p.body)} onDone={() => setOpen(false)} />
      </Dialog>
    </Card>
  );
}

const Entry = ({ label, groups }: { label: string; groups: string[] }) => (
  <>
    <dt className="text-muted">{label}</dt>
    <dd className="font-mono text-[13px] break-all">{groups.join(", ")}</dd>
  </>
);
