// One person in the list of users, with what an administrator can do about them.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import type { Handover, User } from "@/api/types";
import { roleName } from "@/lib/roles";
import { when } from "@/lib/utils";
import { Failure } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";

type RowProps = { user: User; own: boolean; onChangeRole: () => void; onReset: (made: Handover) => void };

export function UserRow({ user, own, onChangeRole, onReset }: RowProps) {
  const [asked, setAsked] = useState<"reset" | "codes" | "delete" | null>(null);
  const reset = useAction(() => call<Handover>("POST", `users/${user.id}/password`));
  const remove = useAction(() => call("DELETE", `users/${user.id}`));
  const codesOff = useAction(() => call("DELETE", `users/${user.id}/second-factor`));
  const busy = reset.isPending || remove.isPending || codesOff.isPending;
  const resetNow = () =>
    reset.mutate(undefined, {
      onSuccess: (made) => {
        setAsked(null);
        reset.reset(); // forgets the password; from here only the dialog holds it
        onReset(made);
      },
    });
  return (
    <tr>
      <td>
        <span className="font-semibold">{user.name}</span>
        {own && <span className="text-muted"> (you)</span>}
        {user.external && <p className="text-[13px] text-muted">Signs in with a provider</p>}
        <Failure error={reset.error ?? remove.error ?? codesOff.error} />
      </td>
      <td>{roleName(user.role)}</td>
      <td>
        {user.external ? (
          <span className="text-muted">Up to the provider</span>
        ) : (
          <State state={user.secondFactor ? "healthy" : "unknown"}>{user.secondFactor ? "On" : "Off"}</State>
        )}
      </td>
      <td>
        <SignInState user={user} />
      </td>
      <td className="whitespace-nowrap">
        {own ? (
          <span className="text-muted">Another administrator can change your account</span>
        ) : (
          <>
            {!user.external && (
              <>
                <Button look="quiet" onClick={onChangeRole} disabled={busy}>
                  Change role
                </Button>
                <Button
                  look="quiet"
                  onClick={() => (asked === "reset" ? resetNow() : setAsked("reset"))}
                  disabled={busy}
                >
                  {asked === "reset" ? `Yes, sign ${user.name} out and reset` : "Reset password"}
                </Button>
              </>
            )}
            {user.secondFactor && (
              <Button
                look="quiet"
                onClick={() =>
                  asked === "codes"
                    ? codesOff.mutate(undefined, { onSettled: () => setAsked(null) })
                    : setAsked("codes")
                }
                disabled={busy}
              >
                {asked === "codes" ? `Yes, let ${user.name} sign in without codes` : "Turn off codes"}
              </Button>
            )}
            <Button
              look="quiet"
              onClick={() => (asked === "delete" ? remove.mutate() : setAsked("delete"))}
              disabled={busy}
            >
              {asked === "delete" ? `Yes, delete ${user.name}` : "Delete"}
            </Button>
          </>
        )}
      </td>
    </tr>
  );
}

function SignInState({ user }: { user: User }) {
  if (user.temporaryUntil * 1000 > Date.now()) return <State state="draining">Has a temporary password</State>;
  if (user.temporaryUntil > 0) return <State state="failed">Temporary password expired</State>;
  return user.lastSignIn > 0 ? when(user.lastSignIn) : <span className="text-muted">Never</span>;
}
