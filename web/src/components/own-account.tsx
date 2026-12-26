// Who is signed in, at the bottom of the sidebar, with the way out.
import { useMe, useSignInChoice } from "@/api/queries";
import type { User } from "@/api/types";
import { roleName } from "@/lib/roles";
import { SignOut } from "./sign-out";

/** F12 puts the provider behind the name when somebody with a password already has it. Here it has a line of its own. */
export const shortName = ({ name, external }: User): string => (external ? name.replace(/(?<=.)@.*$/, "") : name);

export function OwnAccount() {
  const me = useMe().data;
  const provider = useSignInChoice().data?.name;
  if (!me) return null;
  return (
    <div className="flex items-center justify-between gap-2">
      <div className="min-w-0 leading-tight" title={me.name}>
        <span className="block truncate font-medium">{shortName(me)}</span>
        <span className="block truncate text-xs text-muted">
          {me.external ? (provider ?? "Sign-in provider") : roleName(me.role)}
        </span>
      </div>
      <div className="flex-none">
        <SignOut />
      </div>
    </div>
  );
}
