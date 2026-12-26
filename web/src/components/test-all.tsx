// Tests the filter of every site, one after the other, and compares them in one table.
import { useState } from "react";
import { type ExamResult, examine } from "@/api/exam";
import type { Stored } from "@/api/model";
import { useAction } from "@/api/queries";
import { letThrough, totalOf } from "@/lib/exam";
import { FilterTest } from "./filter-test";
import { Failure } from "./form";
import { Card, TableBody } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";

type Done = { site: Stored<"sites">; result: ExamResult };

export function TestAll({ sites }: { sites: Stored<"sites">[] }) {
  const filtered = sites.filter((s) => s.body.enabled && s.body.waf.mode !== "");
  const [done, setDone] = useState<Done[]>([]);
  const run = useAction(async () => {
    const results: Done[] = [];
    for (const site of filtered) {
      results.push({ site, result: await examine(site.id, true) });
      setDone([...results]);
    }
  });
  const start = () => {
    setDone([]);
    run.mutate();
  };
  if (filtered.length === 0) return null;
  const button = (
    <Button onClick={start} disabled={run.isPending}>
      {run.isPending ? `Testing ${done.length + 1} of ${filtered.length}...` : "Test all sites"}
    </Button>
  );
  return (
    <Card title="Test the filter" action={button} flush>
      {done.length === 0 && (
        <p className="px-5 py-4 text-muted">
          F12 sends known attacks and ordinary requests through the filter of each site, with its level and exceptions.
          The apps get none of them, and they do not count as attacks.
        </p>
      )}
      <Failure error={run.error} />
      {done.length > 0 && (
        <TableBody
          head={["Site", "Mode", "Attacks stopped", "Let through by exceptions", "Ordinary stopped", "Details"]}
        >
          {done.map(({ site, result }) => {
            const all = totalOf(result);
            const lost = letThrough(result).length;
            return (
              <tr key={site.id}>
                <td className="font-medium">{site.body.name}</td>
                <td>
                  <State state={result.mode === "block" ? "healthy" : "unknown"}>
                    {result.mode === "block" ? "Blocking" : "Learning"}
                  </State>
                </td>
                <td>
                  {all.stopped} of {all.attacks}
                </td>
                <td>{lost || <span className="text-muted">None</span>}</td>
                <td>
                  {all.mistaken} of {all.ordinary}
                </td>
                <td>
                  <FilterTest site={site.id} label="Open" look="quiet" />
                </td>
              </tr>
            );
          })}
        </TableBody>
      )}
    </Card>
  );
}
