// What the attack filter found: how each site is doing, and every event with its reasons.
import { useState } from "react";
import { Link } from "wouter";
import type { Site, Stored } from "@/api/model";
import { useAttackCounts, useAttacks, useDraft } from "@/api/queries";
import type { AttackCount } from "@/api/types";
import { AttackRow } from "@/components/attack-row";
import { FilterRules } from "@/components/filter-rules";
import { Failure } from "@/components/form";
import { Card, Empty, Loading, Page, Table } from "@/components/layout";
import { State, type StateName } from "@/components/state";
import { SupportSearch } from "@/components/support-search";
import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/controls";
import { count } from "@/lib/utils";

const pageSize = 100; // as in internal/api/attacks.go
const outcomes = [
  ["", "All outcomes"],
  ["true", "Blocked"],
  ["false", "Only reported"],
  ["trial", "Only by rules on trial"],
] as const;

const everything = { site: "", outcome: "", before: 0 };

export function Attacks() {
  const { data: draft, error } = useDraft();
  const [filter, setFilter] = useState(everything);
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  const sites = draft.sites
    .filter((s) => s.body.kind === "http")
    .toSorted((a, b) => a.body.name.localeCompare(b.body.name));
  return (
    <Page title="Attacks">
      {sites.length > 0 && <Protection sites={sites} />}
      <SupportSearch sites={draft.sites} />
      <FilterRules onShowTrial={() => setFilter({ ...everything, outcome: "trial" })} />
      <Events sites={sites} filter={filter} setFilter={setFilter} />
    </Page>
  );
}

const modes: Record<Site["waf"]["mode"], [StateName, string]> = {
  block: ["healthy", "Blocking"],
  learn: ["unknown", "Learning"],
  "": ["unknown", "Off"],
};

/** Every site with its filter, so that a site that was left learning or off is easy to spot. */
function Protection({ sites }: { sites: Stored<"sites">[] }) {
  const counts = useAttackCounts().data ?? [];
  return (
    <Table head={["Site", "Attack filter", "Last 24 hours", "Learning report"]}>
      {sites.map(({ id, body }) => {
        const [state, word] = modes[body.waf.mode];
        return (
          <tr key={id}>
            <td>
              <Link href={`/sites/${id}`} className="font-medium hover:underline">
                {body.name}
              </Link>
            </td>
            <td>
              <State state={state}>{word}</State>
            </td>
            <td>{summary(counts.find((c) => c.site === id))}</td>
            <td>
              {body.waf.mode === "learn" && (
                <Link href={`/attacks/${id}`} className="link">
                  Review and start blocking
                </Link>
              )}
            </td>
          </tr>
        );
      })}
    </Table>
  );
}

function summary(c: AttackCount | undefined) {
  if (!c) return <span className="text-muted">Nothing found</span>;
  const parts = [
    c.blocked > 0 && `${c.blocked} blocked`,
    c.learned > 0 && `${c.learned} would have been blocked`,
    c.dropped > 0 && `${count(c.dropped, "more event")} not recorded`,
  ];
  return parts.filter(Boolean).join(", ");
}

type EventsProps = {
  sites: Stored<"sites">[];
  filter: typeof everything;
  setFilter: (filter: typeof everything) => void;
};

function Events({ sites, filter, setFilter }: EventsProps) {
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
