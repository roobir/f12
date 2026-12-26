// The boxes of the traffic picture, and the ways between them with their moving dots.
import { dotsOf } from "@/lib/traffic-picture";
import { cn } from "@/lib/utils";

const speed = 150; // units of the picture per second
const apart = 20; // dots, at the most traffic
const muted = "fill-muted text-[12.5px]";

export type Look = "" | "on" | "idle" | "bad";
type BoxProps = { x: number; y: number; width: number; name: string; about: string; figure?: string; look?: Look };

export function Box({ x, y, width: w, name, about, figure, look = "" }: BoxProps) {
  const edge = look === "on" ? "stroke-traffic" : look === "bad" ? "stroke-stop" : "stroke-border";
  return (
    <g>
      <rect
        x={x}
        y={y - 28}
        width={w}
        height={56}
        rx={10}
        strokeWidth={1.5}
        strokeDasharray={look === "idle" ? "4 5" : undefined}
        className={cn("fill-card transition-colors duration-700", edge)}
      />
      <text x={x + 18} y={y - 3} className="font-medium">
        {short(name, (w - (figure ? 70 : 30)) / 8)}
      </text>
      <text x={x + 18} y={y + 16} className={look === "bad" ? "fill-stop text-[12.5px]" : muted}>
        {short(about, (w - 30) / 6.5)}
      </text>
      <text x={x + w - 18} y={y - 3} textAnchor="end">
        {figure}
      </text>
    </g>
  );
}

const short = (text: string, most: number): string =>
  text.length > most ? `${text.slice(0, Math.floor(most) - 1)}…` : text;

type WayProps = { from: [number, number]; to: [number, number]; on: boolean; rate?: number };

/** All dots always run, and a rate only shows or hides them, so that nothing jumps when it changes. */
export function Way({ from: [x1, y1], to: [x2, y2], on, rate = 0 }: WayProps) {
  const half = (x1 + x2) / 2;
  const path = `M${x1} ${y1}C${half} ${y1} ${half} ${y2} ${x2} ${y2}`;
  const length = Math.hypot(x2 - x1, y2 - y1);
  const seconds = length / speed;
  const slots = 2 ** Math.max(2, Math.round(Math.log2(length / apart))); // halves evenly
  const dots = dotsOf(slots, rate);
  return (
    <>
      <path
        d={path}
        fill="none"
        strokeWidth={1.5}
        strokeDasharray={on ? undefined : "4 5"}
        className={cn("opacity-50 transition-colors duration-700", on ? "stroke-traffic" : "stroke-control")}
      />
      <g className="motion-reduce:hidden">
        {Array.from({ length: slots }, (_, i) => i).map((i) => (
          <circle
            key={i}
            r={3}
            className={cn("fill-traffic transition-opacity duration-700", !dots.has(i) && "opacity-0")}
          >
            <animateMotion
              dur={`${seconds}s`}
              begin={`${(-seconds * i) / slots}s`}
              repeatCount="indefinite"
              path={path}
            />
          </circle>
        ))}
      </g>
    </>
  );
}
