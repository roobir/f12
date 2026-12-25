// The last minutes as a chart: requests per second with the errors in front of them, or the time to answer.
import { type PointerEvent, useId, useState } from "react";
import { type Point, shownMillis } from "@/api/history";
import { useLive } from "@/api/live";
import { area, line, niceTop, pieces } from "@/lib/chart";
import { cn } from "@/lib/utils";
import { Legend, Reading, type Series } from "./chart-parts";
import { Card } from "./layout";

const width = 1000; // of the drawing; it stretches with the panel
const height = 190;

type Props = {
  title: string;
  /** What is drawn; the first one as an area. */
  series: [Series, ...Series[]];
  unit?: string;
  points: Point[];
  className?: string;
};

export const TrafficChart = (props: Pick<Props, "points" | "className">) => (
  <LineChart
    {...props}
    title="Requests per second"
    series={[
      { name: "Requests", tone: "traffic", of: (p) => p.requests },
      { name: "Errors", tone: "stop", of: (p) => p.errors },
    ]}
  />
);

/** The line has gaps without requests, and while the proxy has no median yet, which takes it some seconds. */
export const ResponseChart = ({ points, className }: Pick<Props, "points" | "className">) => (
  <LineChart
    title="Response time in ms"
    unit=" ms"
    series={[{ name: "Response", tone: "traffic", of: (p) => p.millis }]}
    points={points.filter((p) => p.requests > 0 && p.millis > 0)}
    end={points.at(-1)?.at}
    span={shownMillis(points)}
    className={className}
  />
);

function LineChart({ title, series, unit = "", points, className, ...time }: Props & { end?: number; span?: number }) {
  const connected = useLive() !== null;
  const [pointer, setPointer] = useState<number | null>(null); // from 0 at the left edge to 1
  const fill = useId();
  const end = time.end ?? points.at(-1)?.at ?? 0;
  const span = time.span ?? shownMillis(points);
  const [main] = series;
  const top = niceTop(Math.max(1, ...points.map(main.of)));
  const x = (at: number) => width * (1 - (end - at) / span);
  const y = (value: number) => height * (1 - value / top);
  const parts = pieces(points);
  const chosen = pointer === null ? undefined : nearest(points, end - (1 - pointer) * span);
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
          {chosen && <Reading point={chosen} left={x(chosen.at) / width} series={series} unit={unit} />}
        </div>
        <div className="col-start-2 mt-1.5 flex justify-between">
          <span>{connected && ago(span)}</span>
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

function nearest(points: Point[], at: number): Point | undefined {
  const [first] = points;
  if (!first || at < first.at - 2_000) return undefined; // left of where the figures begin
  return points.reduce((best, p) => (Math.abs(p.at - at) < Math.abs(best.at - at) ? p : best), first);
}

function describe(points: Point[], series: Props["series"], unit: string): string {
  const now = points.at(-1);
  if (!now) return "No figures yet";
  const [main] = series;
  const each = series.map(({ name, of }) => `${name.toLowerCase()} ${of(now).toFixed(1)}${unit}`).join(", ");
  return `Now ${each}; at most ${Math.max(...points.map(main.of)).toFixed(1)}${unit} in the last minutes`;
}
