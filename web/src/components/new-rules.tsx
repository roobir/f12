// Getting newer rules for the attack filter, from the release list or from a file.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useRulesOffer } from "@/api/queries";
import { toBase64 } from "@/lib/files";
import { useAllowed } from "@/lib/roles";
import { Failure, Field, Form } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function NewRules() {
  const admin = useAllowed("admin");
  const [checking, setChecking] = useState(false);
  const offer = useRulesOffer(checking);
  const start = useAction((version: string) => call("POST", `rules/offer/${version}`));
  const found = offer.data;
  return (
    <div className="grid gap-3">
      <div>
        <Button disabled={offer.isFetching} onClick={() => (checking ? offer.refetch() : setChecking(true))}>
          {offer.isFetching ? "Checking..." : "Check for new rules"}
        </Button>
      </div>
      <Failure error={offer.error} />
      {found && !found.version && <State state="healthy">There are no newer rules.</State>}
      {found?.version && (
        <div>
          <p className="font-medium">Rules {found.version} are available</p>
          {found.urgent && (
            <p className="mt-1">
              <State state="failed">They close a serious gap.</State>
            </p>
          )}
          {found.changelog && (
            <pre className="mt-2 max-h-52 overflow-auto rounded-md border bg-panel p-3 font-sans whitespace-pre-wrap">
              {found.changelog}
            </pre>
          )}
          {admin && (
            <Button
              look="go"
              className="mt-3"
              disabled={start.isPending}
              onClick={() => found.version && start.mutate(found.version)}
            >
              {start.isPending ? "Starting..." : "Start trial of seven days"}
            </Button>
          )}
        </div>
      )}
      <Failure error={start.error} />
    </div>
  );
}

export function UploadRules({ onDone }: { onDone: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const load = useAction(async () => call("POST", "rules/file", { data: await toBase64(file as File) }));
  return (
    <Form onSubmit={() => load.mutate(undefined, { onSuccess: onDone })} error={load.error}>
      <Field label="File" help="For servers without internet access: f12-rules-VERSION.tar.gz from the F12 releases.">
        {(c) => <Input {...c} type="file" accept=".gz" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />}
      </Field>
      <p>F12 checks the signature. The rules only report for seven days, then they protect your sites.</p>
      <div>
        <Button type="submit" look="go" disabled={load.isPending || !file}>
          {load.isPending ? "Checking..." : "Start trial"}
        </Button>
      </div>
    </Form>
  );
}
