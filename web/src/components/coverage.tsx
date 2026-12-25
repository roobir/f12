// Tells whether a certificate covers the hostnames being typed.
import { Link } from "wouter";
import { useCertificates } from "@/api/queries";
import { covers } from "@/lib/hosts";

/** Says whether visitors will get a valid certificate. */
export function Coverage({ host }: { host: string }) {
  const certificates = useCertificates().data ?? [];
  if (!host.includes(".")) return "The name visitors use.";
  const match = certificates.flatMap((c) =>
    c.names.filter((n) => covers(n, host)).map((name) => ({ name, status: c.status })),
  );
  const best = match.find((m) => m.status === "ready") ?? match[0];
  if (best?.status === "ready") {
    return (
      <>
        <span className="font-medium">Covered</span> by the certificate for <code>{best.name}</code>.
      </>
    );
  }
  if (best) return `The certificate for ${best.name} is being ordered.`;
  return (
    <>
      <span className="text-pending">No certificate covers this name yet.</span>{" "}
      <Link href={`/certificates?for=${encodeURIComponent(host)}`} className="link">
        Get one
      </Link>
    </>
  );
}
