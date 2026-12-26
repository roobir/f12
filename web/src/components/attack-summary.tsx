// What the attack filter did lately, for the dashboard.
import { Link } from "wouter";
import type { Stored } from "@/api/model";
import { useAttackCounts, useAttacks } from "@/api/queries";
import { headline } from "@/lib/attacks";
import { when } from "@/lib/utils";
import { Card, Loading, TableBody } from "./layout";
import { Outcome } from "./outcome";

const rows = 6;
const nameOf = (sites: Stored<"sites">[], id: string) => sites.find((s) => s.id === id)?.body.name ?? "Deleted site";

export function AttackSummary({ sites }: { sites: Stored<"sites">[] }) {
  const { data } = useAttackCounts();
  const all = (data ?? [])
    .map((c) => ({ ...c, total: c.blocked + c.learned }))
    .filter((c) => c.total > 0)
    .toSorted((a, b) => b.total - a.total)
    .slice(0, rows);
  const most = all[0]?.total ?? 1;
  return (
    <Card title="Attacks per site" action={<span className="text-muted">Last 24 hours</span>}>
      {data && all.length === 0 && <p className="text-muted">No attacks in the last 24 hours.</p>}
      <ul className="grid grid-cols-[minmax(0,1fr)] gap-x-10 gap-y-3.5 @3xl:grid-cols-2">
        {all.map((c) => (
          <li key={c.site} className="grid grid-cols-[1fr_auto] gap-x-3 gap-y-1.5">
            <Link href={`/sites/${c.site}`} className="truncate font-medium hover:underline">
              {nameOf(sites, c.site)}
            </Link>
            <span className="text-muted">
              {[c.blocked > 0 && `${c.blocked} blocked`, c.learned > 0 && `${c.learned} reported`]
                .filter(Boolean)
                .join(", ")}
            </span>
            <span className="col-span-2 flex h-1.5 gap-0.5 overflow-hidden rounded-full bg-input">
              {c.blocked > 0 && <span className="bg-stop" style={{ width: `${(100 * c.blocked) / most}%` }} />}
              {c.learned > 0 && <span className="bg-control" style={{ width: `${(100 * c.learned) / most}%` }} />}
            </span>
          </li>
        ))}
      </ul>
    </Card>
  );
}

export function RecentAttacks({ sites }: { sites: Stored<"sites">[] }) {
  const { data: events } = useAttacks({ site: "", outcome: "", before: 0 });
  const all = (
    <Link href="/attacks" className="link">
      All attacks
    </Link>
  );
  return (
    // The reason and the outcome give way where there is no room for them; "All attacks" has both.
    <Card
      title="Recent attacks"
      action={all}
      flush
      className="@max-3xl:[&_tr>:nth-child(6)]:hidden @max-2xl:[&_tr>:nth-child(2)]:hidden"
    >
      {!events && (
        <div className="px-5 pb-5">
          <Loading />
        </div>
      )}
      {events?.length === 0 && <p className="px-5 pb-5 text-muted">Nothing found in the last 30 days.</p>}
      {events && events.length > 0 && (
        <TableBody head={["Time", "Outcome", "Site", "Visitor", "Request", "Reason"]}>
          {events.slice(0, rows).map((e) => (
            <tr key={e.id}>
              <td className="whitespace-nowrap">{when(e.at / 1000)}</td>
              <td className="whitespace-nowrap">
                <Outcome blocked={e.blocked} />
              </td>
              <td>{nameOf(sites, e.site)}</td>
              <td>
                <code className="text-xs text-text/90">{e.client}</code>
              </td>
              <td className="max-w-72 truncate">
                <code className="text-xs text-text/90">
                  {e.method} {e.path}
                </code>
              </td>
              <td className="max-w-80 truncate text-muted">{headline(e)}</td>
            </tr>
          ))}
        </TableBody>
      )}
    </Card>
  );
}
