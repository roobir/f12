// Every request that looked like an attack, newest first, by site and outcome.
import { Link } from "wouter";
import { useListedCounts } from "@/api/listed";
import type { Stored } from "@/api/model";
import { useAttacks } from "@/api/queries";
import { count } from "@/lib/utils";
import { AttackRow } from "./attack-row";
import { Failure } from "./form";
import { Card, Empty, Loading } from "./layout";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

const pageSize = 100; // as in internal/api/attacks.go
const outcomes = [
  ["", "All outcomes"],
  ["true", "Blocked"],
  ["false", "Only reported"],
  ["trial", "Only by rules on trial"],
] as const;

export type AttackFilter = { site: string; outcome: string; before: number };
export const everything: AttackFilter = { site: "", outcome: "", before: 0 };

type Props = { sites: Stored<"sites">[]; filter: AttackFilter; setFilter: (filter: AttackFilter) => void };

export function AttackEvents({ sites, filter, setFilter }: Props) {
  const { data: events, error } = useAttacks(filter);
  const last = events?.at(-1);
  const names = [["", "All sites"] as const, ...sites.map((s) => [s.id, s.body.name] as const)];
  const filters = (
    <>
      <Select
        aria-label="Site"
        options={names}
        value={filter.site}
        onChange={(site) => setFilter({ ...filter, site, before: 0 })}
      />
      <Select
        aria-label="Outcome"
        options={outcomes}
        value={filter.outcome}
        onChange={(outcome) => setFilter({ ...filter, outcome, before: 0 })}
      />
    </>
  );
  return (
    <Card title="Events" action={filters}>
      <KeptOutBefore site={filter.site} />
      {error && <Failure error={error} />}
      {!events && !error && <Loading />}
      {events?.length === 0 && (
        <Empty title="Nothing found">
          Requests that look like an attack are listed here, with the rules that matched. F12 keeps them for 30 days.
        </Empty>
      )}
      {events && events.length > 0 && (
        <ul className="rounded-md border">
          {events.map((e) => (
            <AttackRow key={e.id} event={e} site={sites.find((s) => s.id === e.site)} />
          ))}
        </ul>
      )}
      <div className="mt-4 flex gap-2 empty:hidden">
        {filter.before > 0 && <Button onClick={() => setFilter({ ...filter, before: 0 })}>Newest</Button>}
        {last && events?.length === pageSize && (
          <Button onClick={() => setFilter({ ...filter, before: last.id })}>Older</Button>
        )}
      </div>
    </Card>
  );
}

/** The attack filter never sees whom CrowdSec keeps out, so this list would look too quiet. */
function KeptOutBefore({ site }: { site: string }) {
  const sites = useListedCounts().data?.sites.filter((c) => !site || c.site === site) ?? [];
  const blocked = sites.reduce((sum, c) => sum + c.blocked, 0);
  if (blocked === 0) return null;
  return (
    <p className="mb-4 text-muted">
      CrowdSec stopped {count(blocked, "more request")} in the last 24 hours before the attack filter saw{" "}
      {blocked === 1 ? "it" : "them"}.{" "}
      <Link href={`/crowdsec${site ? `?site=${site}` : ""}#visitors`} className="link">
        See who
      </Link>
    </p>
  );
}
