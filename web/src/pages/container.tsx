// What F12 needs on each host, now and over time.
import { useState } from "react";
import { type RangeName, ranges, useFigures, useMachines } from "@/api/figures";
import { BaseSystem } from "@/components/base-system";
import { Failure } from "@/components/form";
import { Machine } from "@/components/health-panel";
import { Card, Loading, Page } from "@/components/layout";
import { DiskParts, NetworkFigures, Processes } from "@/components/machine-parts";
import { MetricsAccess } from "@/components/metrics-access";
import { RangePicker } from "@/components/range-picker";
import { Select } from "@/components/ui/controls";
import { useAllowed } from "@/lib/roles";

const own = "local"; // the control host itself

export function Container() {
  const { data: machines, error } = useMachines();
  const [host, setHost] = useState(own);
  const [range, setRange] = useState<RangeName>("hour");
  const past = useFigures(range, { host });
  const admin = useAllowed("admin");
  if (!machines) return error ? <Failure error={error} /> : <Loading />;
  const now = machines.find((m) => m.host === host);
  const time = `last ${ranges.find(([name]) => name === range)?.[1].toLowerCase()}`;
  const options = [...new Set([...machines.map((m) => m.host), host])].map((h) => [h, h === own ? "This host" : h]);
  return (
    <Page
      title="Container"
      about="What F12 needs on this host, now and over time."
      action={
        <>
          {options.length > 1 && (
            <Select aria-label="Host" options={options as [string, string][]} value={host} onChange={setHost} />
          )}
          <RangePicker value={range} onChange={setRange} without="live" />
        </>
      }
    >
      {now ? (
        <>
          <Card>
            <Machine health={now} wide />
          </Card>
          <Processes now={now} past={past} time={time} />
          <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 @4xl:grid-cols-2">
            <NetworkFigures now={now} past={past} time={time} />
            <DiskParts now={now} />
          </div>
        </>
      ) : (
        <Card>
          <p className="text-muted">This host is away.</p>
        </Card>
      )}
      <BaseSystem />
      {admin && <MetricsAccess />}
    </Page>
  );
}
