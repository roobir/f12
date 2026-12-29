// The bar above every page: the draft differs from what is running. Reviewing and publishing happen here.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useChanges, useHosts } from "@/api/queries";
import type { Change } from "@/api/types";
import { describeFields } from "@/lib/changes";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";
import { Failure, Field, Form } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";
import { Dialog } from "./ui/dialog";

const kinds: Record<string, string> = {
  sites: "Site",
  pools: "Pool",
  monitors: "Health monitor",
  rewrites: "Host rewrite",
  tls: "TLS profile",
  waf: "Filter profile",
  scripts: "Script",
  apps: "App",
  endpoints: "Endpoints",
  identity: "Sign-in provider",
  settings: "Settings",
};

export function DraftBar() {
  const changes = useChanges().data ?? [];
  const operator = useAllowed("operator");
  const [reviewing, setReviewing] = useState(false);
  if (changes.length === 0) return null;
  return (
    <div className="frame flex flex-wrap items-center gap-3 px-4 py-2.5">
      <State state="draining">
        <strong className="font-semibold">{count(changes.length, "change")} not live yet</strong>
      </State>
      {operator && (
        <Button look="live" className="ml-auto" onClick={() => setReviewing(true)}>
          Review and publish
        </Button>
      )}
      {reviewing && <Review changes={changes} onClose={() => setReviewing(false)} />}
    </div>
  );
}

function Review({ changes, onClose }: { changes: Change[]; onClose: () => void }) {
  const [comment, setComment] = useState("");
  const publish = useAction(() => call("POST", "publish", { comment }));
  const discard = useAction(() => call("POST", "discard"));
  const [discarding, setDiscarding] = useState(false);
  const hosts = useHosts().data?.hosts ?? [];
  const busy = publish.isPending || discard.isPending;
  return (
    <Dialog
      open
      onClose={onClose}
      title="Publish changes"
      description="Visitors get the new configuration at once. Open connections are kept, and you can go back to any earlier version."
    >
      <ul className="mb-5 max-h-60 overflow-y-auto rounded-md border">
        {changes.map((c) => (
          <li key={`${c.kind}/${c.id}`} className="flex justify-between gap-3 border-t px-3 py-2 first:border-t-0">
            <span>
              <span className="text-muted">{kinds[c.kind] ?? c.kind}</span> {c.kind !== "settings" && c.name}
              {c.fields && <span className="block text-[13px] text-muted">{describeFields(c.fields)}</span>}
            </span>
            <span className={c.what === "removed" ? "font-medium text-stop" : "font-medium"}>{c.what}</span>
          </li>
        ))}
      </ul>
      <Form onSubmit={() => publish.mutate(undefined, { onSuccess: onClose })} error={publish.error}>
        <Field label="Comment" help="Optional. Shown in the list of versions.">
          {(control) => (
            <Input {...control} value={comment} onChange={(e) => setComment(e.target.value)} maxLength={200} />
          )}
        </Field>
        <Failure error={discard.error} />
        {publish.isPending && hosts.length > 1 && (
          <p role="status" className="text-muted">
            One host of each group tries the new settings first. The others follow if all goes well.
          </p>
        )}
        <div className="flex flex-wrap gap-2">
          <Button type="submit" look="live" disabled={busy}>
            {publish.isPending ? "Publishing..." : "Publish"}
          </Button>
          <Button onClick={onClose}>Keep editing</Button>
          <Button
            look="danger"
            className="ml-auto"
            disabled={busy}
            onClick={() => (discarding ? discard.mutate(undefined, { onSuccess: onClose }) : setDiscarding(true))}
          >
            {discarding ? `Yes, discard ${count(changes.length, "change")}` : "Discard changes"}
          </Button>
        </div>
      </Form>
    </Dialog>
  );
}
