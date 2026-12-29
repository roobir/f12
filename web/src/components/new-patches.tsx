// Getting a newer list of virtual patches, from the release list or from a file.
import { useState } from "react";
import { call } from "@/api/client";
import { usePatchOffer } from "@/api/patches";
import { useAction } from "@/api/queries";
import { toBase64 } from "@/lib/files";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";
import { Failure, Field, Form } from "./form";
import { ReleaseNotes } from "./release-notes";
import { State } from "./state";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";
import { Dialog } from "./ui/dialog";

export function NewPatches() {
  const admin = useAllowed("admin");
  const operator = useAllowed("operator");
  const [checking, setChecking] = useState(false);
  const [uploading, setUploading] = useState(false);
  const offer = usePatchOffer(checking);
  const install = useAction((version: string) => call("POST", `patches/offer/${version}`));
  const found = offer.data;
  if (!operator) return null;
  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap gap-2">
        <Button disabled={offer.isFetching} onClick={() => (checking ? offer.refetch() : setChecking(true))}>
          {offer.isFetching ? "Checking..." : "Check for new patches"}
        </Button>
        {admin && <Button onClick={() => setUploading(true)}>Load from file</Button>}
      </div>
      <Failure error={offer.error} />
      {found && !found.version && <State state="healthy">There is no newer list.</State>}
      {found?.version && (
        <div>
          <p className="font-medium">
            List {found.version} is available, with {count(found.added, "new patch", "new patches")}
          </p>
          {found.changelog && <ReleaseNotes text={found.changelog} />}
          {admin && (
            <Button
              look="go"
              className="mt-3"
              disabled={install.isPending}
              onClick={() => found.version && install.mutate(found.version)}
            >
              {install.isPending ? "Installing..." : "Install on all hosts"}
            </Button>
          )}
        </div>
      )}
      <Failure error={install.error} />
      <Dialog title="Load patches from a file" open={uploading} onClose={() => setUploading(false)}>
        <UploadPatches onDone={() => setUploading(false)} />
      </Dialog>
    </div>
  );
}

function UploadPatches({ onDone }: { onDone: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const load = useAction(async () => call("POST", "patches/file", { data: await toBase64(file as File) }));
  return (
    <Form onSubmit={() => load.mutate(undefined, { onSuccess: onDone })} error={load.error}>
      <Field label="File" help="For servers without internet access: f12-patches-VERSION.json from the F12 releases.">
        {(c) => <Input {...c} type="file" accept=".json" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />}
      </Field>
      <p>F12 checks the signature, then all hosts use the new list.</p>
      <div>
        <Button type="submit" look="go" disabled={load.isPending || !file}>
          {load.isPending ? "Installing..." : "Install"}
        </Button>
      </div>
    </Form>
  );
}
