// Certificates and the DNS provider that proves domain ownership.
import { useState } from "react";
import { useSearchParams } from "wouter";
import { useAccount } from "@/api/acme";
import { useCertificates } from "@/api/queries";
import { CertificateRow } from "@/components/certificate-row";
import { DNSProvider } from "@/components/dns-provider";
import { Failure } from "@/components/form";
import { ImportCertificate } from "@/components/import-certificate";
import { Card, Empty, Loading, Page, Table } from "@/components/layout";
import { OpenRequest } from "@/components/open-request";
import { OrderCertificate } from "@/components/order-certificate";
import { RequestCertificate } from "@/components/request-certificate";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { useAllowed } from "@/lib/roles";

export function Certificates() {
  const { data, error, isPending } = useCertificates();
  const operator = useAllowed("operator");
  const admin = useAllowed("admin");
  const configured = useAccount(operator).data?.configured;
  const [search, setSearch] = useSearchParams();
  const host = search.get("for") ?? undefined;
  const [open, setOpen] = useState<"order" | "import" | "request" | null>(host ? "order" : null);
  const [waiting, setWaiting] = useState<string | null>(null); // the certificate whose request is shown
  const close = () => {
    setOpen(null);
    setWaiting(null);
    setSearch({}, { replace: true });
  };
  if (isPending) return <Loading />;
  if (error) return <Failure error={error} />;
  const certificates = data ?? [];
  const actions = operator && (
    <>
      <Button onClick={() => setOpen("import")}>Import</Button>
      <Button onClick={() => setOpen("request")}>Create request (CSR)</Button>
      <Button look="go" onClick={() => setOpen("order")}>
        Order certificate
      </Button>
    </>
  );
  return (
    <Page title="Certificates" action={certificates.length > 0 && actions}>
      {certificates.length === 0 ? (
        <Empty title="No certificates yet" action={<div className="flex justify-center gap-2">{actions}</div>}>
          Order a free certificate from Let's Encrypt, create a request for your own authority, or import one you have.
          F12 renews the ones it ordered.
        </Empty>
      ) : (
        <Table head={["Names", "State", "Valid until", "Source", "Actions"]}>
          {certificates.map((c) => (
            <CertificateRow key={c.id} certificate={c} operator={operator} onRequest={setWaiting} />
          ))}
        </Table>
      )}
      {admin && (
        <Card title="DNS provider">
          <DNSProvider />
        </Card>
      )}
      <Dialog open={open === "import"} onClose={close} title="Import a certificate">
        <ImportCertificate onImported={close} />
      </Dialog>
      <Dialog
        open={open === "request" && !waiting}
        onClose={close}
        title="Create a certificate request"
        description="For an authority that F12 cannot order from, such as the one of your company."
      >
        <RequestCertificate onCreated={setWaiting} />
      </Dialog>
      {waiting && (
        <Dialog open onClose={close} title="Certificate request">
          <OpenRequest
            id={waiting}
            renewal={certificates.some((c) => c.id === waiting && c.notAfter > 0)}
            onDone={close}
          />
        </Dialog>
      )}
      <Dialog open={open === "order"} onClose={close} title="Order a certificate">
        {configured ? (
          <OrderCertificate host={host} onOrdered={close} />
        ) : admin ? (
          <>
            <p className="mb-4 text-muted">First tell F12 how to prove that a domain is yours.</p>
            <DNSProvider />
          </>
        ) : (
          <p>An administrator has to set up a DNS provider first.</p>
        )}
      </Dialog>
    </Page>
  );
}
