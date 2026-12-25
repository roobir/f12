// The way to the sign-in provider, on the sign-in page.
import { useState } from "react";
import { useSignInChoice } from "@/api/queries";
import { Failure } from "./form";
import { Button } from "./ui/button";

const reasons: Record<string, string> = {
  failed: "Signing in with the provider did not work. Try again; the audit log of F12 has the details.",
  groups: "Your account is in none of the groups that may use F12. Ask an administrator.",
  name: "Another user already has your name. Ask an administrator.",
  wait: "Too many attempts. Wait a minute, then try again.",
};

/** Reads why the provider's answer was refused, and cleans the address bar. */
function takeReason(): Error | null {
  const code = new URLSearchParams(window.location.search).get("signin");
  if (!code) return null;
  window.history.replaceState(null, "", window.location.pathname);
  return new Error(reasons[code] ?? reasons.failed);
}

export function ProviderButton() {
  const choice = useSignInChoice().data;
  const [refused] = useState(takeReason);
  return (
    <>
      {refused && (
        <div className="mb-4">
          <Failure error={refused} />
        </div>
      )}
      {choice?.start && (
        <>
          <Button asChild look="go" className="w-full">
            <a href={choice.start}>Sign in with {choice.name}</a>
          </Button>
          <p className="my-5 flex items-center gap-3 text-[13px] text-muted before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border">
            or with a password
          </p>
        </>
      )}
    </>
  );
}
