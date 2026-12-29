// The sites that still learn, those with something to review first. All others are folded away with their filter, so that a
// site that was left without one is still easy to find.
import { useState } from "react";
import { Link } from "wouter";
import type { Site, Stored } from "@/api/model";
import { useAttackCounts } from "@/api/queries";
import type { AttackCount } from "@/api/types";
import { count } from "@/lib/utils";
import { Card, TableBody } from "./layout";
import { State, type StateName } from "./state";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Row = { site: Stored<"sites">; counts?: AttackCount };
const step = 10;

const modes: Record<Site["waf"]["mode"], [StateName, string]> = {
  block: ["healthy", "Blocking"],
  learn: ["unknown", "Learning"],
  patches: ["unknown", "Only virtual patches"],
  "": ["unknown", "Off"],
};

export function LearningList({ sites }: { sites: Stored<"sites">[] }) {
  const counts = useAttackCounts().data ?? [];
  const [words, setWords] = useState("");
  const [limit, setLimit] = useState(step);
  const rows: Row[] = sites
    .filter((s) => s.body.name.toLowerCase().includes(words.trim().toLowerCase()))
    .map((site) => ({ site, counts: counts.find((c) => c.site === site.id) }))
    .toSorted((a, b) => (b.counts?.learned ?? 0) - (a.counts?.learned ?? 0));
  const learning = rows.filter((r) => r.site.body.waf.mode === "learn");
  const others = rows.filter((r) => r.site.body.waf.mode !== "learn");
  const search = sites.length > step && (
    <Input
      type="search"
      aria-label="Search sites"
      placeholder="Search by name"
      value={words}
      onChange={(e) => setWords(e.target.value)}
    />
  );
  return (
    <Card title="Learning reports" action={search} flush>
      {learning.length > 0 ? (
        <List rows={learning.slice(0, limit)} />
      ) : (
        <p className="px-5 py-4 text-muted">
          {words ? "No site with this name is learning." : "No site is learning. A new site learns before it blocks."}
        </p>
      )}
      {learning.length > limit && (
        <div className="border-t px-4 py-3">
          <Button onClick={() => setLimit(limit + step)}>Show {Math.min(step, learning.length - limit)} more</Button>
        </div>
      )}
      {others.length > 0 && (
        <details className="border-t" open={words !== "" && learning.length === 0}>
          <summary className="cursor-pointer px-5 py-3 text-muted">{summaryOf(others)}</summary>
          <List rows={others} />
        </details>
      )}
    </Card>
  );
}

function summaryOf(rows: Row[]): string {
  const off = rows.filter((r) => r.site.body.waf.mode === "").length;
  const patched = rows.filter((r) => r.site.body.waf.mode === "patches").length;
  const blocking = rows.length - off - patched;
  return [
    blocking > 0 && `${count(blocking, "site")} blocking`,
    patched > 0 && `${count(patched, "site")} with only virtual patches`,
    off > 0 && `${count(off, "site")} without the attack filter`,
  ]
    .filter(Boolean)
    .join(", ");
}

const List = ({ rows }: { rows: Row[] }) => (
  <TableBody head={["Site", "Attack filter", "Last 24 hours", "Learning report"]}>
    {rows.map(({ site: { id, body }, counts }) => {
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
          <td>{found(counts)}</td>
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
  </TableBody>
);

function found(c: AttackCount | undefined) {
  if (!c) return <span className="text-muted">Nothing found</span>;
  const parts = [
    c.blocked > 0 && `${c.blocked} blocked`,
    c.learned > 0 && `${c.learned} would have been blocked`,
    c.dropped > 0 && `${count(c.dropped, "more event")} not recorded`,
  ];
  return parts.filter(Boolean).join(", ");
}
