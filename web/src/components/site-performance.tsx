// How one site does right now, with the figures of the dashboard for this site alone.
import { Link } from "wouter";
import { ofSite } from "@/api/history";
import { useLive, useLiveHistory } from "@/api/live";
import { useAttackCounts } from "@/api/queries";
import { cn, perSecond } from "@/lib/utils";
import { Card } from "./layout";
import { SiteHosts } from "./site-hosts";
import { ResponseChart, TrafficChart } from "./traffic-chart";

export function SitePerformance({ id }: { id: string }) {
  const live = useLive();
  const points = ofSite(useLiveHistory(), id);
  const counts = useAttackCounts().data?.find((c) => c.site === id);
  const now = live?.sites?.[id];
  if (live && !now) {
    return (
      <Card title="Performance" className="@[120rem]:col-span-full">
        <p className="text-muted">There are figures as soon as this site is published and switched on.</p>
      </Card>
    );
  }
  const busy = now && now.perSecond > 0 ? now : undefined;
  return (
    <section aria-label="Performance" className="grid @[120rem]:col-span-full grid-cols-[minmax(0,1fr)] gap-0.5">
      <Card title="Performance" flush>
        <dl className="grid grid-cols-2 @2xl:grid-cols-3 @4xl:grid-cols-6">
          <Figure name="Requests/s">{now && perSecond(now.perSecond)}</Figure>
          <Figure name="Errors/s" bad={(now?.errorsPerSecond ?? 0) > 0}>
            {now && perSecond(now.errorsPerSecond)}
          </Figure>
          <Figure name="Failed requests" bad={(busy?.errorsPerSecond ?? 0) > 0}>
            {busy && `${((100 * busy.errorsPerSecond) / busy.perSecond).toFixed(1)}%`}
          </Figure>
          <Figure name="Response">{busy && busy.millis > 0 && `${Math.max(1, Math.round(busy.millis))} ms`}</Figure>
          <Figure name="Over the limit/s">{now && perSecond(now.refusedPerSecond)}</Figure>
          <Figure name="Attacks, 24 hours">
            {counts && (
              <Link href={`/attacks?site=${id}#events`} className="hover:underline">
                {(counts.blocked + counts.learned).toLocaleString("en")}
              </Link>
            )}
          </Figure>
        </dl>
      </Card>
      <div className="grid grid-cols-[minmax(0,1fr)] gap-0.5 @4xl:grid-cols-2">
        <TrafficChart points={points} />
        <ResponseChart points={points} />
      </div>
      {live?.hosts?.[id] && <SiteHosts shares={live.hosts[id]} />}
    </section>
  );
}

const Figure = ({ name, bad, children }: { name: string; bad?: boolean; children: React.ReactNode }) => (
  <div className="px-4 py-3">
    <dt className="label">{name}</dt>
    <dd className={cn("text-xl font-medium whitespace-nowrap", bad && "text-stop")}>{children || "-"}</dd>
  </div>
);
