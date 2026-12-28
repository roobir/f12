// The figures on the dashboard. Each leads to the page that explains it.
import { Link } from "wouter";
import { total } from "@/api/history";
import { useListedCounts } from "@/api/listed";
import { useLive } from "@/api/live";
import { type Draft, useAttackCounts, useCertificates } from "@/api/queries";
import { pathOf } from "@/lib/site-view";
import { cn, count, daysUntil } from "@/lib/utils";

const soon = 14; // days, as on the Certificates page

type Tone = "plain" | "warn" | "bad";
const tones: Record<Tone, string> = { plain: "", warn: "text-pending", bad: "text-stop" };

export function Meters({ draft }: { draft: Draft }) {
  const live = useLive();
  const now = live && total(live);
  const counts = useAttackCounts().data;
  const blocked = counts?.reduce((sum, c) => sum + c.blocked, 0);
  const listed = useListedCounts().data;
  const stopped = listed?.sites.reduce((sum, c) => sum + c.blocked, 0) ?? 0;
  const watched = listed?.sites.reduce((sum, c) => sum + c.watched, 0) ?? 0;
  const serving = draft.sites.filter((s) => s.body.enabled && !s.body.maintenance);
  const members = new Map(serving.flatMap((s) => pathOf(s.body, draft, live).members.map((m) => [m.name, m.state])));
  const checked = [...members.values()].filter((state) => state !== "unchecked");
  const healthy = checked.filter((state) => state === "healthy").length;
  const broken = checked.includes("failed");
  const answer = checked.length > 0 ? `${healthy} of ${checked.length}` : "Not checked";
  return (
    <section
      aria-label="Figures"
      className="frame grid grid-cols-2 overflow-hidden @2xl:grid-cols-3 @4xl:grid-flow-col @4xl:auto-cols-fr @4xl:grid-cols-none"
    >
      <Meter to="/sites" name="Requests/s" value={now ? short(now.requests) : "-"} />
      <Meter
        to="/sites"
        name="Errors/s"
        value={now ? now.errors.toFixed(1) : "-"}
        tone={now && now.errors > 0 ? "bad" : "plain"}
      />
      <Meter to="/sites" name="Response" value={now && now.requests > 0 ? `${Math.round(now.millis)} ms` : "-"} />
      <Meter to="/pools" name="Servers that answer" value={live ? answer : "-"} tone={broken ? "bad" : "plain"} />
      <Meter to="/attacks" name="Attacks blocked, 24 h" value={blocked === undefined ? "-" : short(blocked)} />
      {listed && listed.sites.length > 0 && (
        <Meter
          to="/crowdsec#visitors"
          name={stopped > 0 ? "Blocked by CrowdSec, 24 h" : "Listed by CrowdSec, 24 h"}
          value={short(stopped || watched)}
        />
      )}
      <NextExpiry />
    </section>
  );
}

function NextExpiry() {
  const ready = (useCertificates().data ?? []).filter((c) => c.status === "ready");
  const days = Math.min(...ready.map((c) => daysUntil(c.notAfter)));
  const name = "Next expiry";
  if (ready.length === 0) return <Meter to="/certificates" name={name} value="None" />;
  if (days < 0) return <Meter to="/certificates" name={name} value="Expired" tone="bad" />;
  return <Meter to="/certificates" name={name} value={count(days, "day")} tone={days < soon ? "warn" : "plain"} />;
}

type MeterProps = { to: string; name: string; value: string; tone?: Tone };

const Meter = ({ to, name, value, tone = "plain" }: MeterProps) => (
  <Link
    href={to}
    className="-mt-px -ml-px flex flex-col justify-between border-t border-l px-5 py-3.5 transition-colors hover:bg-panel/70 focus-visible:-outline-offset-2"
  >
    <span className="label block">{name}</span>
    <span className={cn("text-xl font-semibold whitespace-nowrap", tones[tone])}>{value}</span>
  </Link>
);

const short = (n: number): string => {
  if (n >= 10_000) return `${(n / 1000).toFixed(0)}k`;
  return n > 0 && n < 10 && !Number.isInteger(n) ? n.toFixed(1) : Math.round(n).toLocaleString("en");
};
