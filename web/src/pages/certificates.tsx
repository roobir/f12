// Certificates, F12's own authority, and the DNS provider that proves domain ownership.
import { useState } from "react";
import { useSearchParams } from "wouter";
import { useCertificates } from "@/api/queries";
import { CertificateLook } from "@/components/certificate-look";
import { CertificateRow } from "@/components/certificate-row";
import { DNSProvider } from "@/components/dns-provider";
import { Failure } from "@/components/form";
import { Card, Empty, Loading, Page, Table } from "@/components/layout";
import { NewCertificate, type Step } from "@/components/new-certificate";
import { OpenRequest } from "@/components/open-request";
import { OwnAuthority } from "@/components/own-authority";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { useAllowed } from "@/lib/roles";

export function Certificates() {
  const { data, error, isPending } = useCertificates();
  const operator = useAllowed("operator");
  const admin = useAllowed("admin");
  const [search, setSearch] = useSearchParams();
  const host = search.get("for") ?? undefined;
  const [step, setStep] = useState<Step | null>(host ? "order" : null);
  const [waiting, setWaiting] = useState<string | null>(null); // the certificate whose request is shown
  const [looking, setLooking] = useState<string | null>(null);
  const close = () => {
    setStep(null);
    setWaiting(null);
    setLooking(null);
    setSearch({}, { replace: true });
  };
  if (isPending) return <Loading />;
  if (error) return <Failure error={error} />;
  const certificates = data ?? [];
  const add = operator && (
    <Button look="go" onClick={() => setStep("choose")}>
      Add certificate
    </Button>
  );
  return (
    <Page title="Certificates" action={certificates.length > 0 && add}>
      {certificates.length === 0 ? (
        <Empty title="No certificates yet" action={add}>
          Order a free one from Let's Encrypt, let F12 sign one for your own network, or bring one you have. F12 renews
          the ones it ordered or signed with its own authority.
        </Empty>
      ) : (
        <Table head={["Names", "State", "Valid until", "Source", "Actions"]}>
          {certificates.map((c) => (
            <CertificateRow
              key={c.id}
              certificate={c}
              operator={operator}
              onRequest={setWaiting}
              onLook={() => setLooking(c.id)}
            />
          ))}
        </Table>
      )}
      <OwnAuthority admin={admin} />
      {admin && (
        <Card title="DNS provider">
          <DNSProvider />
        </Card>
      )}
      {step && !waiting && operator && (
        <NewCertificate step={step} host={host} onStep={setStep} onRequested={setWaiting} onClose={close} />
      )}
      {waiting && (
        <Dialog open onClose={close} title="Certificate request">
          <OpenRequest
            id={waiting}
            renewal={certificates.some((c) => c.id === waiting && c.notAfter > 0)}
            onDone={close}
          />
        </Dialog>
      )}
      <Dialog open={looking !== null} onClose={close} title="Certificate">
        {looking && <CertificateLook id={looking} />}
      </Dialog>
    </Page>
  );
}
