// How F12 itself is doing: the machine, saving, and what is live.
import { Link } from "wouter";
import type { Health, Space } from "@/api/health";
import { useChanges, useHealth, useStatus } from "@/api/queries";
import { lasting } from "@/lib/events";
import { cn, count } from "@/lib/utils";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { State } from "./state";

const high = 80; // percent; below is normal
const full = 90; // as in internal/watch

export function HealthPanel() {
  const { data: health, error } = useHealth();
  const problems = health?.problems.length ?? 0;
  const link = (
    <Link href="/events" className="link">
      Event log
    </Link>
  );
  return (
    <Card title="F12 itself" action={link} className="flex flex-col">
      {!health && (error ? <Failure error={error} /> : <Loading />)}
      {health && (
        <>
          <p className="mb-4">
            <State state={problems > 0 ? "failed" : "healthy"}>
              {problems > 0 ? `${count(problems, "problem")} now` : "No problems"}
            </State>
          </p>
          <Machine health={health} />
          <Facts health={health} />
        </>
      )}
    </Card>
  );
}

const Machine = ({ health: { cpu, memory, disk } }: { health: Health }) => (
  <div className="grid gap-3.5">
    {cpu && (
      <Gauge
        name="Processor"
        percent={cpu.percent}
        detail={`${count(cpu.cores, "core")}, F12 uses ${cpu.own.toFixed(cpu.own < 10 ? 1 : 0)}%`}
      />
    )}
    {memory && <SpaceGauge name="Memory" space={memory} />}
    {disk && <SpaceGauge name="Disk" space={disk} />}
    {!cpu && !memory && <p className="text-[13px] text-muted">This system does not show its processor and memory.</p>}
  </div>
);

const SpaceGauge = ({ name, space }: { name: string; space: Space }) => (
  <Gauge
    name={name}
    percent={(100 * space.used) / space.total}
    detail={`${bytes(space.used)} of ${bytes(space.total)}${space.own > 0 ? `, F12 uses ${bytes(space.own)}` : ""}`}
  />
);

type GaugeProps = { name: string; percent: number; detail: string };

/** Filled up to the value, with a mark where it gets high. A word and another colour join from there. */
function Gauge({ name, percent, detail }: GaugeProps) {
  const word = percent >= full ? "Almost full, " : percent >= high ? "High, " : "";
  const look = percent >= full ? "alarm" : percent >= high ? "caution" : "bg-traffic";
  return (
    <div>
      <div className="flex items-baseline justify-between gap-3">
        <span className="font-medium">{name}</span>
        <span className={cn("font-medium", percent >= full ? "text-stop" : percent >= high && "text-pending")}>
          {word}
          {percent.toFixed(0)}%
        </span>
      </div>
      <meter className="sr-only" aria-label={name} min={0} max={100} value={Math.round(percent)}>
        {percent.toFixed(0)}%
      </meter>
      <div aria-hidden="true" className="relative my-2 h-2 rounded-full bg-input">
        <div className={cn("absolute inset-y-0 left-0 min-w-2 rounded-full", look)} style={{ width: `${percent}%` }} />
        <div className="absolute -inset-y-0.5 w-px bg-control" style={{ left: `${high}%` }} />
      </div>
      <p className="text-[13px] text-muted">{detail}</p>
    </div>
  );
}

function Facts({ health }: { health: Health }) {
  const snapshot = useStatus().data?.snapshot;
  const waiting = useChanges().data?.length ?? 0;
  return (
    <dl className="mt-5 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 border-t pt-4 text-[13px] [&_dd]:text-right [&_dt]:text-muted">
      <dt>Saving</dt>
      <dd>
        <State state={health.saveProblem ? "failed" : "healthy"}>
          {health.saveProblem ? "Not possible" : health.database === "postgres" ? "Works, in PostgreSQL" : "Works"}
        </State>
      </dd>
      <dt>Live settings</dt>
      <dd>
        Version {snapshot?.seq ?? "-"}
        {waiting > 0 && <span className="text-pending">, {count(waiting, "change")} not published</span>}
      </dd>
      <dt>Running for</dt>
      <dd>{lasting(Date.now() / 1000 - health.startedAt)}</dd>
    </dl>
  );
}

const units = ["B", "KB", "MB", "GB", "TB", "PB"];

function bytes(n: number): string {
  const step = n > 0 ? Math.min(units.length - 1, Math.floor(Math.log2(n) / 10)) : 0;
  const value = n / 1024 ** step;
  return `${value.toFixed(value < 10 && step > 0 ? 1 : 0)} ${units[step]}`;
}
