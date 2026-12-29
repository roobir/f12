// One event: a line that opens to show the rules that matched, and why.
import { useState } from "react";
import { Link } from "wouter";
import type { Stored } from "@/api/model";
import type { Attack, AttackRule } from "@/api/types";
import { canAllow, describeTarget, headline, isAllowed, isEndpoint } from "@/lib/attacks";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";
import { AllowDialog } from "./allow-dialog";
import { Outcome } from "./outcome";
import { Button } from "./ui/button";

type Props = { event: Attack; site?: Stored<"sites">; open?: boolean };

export function AttackRow({ event: e, site, open }: Props) {
  const [allowing, setAllowing] = useState<AttackRule | null>(null);
  const operator = useAllowed("operator");
  return (
    <li className="border-t first:border-t-0">
      <details open={open}>
        <summary className="grid cursor-pointer items-center gap-x-4 gap-y-1 px-3 py-2.5 hover:bg-panel/50 md:grid-cols-[11.5rem_9rem_minmax(0,1fr)_minmax(0,1fr)]">
          <span className="text-muted">{when(e.at / 1000)}</span>
          <span>
            <Outcome blocked={e.blocked} />
          </span>
          <code className="truncate">
            {e.method} {e.host}
            {e.path}
          </code>
          <span className="truncate">{headline(e)}</span>
        </summary>
        <div className="grid gap-3 border-t bg-panel/40 px-3 py-3">
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 [&_dt]:text-muted">
            <dt>Visitor</dt>
            <dd>
              <code>{e.client}</code>
            </dd>
            <dt>Support ID</dt>
            <dd>
              <code className="break-all">{e.request}</code>
            </dd>
            {e.node && (
              <>
                <dt>Seen by host</dt>
                <dd>{e.node}</dd>
              </>
            )}
            {e.score > 0 && (
              <>
                <dt>Score</dt>
                <dd>{e.score}</dd>
              </>
            )}
          </dl>
          <ul className="rounded-md border bg-card">
            {e.rules.map((rule, i) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: a rule can match twice, and the list never changes
              <li key={i} className="flex items-start justify-between gap-3 border-t px-3 py-2 first:border-t-0">
                <div className="min-w-0">
                  <p>
                    <code className="text-muted">{rule.id}</code> {rule.message}
                  </p>
                  {rule.value && (
                    <p className="text-[13px] break-words text-muted">
                      {rule.target && `In the ${describeTarget(rule.target)}: `}
                      <code className="break-all text-text">{rule.value}</code>
                    </p>
                  )}
                </div>
                {isEndpoint(rule.id) && site?.body.waf.endpointsId ? (
                  <Link href={`/endpoints/${site.body.waf.endpointsId}`} className="link whitespace-nowrap">
                    Open the list
                  </Link>
                ) : site && isAllowed(site.body, e, rule) ? (
                  <span className="whitespace-nowrap text-muted">Has an exception</span>
                ) : (
                  operator && site && canAllow(rule) && <Button onClick={() => setAllowing(rule)}>Allow this</Button>
                )}
              </li>
            ))}
          </ul>
        </div>
      </details>
      {allowing && site && <AllowDialog event={e} rule={allowing} site={site} onClose={() => setAllowing(null)} />}
    </li>
  );
}
