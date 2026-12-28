// What goes wrong right now, in the banner of the dashboard. Nothing is shown while all is well.
import { Link } from "wouter";
import type { FlowEvent } from "@/api/health";
import { useHealth } from "@/api/queries";
import { lasting, pageOf, shapeOf } from "@/lib/events";
import { State } from "./state";
import { Button } from "./ui/button";

const shown = 6;

export function Problems() {
  const problems = useHealth().data?.problems ?? [];
  if (problems.length === 0) return null;
  // The worst ones first; they are what brings somebody here.
  const sorted = problems.toSorted((a, b) => Number(b.severity === "critical") - Number(a.severity === "critical"));
  return (
    <section aria-label="Needs attention" className="mt-4 border-t border-stop/25 pt-1 sm:ml-12">
      <ul className="divide-y divide-stop/15">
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
    <li className="flex items-center justify-between gap-4 py-2">
      <span>
        <State state={problem.fading ? "draining" : shapeOf(problem)}>
          <strong className="font-semibold">{problem.message}</strong>{" "}
          <span className="text-muted">
            {problem.fading
              ? "It works again. F12 watches it for a moment."
              : `for ${lasting(Date.now() / 1000 - problem.startedAt)}`}
          </span>
        </State>
      </span>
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
