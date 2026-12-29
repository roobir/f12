// Sites as rows: how each is doing, what a request passes, and its live figures. Small screens show the main columns.
import { Link } from "wouter";
import { useLive } from "@/api/live";
import type { Site, Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { Sample } from "@/api/types";
import { conditionOf, conditions, pathOf } from "@/lib/site-view";
import { cn, count, perSecond } from "@/lib/utils";
import { Sparkline } from "./sparkline";
import { State } from "./state";

const wide = "max-xl:hidden";
const middle = "max-md:hidden";
const columns = [
  ["Site"],
  ["State", "max-sm:hidden"],
  ["Attack filter", wide],
  ["Sign-in", wide],
  ["Pool", middle],
  ["Requests/s", "text-right"],
  ["Last minutes", wide],
] as const;
const filters = { "": "Off", learn: "Learning", block: "Blocking", patches: "Virtual patches" };

export function SiteList({ sites, draft }: { sites: Stored<"sites">[]; draft: Draft }) {
  const live = useLive();
  return (
    <table className="w-full table-auto text-left">
      <thead className="bg-panel/50">
        <tr>
          {columns.map(([name, look]) => (
            <th key={name} className={cn("label px-4 py-3 font-medium whitespace-nowrap", look)}>
              {name}
            </th>
          ))}
        </tr>
      </thead>
      <tbody className="[&_td]:border-t [&_td]:px-4 [&_td]:py-2.5">
        {sites.map((s) => (
          <Row key={s.id} site={s.body} draft={draft} live={live} />
        ))}
      </tbody>
    </table>
  );
}

type RowProps = { site: Site; draft: Draft; live: Sample | null };

function Row({ site, draft, live }: RowProps) {
  const [first, ...others] = site.kind === "tcp" ? [`Port ${site.port}`] : site.hostnames;
  const path = pathOf(site, draft, live);
  const condition = conditionOf(site, draft, live);
  const [shape, word] = conditions[condition];
  const state = <State state={shape}>{word}</State>;
  const answering = path.members.filter((m) => m.state === "healthy" || m.state === "draining").length;
  const unchecked = path.members.filter((m) => m.state === "unchecked").length;
  const servers =
    unchecked > 0 ? `${count(unchecked, "server")} not checked` : `${answering} of ${path.members.length} answer`;
  return (
    <tr className={condition === "down" ? "alarm" : "transition-colors hover:bg-panel/70"}>
      <td className="relative max-w-0 min-w-44 w-[34%] max-sm:w-auto">
        {/* The link covers its cell but reads as the site's name. */}
        <Link
          href={`/sites/${site.id}`}
          className="block truncate text-[15px] font-medium after:absolute after:inset-0"
        >
          {site.name}
        </Link>
        {first !== site.name && (
          <span className="block truncate text-muted">
            {first}
            {others.length > 0 && ` and ${others.length} more`}
          </span>
        )}
        {path.rewriteTo && <span className="block truncate text-muted">Host rewrite to {path.rewriteTo}</span>}
        <span className="sm:hidden">{state}</span>
      </td>
      <td className="whitespace-nowrap max-sm:hidden">{state}</td>
      <td className={cn(wide, !path.filter && "text-muted")}>{filters[path.filter]}</td>
      <td className={cn(wide, !path.signIn && "text-muted")}>{path.signIn ? "Required" : "No"}</td>
      <td className={middle}>
        {path.pool}
        <span className="block text-muted">{live ? servers : `${path.members.length} in it`}</span>
      </td>
      <td className="text-right whitespace-nowrap">
        <Figures path={path} />
      </td>
      <td className={wide}>{path.traffic && <Sparkline site={site.id} />}</td>
    </tr>
  );
}

/** Envoy counts no requests for TCP sites, and none for sites that are not published yet. */
function Figures({ path: { traffic } }: { path: ReturnType<typeof pathOf> }) {
  if (!traffic) return <span className="text-muted">-</span>;
  const { errorsPerSecond: errors, refusedPerSecond: refused, listedPerSecond: listed } = traffic;
  return (
    <>
      <strong className="text-[15px] font-medium">{perSecond(traffic.perSecond)}</strong>
      {traffic.perSecond > 0 && <span className="block text-muted">{Math.round(traffic.millis)} ms</span>}
      {errors > 0 && <span className="block text-stop">{perSecond(errors)} errors/s</span>}
      {refused > 0 && <span className="block text-pending">{perSecond(refused)} refused/s</span>}
      {listed > 0 && <span className="block text-pending">{perSecond(listed)} listed/s</span>}
    </>
  );
}
