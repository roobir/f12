// The charts of all sites or of one, for the time that somebody chooses.
import { type ReactNode, useState } from "react";
import { pointsOf, type RangeName, useFigures } from "@/api/figures";
import { ofSite } from "@/api/history";
import { useLiveHistory } from "@/api/live";
import { AttackBars } from "./attack-bars";
import { RangePicker } from "./range-picker";
import { ResponseChart, TrafficChart } from "./traffic-chart";

type Props = {
  site?: string;
  /** What stands beside the first chart; without it, the first two charts share a row. */
  beside?: ReactNode;
};

export function TrafficOverTime({ site, beside }: Props) {
  const [range, setRange] = useState<RangeName>("live");
  const now = useLiveHistory();
  const of = site ? { site } : {};
  const past = useFigures(range, of);
  const lastHour = useFigures("hour", of, range === "live"); // attacks are too rare for five minutes
  const live = range === "live";
  const points = live ? (site ? ofSite(now, site) : now) : pointsOf(past);
  const time = live ? undefined : (past ?? { from: Date.now() - 1, to: Date.now(), step: 1 });
  const requests = <TrafficChart points={points} time={time} />;
  const response = <ResponseChart points={points} time={time} />;
  const attacks = (
    <AttackBars series={live ? lastHour : past} about={live ? "In the last hour" : site ? undefined : "All sites"} />
  );
  return (
    <section aria-label="Traffic" className="grid grid-cols-[minmax(0,1fr)] gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-[15px] font-semibold">Traffic</h2>
        <RangePicker value={range} onChange={setRange} />
      </div>
      {beside ? (
        <>
          <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @4xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
            {requests}
            {beside}
          </div>
          <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @4xl:grid-cols-2">
            {response}
            {attacks}
          </div>
        </>
      ) : (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @4xl:grid-cols-3">
          {requests}
          {response}
          {attacks}
        </div>
      )}
    </section>
  );
}
