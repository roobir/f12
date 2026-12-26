// The dialogs that lead to a new certificate, whoever vouches for it.
import { useAccount } from "@/api/acme";
import { useAuthority } from "@/api/certificates";
import { wildcardFor } from "@/lib/hosts";
import { useAllowed } from "@/lib/roles";
import { AddCertificate, type Way } from "./add-certificate";
import { CreateAuthority } from "./create-authority";
import { DNSProvider } from "./dns-provider";
import { ImportCertificate } from "./import-certificate";
import { LocalCertificate } from "./local-certificate";
import { OrderCertificate } from "./order-certificate";
import { RequestCertificate } from "./request-certificate";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export type Step = Way | "choose";

const titles: Record<Step, string> = {
  choose: "Add a certificate",
  order: "Order a certificate",
  own: "Create a certificate with your own authority",
  self: "Create a self-signed certificate",
  request: "Create a certificate request",
  import: "Import a certificate",
};

type Props = {
  step: Step;
  /** The hostname that needs the certificate, if a site led here. */
  host?: string;
  onStep: (step: Step) => void;
  onRequested: (id: string) => void;
  onClose: () => void;
};

export function NewCertificate({ step, host, onStep, onRequested, onClose }: Props) {
  const admin = useAllowed("admin");
  const account = useAccount(true).data;
  const authority = useAuthority().data;
  const names = host ? [wildcardFor(host)] : [];
  const content = {
    choose: <AddCertificate onChoose={onStep} />,
    order: account?.configured ? (
      <OrderCertificate host={host} onOrdered={onClose} />
    ) : (
      <>
        {admin ? (
          <>
            <p className="mb-4 text-muted">First tell F12 how to prove that a domain is yours.</p>
            <DNSProvider />
          </>
        ) : (
          <p>An administrator has to set up a DNS provider first.</p>
        )}
        <p className="mt-5 border-t pt-4">
          No public domain, or another DNS service?{" "}
          <Button look="quiet" onClick={() => onStep("choose")}>
            See the other ways
          </Button>
        </p>
      </>
    ),
    own: authority?.exists ? (
      <LocalCertificate by="own" domains={authority.domains} names={names} onMade={onClose} />
    ) : admin ? (
      <CreateAuthority onCreated={() => onStep("own")} />
    ) : (
      <p>An administrator has to create the authority first.</p>
    ),
    self: <LocalCertificate by="self" names={names} onMade={onClose} />,
    request: <RequestCertificate onCreated={onRequested} />,
    import: <ImportCertificate onImported={onClose} />,
  }[step];
  const description =
    step === "request" ? "For an authority that F12 cannot order from, such as the one of your company." : undefined;
  return (
    <Dialog open onClose={onClose} title={titles[step]} description={description}>
      {content}
    </Dialog>
  );
}
