// Geometry of the traffic chart.
import type { Point } from "@/api/history";

const usualGap = 12_000; // milliseconds without a sample, which comes every 5 seconds or more often: the line must break

/** Splits the points where samples are missing, so that no line is drawn over an outage. */
export function pieces(points: Point[], gap = usualGap): Point[][] {
  const out: Point[][] = [];
  let last = Number.NEGATIVE_INFINITY;
  for (const point of points) {
    if (point.at - last > gap) out.push([]);
    out.at(-1)?.push(point);
    last = point.at;
  }
  return out;
}

type Place = (point: Point) => [x: number, y: number];

/** A smooth line through every point. It never rises above or falls below the points beside it, so it shows no peak
 * that was not there: the slope is zero at each high and low, and careful in between (Fritsch and Carlson). */
export function line(points: Point[], place: Place): string {
  const at = points.map(place);
  const steps = at.slice(1).map(([x, y], i) => {
    const [fromX, fromY] = at[i] ?? [x, y];
    return x === fromX ? 0 : (y - fromY) / (x - fromX);
  });
  const slopes = at.map((_, i) => {
    const before = steps[i - 1] ?? steps[i] ?? 0;
    const after = steps[i] ?? before;
    return before * after <= 0 ? 0 : (2 * before * after) / (before + after);
  });
  return at
    .map(([x, y], i) => {
      const from = at[i - 1];
      if (!from) return `M${write(x, y)}`;
      const third = (x - from[0]) / 3;
      const leave = write(from[0] + third, from[1] + third * (slopes[i - 1] ?? 0));
      return `C${leave} ${write(x - third, y - third * (slopes[i] ?? 0))} ${write(x, y)}`;
    })
    .join("");
}

const write = (x: number, y: number): string => `${x.toFixed(1)} ${y.toFixed(1)}`;

export function area(points: Point[], place: Place, floor: number): string {
  const [first] = points;
  const last = points.at(-1);
  if (!first || !last) return "";
  return `${line(points, place)}L${place(last)[0].toFixed(1)} ${floor}L${place(first)[0].toFixed(1)} ${floor}Z`;
}

/** The top of the scale: 2, 3, 4, 6, 10, 20, 30 and so on, whose half is easy to read too. */
export function niceTop(value: number): number {
  const power = 10 ** Math.floor(Math.log10(Math.max(1, value)));
  return [1, 2, 3, 4, 6, 10].map((step) => step * power).find((top) => top >= value) ?? 10 * power;
}
