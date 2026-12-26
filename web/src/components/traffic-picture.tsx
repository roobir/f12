// The way of a request, from left to right: visitors, the shared address, the hosts, the sites. The dots follow the
// real traffic, and stand for it only roughly; the figures are exact.
import { useRef, useState } from "react";
import { useLive } from "@/api/live";
import { useDraft } from "@/api/queries";
import type { Host } from "@/api/types";
import { pictureOf, type Role, roleNames, type Stop } from "@/lib/traffic-picture";
import { count, perSecond } from "@/lib/utils";
import { Card } from "./layout";
import { Box, type Look, Way } from "./traffic-parts";
import { Button } from "./ui/button";

const width = 1100;
const row = 70;

export function TrafficPicture({ hosts }: { hosts: Host[] }) {
  const { stops, shared, perSecond: all } = pictureOf(hosts, useLive());
  const sites = useDraft().data?.sites.filter((s) => s.body.enabled) ?? [];
  const height = Math.max(150, stops.length * row + 20);
  const middle = height / 2;
  const y = (i: number) => middle + (i - (stops.length - 1) / 2) * row;
  const picture = useRef<SVGSVGElement>(null);
  const [paused, setPaused] = useState(false);
  const pause = () => {
    if (paused) picture.current?.unpauseAnimations();
    else picture.current?.pauseAnimations();
    setPaused(!paused);
  };
  const button = (
    <Button onClick={pause} className="hidden motion-safe:@2xl:inline-flex">
      {paused ? "Resume" : "Pause"}
    </Button>
  );
  const flows = (all ?? 0) > 0;
  return (
    <Card title="Traffic now" action={button}>
      <svg
        ref={picture}
        viewBox={`0 0 ${width} ${height}`}
        className="hidden w-full fill-text text-sm @2xl:block"
        aria-hidden="true"
      >
        {shared && <Way from={[150, middle]} to={[250, middle]} on={flows} rate={all} />}
        {stops.map((s, i) => (
          <g key={s.id}>
            <Way from={[shared ? 430 : 150, middle]} to={[560, y(i)]} on={carries(s)} rate={s.perSecond} />
            <Way from={[760, y(i)]} to={[930, middle]} on={carries(s)} rate={s.perSecond} />
          </g>
        ))}
        <Box
          x={20}
          y={middle}
          width={130}
          name="Visitors"
          about={all === undefined ? "No figures yet" : `${perSecond(all)} requests/s`}
        />
        {shared && <Box x={250} y={middle} width={180} name={shared} about="Shared address" look={flows ? "on" : ""} />}
        {stops.map((s, i) => (
          <Box
            key={s.id}
            x={560}
            y={y(i)}
            width={200}
            name={s.name}
            about={roleNames[s.role]}
            figure={s.perSecond ? perSecond(s.perSecond) : ""}
            look={looks[s.role]}
          />
        ))}
        <Box
          x={930}
          y={middle}
          width={150}
          name={count(sites.length, "site")}
          about={sites
            .slice(0, 3)
            .map((s) => s.body.name)
            .join(", ")}
        />
      </svg>
      {/* The same in words, for small screens and for people who do not see the picture. */}
      <ul className="grid gap-1.5 @2xl:sr-only">
        {stops.map((s) => (
          <li key={s.id} className="flex justify-between gap-4">
            <span>
              <strong className="font-medium">{s.name}</strong> <span className="text-muted">{roleNames[s.role]}</span>
            </span>
            <span className="whitespace-nowrap">
              {s.perSecond === undefined ? "-" : `${perSecond(s.perSecond)} requests/s`}
            </span>
          </li>
        ))}
      </ul>
    </Card>
  );
}

const looks: Record<Role, Look> = {
  away: "bad",
  stopped: "bad",
  out: "idle",
  active: "on",
  standby: "idle",
  serving: "on",
};
const carries = (s: Stop): boolean => looks[s.role] === "on" || (s.perSecond ?? 0) > 0;
