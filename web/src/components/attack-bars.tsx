// How many attacks were blocked, as a bar for each step of the time shown.
import { useState } from "react";
import type { Series } from "@/api/figures";
import { niceTop } from "@/lib/chart";
import { moment } from "./chart-parts";
import { Card } from "./layout";

const height = 190;

export function AttackBars({ series, about }: { series: Series | undefined; about?: string }) {
  const [chosen, setChosen] = useState<number | null>(null);
  const { from, to, step, points } = series ?? { from: 0, to: 1, step: 1, points: [] };
  const top = niceTop(Math.max(1, ...points.map((p) => p.blocked ?? 0)));
  const all = points.reduce((sum, p) => sum + (p.blocked ?? 0), 0);
  const x = (at: number) => (1000 * (at - from)) / (to - from);
  const width = (1000 * step) / (to - from);
  const now = points.find((p) => p.at === chosen);
  return (
    <Card title="Attacks blocked" action={<span className="text-[13px] text-muted">{about}</span>}>
      <div className="grid grid-cols-[2.5rem_minmax(0,1fr)] gap-x-2 text-[12px] text-muted">
        <div className="flex flex-col justify-between text-right leading-none" aria-hidden="true">
          <span>{top}</span>
          <span>{top / 2}</span>
          <span>0</span>
        </div>
        <div className="relative" onPointerLeave={() => setChosen(null)}>
          <svg
            viewBox={`0 0 1000 ${height}`}
            preserveAspectRatio="none"
            className="block h-[190px] w-full"
            role="img"
            aria-label={`${all.toLocaleString("en")} attacks blocked in this time`}
          >
            {[0, height / 2, height].map((at) => (
              <path key={at} d={`M0 ${at}H1000`} stroke="var(--border)" vectorEffect="non-scaling-stroke" />
            ))}
            {points.map((p) => {
              const tall = (height * (p.blocked ?? 0)) / top;
              return (
                <g key={p.at} onPointerEnter={() => setChosen(p.at)}>
                  <rect x={x(p.at)} y={0} width={width} height={height} fill="transparent" />
                  <rect
                    x={x(p.at) + 1}
                    y={height - tall}
                    width={Math.max(1, width - 2)}
                    height={tall}
                    fill="var(--stop)"
                  />
                </g>
              );
            })}
          </svg>
          {now && series && (
            <p
              className="pointer-events-none absolute top-1 rounded-md border border-control bg-panel px-2.5 py-1.5 whitespace-nowrap text-text"
              style={x(now.at) > 600 ? { right: `${100 - x(now.at) / 10}%` } : { left: `${(x(now.at) + width) / 10}%` }}
            >
              <span className="text-muted">{moment(now.at, series)}</span> {now.blocked ?? 0} blocked
            </p>
          )}
        </div>
        <div className="col-start-2 mt-1.5 flex justify-between">
          <span>{series && moment(from, series)}</span>
          <span>{series ? "Now" : "Loading"}</span>
        </div>
      </div>
    </Card>
  );
}
