// The charts about traffic: requests per second with the errors in front of them, and the time to answer.
import { shownMillis } from "@/api/history";
import { LineChart, type LineProps } from "./line-chart";

type Props = Pick<LineProps, "points" | "className" | "time">;

export const TrafficChart = (props: Props) => (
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
export const ResponseChart = ({ points, className, time }: Props) => (
  <LineChart
    title="Response time in ms"
    unit=" ms"
    series={[{ name: "Response", tone: "traffic", of: (p) => p.millis }]}
    points={points.filter((p) => p.requests > 0 && p.millis > 0)}
    end={points.at(-1)?.at}
    span={shownMillis(points)}
    className={className}
    time={time}
  />
);
