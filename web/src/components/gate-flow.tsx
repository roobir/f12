// The picture above the sign-in form: traffic comes in, the red ones end at F12, and the rest goes on to three servers.
// It is only decoration, so a screen reader hears "F12" and nothing else. The movement is in gate-flow.css.
import "./gate-flow.css";
import { Logo } from "./logo";

const width = 4000; // wider than any screen, so that the line always starts beyond the edge
const middle = width / 2;
const line = 75;
const comesIn = `M0 ${line}H${middle - 58}`;
const servers = [17, line, 133];
const goesTo = (y: number) =>
  `M${middle + 58} ${line}h4${y === line ? "" : `C${middle + 162} ${line} ${middle + 162} ${y} ${middle + 250} ${y}`}H${middle + 274}`;

export const GateFlow = () => (
  <div className="relative h-[150px] w-full">
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${width} 150`}
      width={width}
      height="150"
      fill="none"
      className="gate-flow absolute left-1/2 max-w-none -translate-x-1/2"
    >
      {[comesIn, ...servers.map(goesTo)].map((path) => (
        <path key={path} d={path} className="stroke-control opacity-60" strokeWidth="1.5" />
      ))}
      <path d={comesIn} className="dots stroke-traffic" />
      <path d={comesIn} className="dots refused stroke-stop" />
      {servers.map((y) => (
        <path key={y} d={goesTo(y)} className="dots onward stroke-traffic" />
      ))}
      {servers.map((y) => (
        <g key={y} transform={`translate(${middle + 274} ${y - 13})`} strokeWidth="1.5" strokeLinecap="round">
          <rect width="32" height="26" rx="6" className="fill-card stroke-control" />
          <path d="M8 9h9M8 17h9" className="stroke-muted" />
          <circle cx="24" cy="13" r="2.2" className="fill-ok" />
        </g>
      ))}
    </svg>
    <Logo className="absolute top-1/2 left-1/2 size-30 -translate-x-1/2 -translate-y-1/2" />
  </div>
);
