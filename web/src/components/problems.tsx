// What goes wrong right now, on the dashboard, as filled blocks. Nothing is shown while all is well.
import { Link } from "wouter";
import type { FlowEvent } from "@/api/health";
import { useHealth } from "@/api/queries";
import { lasting, pageOf, shapeOf } from "@/lib/events";
import { cn } from "@/lib/utils";
import { State } from "./state";
import { Button } from "./ui/button";

const shown = 6;

export function Problems() {
  const problems = useHealth().data?.problems ?? [];
  if (problems.length === 0) return null;
  // The worst ones first; they are what brings somebody here.
  const sorted = problems.toSorted((a, b) => Number(b.severity === "critical") - Number(a.severity === "critical"));
  return (
    <section aria-label="Needs attention">
      <ul className="grid gap-2.5 @5xl:grid-cols-2 @[110rem]:grid-cols-3 @[150rem]:grid-cols-4">
        {sorted.slice(0, shown).map((p) => (
          <Problem key={`${p.code} ${p.object}`} problem={p} />
        ))}
      </ul>
      {problems.length > shown && (
        <p className="mt-2">
          <Link href="/events?show=open" className="link">
            All {problems.length} problems
          </Link>
        </p>
      )}
    </section>
  );
}

function Problem({ problem }: { problem: FlowEvent }) {
  const page = pageOf(problem);
  return (
    <li
      className={cn(
        "flex items-center justify-between gap-4 rounded-md px-4 py-3.5",
        problem.severity === "critical" ? "alarm" : "caution",
      )}
    >
      <div>
        <strong className="text-base font-semibold">
          <State state={shapeOf(problem)}>{problem.message}</State>
        </strong>
        <p className="pl-5">for {lasting(Date.now() / 1000 - problem.startedAt)}</p>
      </div>
      {page && (
        <Button asChild>
          <Link href={page} aria-label={`Open: ${problem.message}`}>
            Open
          </Link>
        </Button>
      )}
    </li>
  );
}
