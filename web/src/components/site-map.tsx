// The way of a request through one site: a box for each thing it passes, and the servers at the end. A click on a box
// says what it does and leads to its setting. The dots stand for the traffic only roughly.
import { useState } from "react";
import { Link } from "wouter";
import { sentence } from "@/api/client";
import { useLive } from "@/api/live";
import type { Site } from "@/api/model";
import { type Draft, useCertificates } from "@/api/queries";
import { mapOf } from "@/lib/site-map";
import type { Server, Stop } from "@/lib/site-servers";
import { cn } from "@/lib/utils";
import { Card } from "./layout";
import { Ways } from "./site-ways";
import { State } from "./state";
import { Button } from "./ui/button";

export const boxHeight = 60; // pixels, as in the class below
export const boxGap = 10;

type Props = {
  site: Site;
  draft: Draft;
  /** Whether the settings of the site are on the same page; the quick form does not have them. */
  settings: boolean;
};

export function SiteMap({ site, draft, settings }: Props) {
  const { stops, servers, unused, perSecond } = mapOf(site, draft, useLive(), useCertificates().data ?? []);
  const [chosen, setChosen] = useState("");
  const all: (Stop | Server)[] = [...stops, ...servers];
  const now = all.find((s) => s.id === chosen);
  const box = (s: Stop | Server) => (
    <Box key={s.id} stop={s} chosen={s.id === chosen} onClick={() => setChosen(s.id === chosen ? "" : s.id)} />
  );
  return (
    <Card title="The way of a request" className="@[120rem]:col-span-full">
      <div className="flex flex-col gap-2 @4xl:flex-row @4xl:items-center @4xl:gap-0 @4xl:overflow-x-auto @4xl:py-0.5">
        {stops.map((s, i) => (
          <div key={s.id} className="contents">
            {i > 0 && <Ways to={[true]} perSecond={perSecond} />}
            {box(s)}
          </div>
        ))}
        {servers.length > 0 && (
          <>
            <Ways to={servers.map((s) => s.used)} perSecond={perSecond} />
            <div className="flex min-w-44 flex-[1.4] flex-col gap-2.5">{servers.map(box)}</div>
          </>
        )}
      </div>
      {now && (
        <div role="status" className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t pt-4">
          <div>
            <p className="font-medium">
              {now.name}: {now.about}
            </p>
            <p className="max-w-prose text-muted">{sentence(now.detail)}</p>
          </div>
          <Open stop={now} settings={settings} />
        </div>
      )}
      {settings && unused.length > 0 && (
        <p className="mt-4 text-[13px] text-muted">
          Not used by this site:{" "}
          {unused.map((s, i) => (
            <span key={s.id}>
              {i > 0 && ", "}
              {s.href?.startsWith("#") ? (
                <a href={s.href} className="link">
                  {s.name.toLowerCase()}
                </a>
              ) : (
                s.name.toLowerCase()
              )}
            </span>
          ))}
        </p>
      )}
    </Card>
  );
}

function Open({ stop: { href }, settings }: { stop: Stop; settings: boolean }) {
  if (!href || (href.startsWith("#") && !settings)) return null;
  return (
    <Button asChild>
      {href.startsWith("#") ? <a href={href}>Open setting</a> : <Link href={href}>Open setting</Link>}
    </Button>
  );
}

function Box({ stop, chosen, onClick }: { stop: Stop | Server; chosen: boolean; onClick: () => void }) {
  const server = "state" in stop ? stop : undefined;
  return (
    <button
      type="button"
      aria-pressed={chosen}
      onClick={onClick}
      title={`${stop.name}: ${stop.about}`}
      className={cn(
        "h-[60px] min-w-28 rounded-lg border-[1.5px] bg-card px-3 text-left transition-colors hover:border-text aria-pressed:bg-panel",
        server ? "w-full" : "@4xl:flex-1",
        stop.bad ? "border-stop" : server && !server.used ? "border-dashed border-control" : "border-traffic",
      )}
    >
      <span className="block truncate font-medium">{stop.name}</span>
      <span className={cn("block truncate text-[12.5px]", stop.bad ? "text-stop" : "text-muted")}>
        {server ? <State state={server.state}>{stop.about}</State> : stop.about}
      </span>
    </button>
  );
}
