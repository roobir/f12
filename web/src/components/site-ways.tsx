// The lines from one box of a site's picture to the next ones, with dots that move while there is traffic.
import { cn } from "@/lib/utils";
import { boxGap, boxHeight } from "./site-map";

const width = 44;

type Props = {
  /** One line for each box on the right, and whether requests take it. */
  to: boolean[];
  perSecond: number;
};

export function Ways({ to, perSecond }: Props) {
  const height = to.length * (boxHeight + boxGap) - boxGap;
  const middle = height / 2;
  const seconds = perSecond > 50 ? 0.6 : perSecond > 5 ? 1 : 1.8;
  return (
    <svg
      viewBox={`0 0 ${width} ${height}`}
      className="hidden flex-none @4xl:block"
      style={{ width, height }}
      aria-hidden="true"
    >
      {to.map((used, i) => {
        const y = i * (boxHeight + boxGap) + boxHeight / 2;
        const path = `M0 ${middle}C${width / 2} ${middle} ${width / 2} ${y} ${width} ${y}`;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: a line belongs to its place
          <g key={i}>
            <path
              d={path}
              fill="none"
              strokeWidth={1.5}
              strokeDasharray={used ? undefined : "4 5"}
              className={cn("opacity-60", used ? "stroke-traffic" : "stroke-control")}
            />
            {used && perSecond > 0 && (
              <circle r={3} className="fill-traffic motion-reduce:hidden">
                <animateMotion dur={`${seconds}s`} repeatCount="indefinite" path={path} />
              </circle>
            )}
          </g>
        );
      })}
    </svg>
  );
}
