// F12's own authority on the Certificates page: what it may sign, and how devices come to trust it.
import { useState } from "react";
import { useAuthority } from "@/api/certificates";
import { call } from "@/api/client";
import { useAction } from "@/api/queries";
import { saveText } from "@/lib/files";
import { when } from "@/lib/utils";
import { CreateAuthority } from "./create-authority";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { TrustSteps } from "./trust-steps";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export function OwnAuthority({ admin }: { admin: boolean }) {
  const { data, error } = useAuthority();
  const [creating, setCreating] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const remove = useAction(() => call("DELETE", "authority"));
  const close = () => setCreating(false);
  if (!data) return <Card title="Own authority">{error ? <Failure error={error} /> : <Loading />}</Card>;
  return (
    <Card title="Own authority">
      {data.exists ? (
        <div className="grid gap-4">
          <p>
            <strong className="font-medium">{data.certificate.subject}</strong> signs for {data.domains.join(", ")} and
            nothing else, until {when(data.certificate.notAfter)}. <strong>Not for public sites:</strong> only devices
            that trust it accept its certificates.
          </p>
          <p className="text-[13px] text-muted">
            SHA-256, to compare on the device: <code className="break-all">{data.certificate.sha256}</code>
          </p>
          <div className="flex flex-wrap gap-2">
            <Button look="go" onClick={() => saveText(data.certificate.pem, "f12-authority.crt")}>
              Download f12-authority.crt
            </Button>
            {admin && <Button onClick={() => setCreating(true)}>Change domains</Button>}
            {admin && (
              <Button
                look="quiet"
                disabled={remove.isPending}
                onClick={() =>
                  deleting ? remove.mutate(undefined, { onSettled: () => setDeleting(false) }) : setDeleting(true)
                }
              >
                {deleting ? "Yes, delete the authority" : "Delete"}
              </Button>
            )}
          </div>
          <Failure error={remove.error} />
          <div>
            <h3 className="mb-2 font-medium">Trust it on your devices</h3>
            <TrustSteps />
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-4">
          <p className="max-w-prose text-muted">
            For sites inside your network that no public authority can check. You trust it once on each device; after
            that all its sites work without a warning, and F12 renews their certificates.
          </p>
          {admin && <Button onClick={() => setCreating(true)}>Create own authority</Button>}
        </div>
      )}
      <Dialog open={creating} onClose={close} title={data.exists ? "Change the domains" : "Create your own authority"}>
        <CreateAuthority domains={data.exists ? data.domains : undefined} onCreated={close} />
      </Dialog>
    </Card>
  );
}
