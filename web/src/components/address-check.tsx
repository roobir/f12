// Answers whether CrowdSec lists an address, also if it never came.
import { useState } from "react";
import { type ListedNow, useListedNow } from "@/api/listed";
import { describeListing, isOneAddress } from "@/lib/listed";
import { when } from "@/lib/utils";
import { Failure, Field } from "./form";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function AddressCheck() {
  const [typed, setTyped] = useState("");
  const [asked, setAsked] = useState("");
  const { data, error } = useListedNow(asked);
  return (
    <form
      className="border-y py-4"
      onSubmit={(event) => {
        event.preventDefault();
        setAsked(typed.trim());
      }}
    >
      <div className="flex flex-wrap items-end gap-3">
        <Field label="Is this address listed?" className="w-full sm:w-72">
          {(c) => (
            <Input {...c} mono placeholder="198.51.100.23" value={typed} onChange={(e) => setTyped(e.target.value)} />
          )}
        </Field>
        <Button type="submit" disabled={!typed.trim()}>
          Look it up
        </Button>
      </div>
      <div aria-live="polite" className="mt-3 empty:hidden">
        {asked && error && <Failure error={error} />}
        {asked && data && <p>{answer(asked, data)}</p>}
      </div>
    </form>
  );
}

function answer(address: string, now: ListedNow): string {
  if (!now.listed) return `No, ${address} is not listed. CrowdSec lets it in.`;
  const as = isOneAddress(now.network) ? "" : ` as part of the network ${now.network}`;
  const why = describeListing(now);
  const end = now.allowed
    ? "F12 lets it in all the same, because it is in a network under Never block."
    : `The listing ends ${when(now.until)}, unless CrowdSec extends it.`;
  return `Yes, ${address} is listed${as}. ${why ? `${why}. ` : ""}${end}`;
}
