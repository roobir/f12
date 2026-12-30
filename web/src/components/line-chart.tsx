// Figures as lines over a time, the first one as an area. The live ones move, those from the past have a fixed frame.
import { type PointerEvent, useId, useState } from "react";
import { type Point, shownMillis } from "@/api/history";
import { useLive } from "@/api/live";
import { area, line, niceTop, pieces } from "@/lib/chart";
import { cn } from "@/lib/utils";
import { Legend, moment, Reading, type Series } from "./chart-parts";
import { Card } from "./layout";

const width = 1000; // of the drawing; it stretches with the panel
const height = 190;

export type LineProps = {
  title: string;
  /** What is drawn; the first one as an area. */
  series: [Series, ...Series[]];
  unit?: string;
  points: Point[];
  className?: string;
  /** Without it, the chart shows the live figures that there are. */
  time?: Time;
};
/** A part of the past, in milliseconds. */
export type Time = { from: number; to: number; step: number };

export function LineChart({
  title,
  series,
  unit = "",
  points,
  className,
  time,
  ...live
}: LineProps & { end?: number; span?: number }) {
  const connected = useLive() !== null || time !== undefined;
  const [pointer, setPointer] = useState<number | null>(null); // from 0 at the left edge to 1
  const fill = useId();
  const end = time?.to ?? live.end ?? points.at(-1)?.at ?? 0;
  const span = (time && time.to - time.from) ?? live.span ?? shownMillis(points);
  const [main] = series;
  const top = niceTop(Math.max(1, ...points.map(main.of)));
  const x = (at: number) => width * (1 - (end - at) / span);
  const y = (value: number) => height * (1 - value / top);
  const parts = pieces(points, time && time.step * 1.5);
  const chosen = pointer === null ? undefined : nearest(points, end - (1 - pointer) * span, time?.step);
  const move = (e: PointerEvent) => {
    const box = e.currentTarget.getBoundingClientRect();
    setPointer((e.clientX - box.left) / box.width);
  };
  return (
    <Card
      title={title}
      action={series.length > 1 && <Legend series={series} />}
      className={cn("flex flex-col", className)}
    >
      <div className="grid flex-1 grid-cols-[2.5rem_minmax(0,1fr)] grid-rows-[minmax(190px,1fr)_auto] gap-x-2 text-[12px] text-muted">
        <div className="flex flex-col justify-between text-right leading-none" aria-hidden="true">
          <span>{top}</span>
          <span>{top / 2}</span>
          <span>0</span>
        </div>
        <div className="relative" onPointerMove={move} onPointerLeave={() => setPointer(null)}>
          <svg
            viewBox={`0 0 ${width} ${height}`}
            preserveAspectRatio="none"
            className="absolute inset-0 block size-full"
            role="img"
            aria-label={describe(points, series, unit)}
          >
            <linearGradient id={fill} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" stopColor="var(--traffic)" stopOpacity="0.28" />
              <stop offset="1" stopColor="var(--traffic)" stopOpacity="0" />
            </linearGradient>
            <g stroke="var(--control)" strokeOpacity="0.4" vectorEffect="non-scaling-stroke">
              {[0, height / 4, height / 2, (3 * height) / 4, height].map((at) => (
                <path key={at} d={`M0 ${at}H${width}`} strokeDasharray="3 3" vectorEffect="non-scaling-stroke" />
              ))}
            </g>
            {parts.map((part) => (
              <g key={part[0]?.at} fill="none" strokeWidth="2">
                <path d={area(part, (p) => [x(p.at), y(main.of(p))], height)} fill={`url(#${fill})`} />
                {series.map(({ name, tone, of }) => (
                  <path
                    key={name}
                    d={line(part, (p) => [x(p.at), y(of(p))])}
                    stroke={`var(--${tone})`}
                    vectorEffect="non-scaling-stroke"
                  />
                ))}
              </g>
            ))}
          </svg>
          {chosen && <Reading point={chosen} left={x(chosen.at) / width} series={series} unit={unit} time={time} />}
        </div>
        <div className="col-start-2 mt-1.5 flex justify-between">
          <span>{time ? moment(time.from, time) : connected && ago(span)}</span>
          {time && <span>{moment((time.from + time.to) / 2, time)}</span>}
          <span className={connected ? undefined : "text-pending"}>{connected ? "Now" : lastNews(end)}</span>
        </div>
      </div>
    </Card>
  );
}

const ago = (millis: number): string =>
  millis < 120_000 ? "A minute ago" : `${Math.round(millis / 60_000)} minutes ago`;

/** Old figures must not look current. */
const lastNews = (at: number): string =>
  at === 0 ? "Waiting for figures" : `No news since ${new Date(at).toLocaleTimeString()}`;

function nearest(points: Point[], at: number, step = 2_000): Point | undefined {
  const [first] = points;
  if (!first || at < first.at - step) return undefined; // left of where the figures begin
  return points.reduce((best, p) => (Math.abs(p.at - at) < Math.abs(best.at - at) ? p : best), first);
}

function describe(points: Point[], series: LineProps["series"], unit: string): string {
  const now = points.at(-1);
  if (!now) return "No figures yet";
  const [main] = series;
  const each = series.map(({ name, of }) => `${name.toLowerCase()} ${of(now).toFixed(1)}${unit}`).join(", ");
  return `Now ${each}; at most ${Math.max(...points.map(main.of)).toFixed(1)}${unit}`;
}
