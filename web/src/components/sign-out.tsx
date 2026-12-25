// The sign-out button.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { Button } from "./ui/button";

export function SignOut() {
  const [failed, setFailed] = useState(false);
  const signOut = useAction(async () => {
    await call("DELETE", "session").catch((error) => {
      setFailed(true);
      throw error;
    });
    location.assign("/"); // a full load drops everything this session had in memory
  });
  return (
    <Button look="quiet" onClick={() => signOut.mutate()} disabled={signOut.isPending}>
      {failed ? "Sign out failed, try again" : "Sign out"}
    </Button>
  );
}
