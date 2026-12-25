// What explains a chart: the names of its lines, and the figures under the pointer.
import { Fragment } from "react";
import type { Point } from "@/api/history";
import { cn } from "@/lib/utils";

export type Series = { name: string; tone: "traffic" | "stop"; of: (p: Point) => number };

export const Legend = ({ series }: { series: Series[] }) => (
  <span className="flex gap-4 text-[13px] text-muted">
    {series.map(({ name, tone }) => (
      <span key={name}>
        <i className={cn("mr-1.5 inline-block h-[3px] w-3 align-middle", tone === "stop" ? "bg-stop" : "bg-traffic")} />
        {name}
      </span>
    ))}
  </span>
);

type ReadingProps = { point: Point; left: number; series: Series[]; unit: string };

export function Reading({ point, left, series, unit }: ReadingProps) {
  return (
    <div className="pointer-events-none absolute inset-y-0 border-l border-control" style={{ left: `${left * 100}%` }}>
      <dl
        className={`absolute top-1 grid grid-cols-[auto_auto] gap-x-3 rounded-md border border-control bg-panel px-2.5 py-1.5 whitespace-nowrap text-text ${left > 0.7 ? "right-2" : "left-2"}`}
      >
        <dt className="col-span-2 text-muted">{new Date(point.at).toLocaleTimeString()}</dt>
        {series.map(({ name, of }) => (
          <Fragment key={name}>
            <dt>{name}</dt>
            <dd className="text-right">{of(point).toFixed(1) + unit}</dd>
          </Fragment>
        ))}
      </dl>
    </div>
  );
}
