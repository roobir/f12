// What the attack filter found on one site: how much, which rules, and the last requests with their exceptions.
import { Link } from "wouter";
import { useTopRules } from "@/api/exam";
import { useListedCounts } from "@/api/listed";
import type { Stored } from "@/api/model";
import { useAttackCounts, useAttacks } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { cn } from "@/lib/utils";
import { AttackRow } from "./attack-row";
import { FilterTest } from "./filter-test";
import { Failure } from "./form";
import { Card } from "./layout";

const shown = 10;

type Props = {
  site: Stored<"sites">;
  /** The form around this has changes that are not saved. An exception would be stored under them. */
  unsaved?: boolean;
};

export function SiteAttacks({ site, unsaved = false }: Props) {
  // Requests hold addresses of visitors, so readers do not see them.
  return useAllowed("auditor") ? <Found site={site} unsaved={unsaved} /> : null;
}

function Found({ site, unsaved }: { site: Stored<"sites">; unsaved: boolean }) {
  const counts = useAttackCounts().data?.find((c) => c.site === site.id);
  const { data: events, error } = useAttacks({ site: site.id, outcome: "", before: 0 });
  const listed = useListedCounts().data?.sites.find((c) => c.site === site.id);
  const rules = useTopRules(site.id).data ?? [];
  const last = events?.slice(0, shown) ?? [];
  const actions = (
    <>
      <FilterTest site={site.id} />
      <span className="self-center">
        <Link href={`/attacks?site=${site.id}#events`} className="link">
          All attacks of this site
        </Link>
      </span>
      {listed && (
        <span className="self-center">
          <Link href={`/crowdsec?site=${site.id}#visitors`} className="link">
            Kept out by CrowdSec
          </Link>
        </span>
      )}
    </>
  );
  return (
    <div id="attacks" className="scroll-mt-4 @[120rem]:col-span-full">
      <Card title="Attacks" action={actions}>
        {error && <Failure error={error} />}
        <div className="grid gap-x-8 gap-y-4 @3xl:grid-cols-[auto_minmax(0,1fr)]">
          <dl className="flex gap-8">
            <Figure name="Blocked, 24 hours" bad={(counts?.blocked ?? 0) > 0}>
              {counts?.blocked ?? 0}
            </Figure>
            <Figure name="Reported, 24 hours">{counts?.learned ?? 0}</Figure>
            {listed && (
              <Figure name={listed.blocked > 0 ? "Blocked by CrowdSec" : "Listed by CrowdSec"}>
                {listed.blocked || listed.watched}
              </Figure>
            )}
          </dl>
          {rules.length > 0 && (
            <div>
              <p className="label mb-1">Rules that found the most, 24 hours</p>
              <ul className="grid gap-1">
                {rules.map((r) => (
                  <li key={r.id} className="flex gap-3">
                    <span className="w-10 flex-none text-right font-medium">{r.requests}</span>
                    <span className="min-w-0 truncate">
                      <code className="text-muted">{r.id}</code> {r.message}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
        {events?.length === 0 && <p className="mt-3 text-muted">Nothing found in the last 30 days.</p>}
        {last.length > 0 && (
          <>
            <h3 className="mt-5 mb-2 font-medium">Last requests</h3>
            {unsaved && (
              <p className="mb-2 text-[13px] text-muted">Save your changes first to add an exception here.</p>
            )}
            <ul className="rounded-md border">
              {last.map((e) => (
                <AttackRow key={e.id} event={e} site={unsaved ? undefined : site} />
              ))}
            </ul>
          </>
        )}
      </Card>
    </div>
  );
}

const Figure = ({ name, bad, children }: { name: string; bad?: boolean; children: number }) => (
  <div>
    <dt className="label whitespace-nowrap">{name}</dt>
    <dd className={cn("text-xl font-medium", bad && "text-stop")}>{children.toLocaleString("en")}</dd>
  </div>
);
