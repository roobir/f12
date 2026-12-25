// First run, the other steps: a DNS provider, a certificate and the first site. All can wait.
import type { ReactNode } from "react";
import { Link } from "wouter";
import { useAccount } from "@/api/acme";
import { useCertificates, useDraft } from "@/api/queries";
import { DNSProvider } from "@/components/dns-provider";
import { Card, Page } from "@/components/layout";
import { OrderCertificate } from "@/components/order-certificate";
import { State } from "@/components/state";
import { Button } from "@/components/ui/button";

export function Welcome() {
  const provider = useAccount(true).data?.configured ?? false;
  const certificate = (useCertificates().data ?? []).length > 0;
  const site = (useDraft().data?.sites ?? []).length > 0;
  return (
    <Page
      title="Get your first site online"
      action={
        <Button asChild look="quiet">
          <Link href="/">Skip for now</Link>
        </Button>
      }
    >
      <Step number={1} title="Connect your DNS provider" done={provider} open={!provider}>
        <p className="mb-4 max-w-prose text-muted">
          F12 uses it to prove that a domain is yours, and gets free certificates for it. Your server does not have to
          be reachable from the internet for this.
        </p>
        <DNSProvider />
      </Step>
      <Step number={2} title="Order a certificate" done={certificate} open={provider && !certificate}>
        <OrderCertificate onOrdered={() => {}} />
      </Step>
      <Step number={3} title="Add a site" done={site} open={certificate && !site}>
        <Button asChild look="go">
          <Link href="/sites/new">Add site</Link>
        </Button>
      </Step>
    </Page>
  );
}

type StepProps = { number: number; title: string; done: boolean; open: boolean; children: ReactNode };

const Step = ({ number, title, done, open, children }: StepProps) => (
  <Card
    title={`${number}. ${title}`}
    action={done && <State state="healthy">Done</State>}
    className={open || done ? "" : "opacity-60"}
  >
    {open && children}
  </Card>
);
