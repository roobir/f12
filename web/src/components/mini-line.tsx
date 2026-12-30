// A figure over time as a small line with its own scale. Decoration: the figure itself is beside it.
import { useId } from "react";
import type { Series } from "@/api/figures";

const width = 150;
const height = 28;

export function MiniLine({ series, name }: { series: Series | undefined; name: string }) {
  const fill = useId();
  const points = series?.points ?? [];
  const top = Math.max(...points.map((p) => p[name] ?? 0), 0) * 1.15;
  if (!series || points.length < 2 || top === 0) return <div className="h-7 w-[150px]" />;
  const place = points.map((p) => {
    const x = (width * (p.at - series.from)) / (series.to - series.from);
    return `${x.toFixed(1)} ${(height - ((height - 2) * (p[name] ?? 0)) / top).toFixed(1)}`;
  });
  const [first] = place;
  const line = `M${place.join("L")}`;
  return (
    <svg viewBox={`0 0 ${width} ${height}`} className="block h-7 w-[150px]" aria-hidden="true">
      <linearGradient id={fill} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stopColor="var(--traffic)" stopOpacity="0.3" />
        <stop offset="1" stopColor="var(--traffic)" stopOpacity="0" />
      </linearGradient>
      <path d={`${line}V${height}H${first?.split(" ")[0]}Z`} fill={`url(#${fill})`} />
      <path d={line} fill="none" stroke="var(--traffic)" strokeWidth="1.6" strokeLinejoin="round" />
    </svg>
  );
}
