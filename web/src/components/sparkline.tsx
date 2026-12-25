// The requests of one site over the last minutes, as a line without a scale. Decoration: the figure is beside it.
import { useId } from "react";
import { type Point, shownMillis } from "@/api/history";
import { useLiveHistory } from "@/api/live";
import { area, line, pieces } from "@/lib/chart";
import { cn } from "@/lib/utils";

const width = 120;
const height = 24;

export function Sparkline({ site, className = "h-5" }: { site: string; className?: string }) {
  const fill = useId();
  const points = useLiveHistory();
  const end = points.at(-1)?.at ?? 0;
  const span = shownMillis(points);
  const top = Math.max(1, ...points.map((p) => p.sites[site]?.perSecond ?? 0));
  const place = (p: Point): [number, number] => [
    width * (1 - (end - p.at) / span),
    height * (1 - (p.sites[site]?.perSecond ?? 0) / top),
  ];
  return (
    <svg
      viewBox={`0 0 ${width} ${height}`}
      preserveAspectRatio="none"
      className={cn("block w-full overflow-visible", className)}
      aria-hidden="true"
    >
      <linearGradient id={fill} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stopColor="var(--traffic)" stopOpacity="0.35" />
        <stop offset="1" stopColor="var(--traffic)" stopOpacity="0" />
      </linearGradient>
      {pieces(points).map((part) => (
        <g key={part[0]?.at} fill="none">
          <path d={area(part, place, height)} fill={`url(#${fill})`} />
          <path d={line(part, place)} stroke="var(--traffic)" strokeWidth="1.5" vectorEffect="non-scaling-stroke" />
        </g>
      ))}
    </svg>
  );
}
