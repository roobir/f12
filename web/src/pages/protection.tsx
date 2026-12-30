// The layers that a request passes, what each is for, and which of them each site has.
import { Link } from "wouter";
import { type Draft, useAttackCounts, useDraft } from "@/api/queries";
import { Failure } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { ShieldRow } from "@/components/shield-row";
import { State } from "@/components/state";
import { Button } from "@/components/ui/button";
import { layersOf } from "@/lib/protection-layers";
import { useAllowed } from "@/lib/roles";
import { cn } from "@/lib/utils";

export function Protection() {
  const { data: draft, error } = useDraft();
  const counts = useAttackCounts().data;
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  const sites = draft.sites.toSorted((a, b) => a.body.name.localeCompare(b.body.name));
  const head = ["Site", "CrowdSec", "Attack filter", "Patches", "App", "Endpoints", "Sign-in", "Next step", ""];
  return (
    <Page
      title="Protection"
      about="A request passes these layers from top to bottom. Each one answers another question."
    >
      <Layers draft={draft} />
      {sites.length > 0 && (
        <Card
          title="Your sites"
          flush
          action={<span className="text-[13px] text-muted">What protects each one, and what would help next</span>}
        >
          <div className="overflow-x-auto">
            <table className="w-full text-left">
              <thead className="bg-panel/50">
                <tr>
                  {head.map((name) => (
                    <th key={name} className="label px-4 py-3 font-medium whitespace-nowrap">
                      {name}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="[&_td]:border-t [&_td]:px-4 [&_td]:py-2.5">
                {sites.map((s) => (
                  <ShieldRow key={s.id} site={s.body} draft={draft} counts={counts?.find((c) => c.site === s.id)} />
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}
    </Page>
  );
}

function Layers({ draft }: { draft: Draft }) {
  const auditor = useAllowed("auditor");
  return (
    <ol className="frame overflow-hidden">
      {layersOf(draft).map((l) => (
        <li
          key={l.name}
          className={cn(
            "grid grid-cols-[2.25rem_minmax(0,1fr)] items-center gap-x-4 gap-y-1.5 border-t px-5 py-3.5 first:border-t-0 @4xl:grid-cols-[2.25rem_minmax(0,1.2fr)_minmax(0,1.6fr)_minmax(0,1fr)_7rem] [&>:nth-child(n+3)]:col-start-2 @4xl:[&>:nth-child(n+3)]:col-start-auto",
            !l.step && "bg-input/45",
          )}
        >
          <span
            className={cn(
              "grid size-7 place-items-center rounded-full text-[13px] font-semibold",
              l.step && "border-[1.5px] border-traffic",
            )}
          >
            {l.step}
          </span>
          <div className={cn(!l.step && "@4xl:pl-5")}>
            <h2 className="font-semibold">{l.name}</h2>
            <p className="text-[13px] text-muted">{l.asks}</p>
          </div>
          <p>{l.about}</p>
          <p>
            <State state={l.on ? "healthy" : "unknown"}>{l.state}</State>
          </p>
          {(l.href !== "/attacks" || auditor) && (
            <Button asChild className="justify-self-start @4xl:justify-self-end">
              <Link href={l.href} aria-label={`Open ${l.name}`}>
                {l.href === "/attacks" ? "See attacks" : "Open"}
              </Link>
            </Button>
          )}
        </li>
      ))}
    </ol>
  );
}
