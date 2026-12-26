// What is in a certificate: the first of a chain in full, and those above it folded away.
import type { ReactNode } from "react";
import type { Detail } from "@/api/certificates";
import { saveText } from "@/lib/files";
import { count, daysUntil, when } from "@/lib/utils";
import { CopyButton } from "./copy-button";
import { Button } from "./ui/button";

export function CertificateFacts({ chain }: { chain: Detail[] }) {
  const [first, ...others] = chain;
  if (!first) return null;
  const file = `${(first.names[0] ?? first.subject).replace("*", "wildcard").replaceAll(/[^\w.-]+/g, "-")}.crt`;
  const text = chain.map((c) => c.pem).join("");
  return (
    <div className="grid gap-4">
      <Facts of={first} />
      {others.length > 0 && (
        <details className="rounded-md border">
          <summary className="cursor-pointer px-3 py-2">
            Chain: {count(others.length, "certificate")} above it, up to {others.at(-1)?.issuer}
          </summary>
          {others.map((c) => (
            <div key={c.sha256} className="border-t px-3 py-3">
              <p className="mb-2 font-medium">{c.subject}</p>
              <Facts of={c} />
            </div>
          ))}
        </details>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <CopyButton text={text} label={others.length > 0 ? "Copy certificate and chain" : "Copy certificate"} />
        <Button onClick={() => saveText(text, file)}>Download {file}</Button>
        <span className="text-[13px] text-muted">Public. The key is not part of it.</span>
      </div>
    </div>
  );
}

const Facts = ({ of: c }: { of: Detail }) => (
  <dl className="grid gap-x-4 gap-y-2 sm:grid-cols-[8.5rem_minmax(0,1fr)]">
    {c.names.length > 0 && (
      <Fact name="Names">
        <span className="font-mono text-[13px] break-all">{c.names.join(", ")}</span>
      </Fact>
    )}
    <Fact name="Signed by">{c.selfSigned ? "Itself (self-signed)" : c.issuer}</Fact>
    <Fact name="Valid">
      {when(c.notBefore)} until {when(c.notAfter)} ({left(daysUntil(c.notAfter))})
    </Fact>
    <Fact name="Key">{c.key}</Fact>
    <Fact name="Serial number">
      <Code>{c.serial}</Code>
    </Fact>
    <Fact name="SHA-256">
      <Code>{c.sha256}</Code>
    </Fact>
  </dl>
);

const left = (days: number): string => (days < 0 ? "expired" : `${count(days, "day")} left`);

const Fact = ({ name, children }: { name: string; children: ReactNode }) => (
  <>
    <dt className="text-muted">{name}</dt>
    <dd className="min-w-0 max-sm:mb-1">{children}</dd>
  </>
);

const Code = ({ children }: { children: string }) => (
  <code className="block text-[12px] leading-relaxed break-all">{children}</code>
);
