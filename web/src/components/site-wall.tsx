// Every site as a tile, quiet while it is fine, so that one that is not is seen from across the room.
import { Link } from "wouter";
import { useLive } from "@/api/live";
import type { Site } from "@/api/model";
import { type Draft, useAttackCounts } from "@/api/queries";
import type { Sample } from "@/api/types";
import { byNeed, conditionOf, conditions } from "@/lib/site-view";
import { cn, perSecond } from "@/lib/utils";
import { Shield } from "./outcome";
import { Sparkline } from "./sparkline";
import { State } from "./state";

const shown = 60; // more would slow the browser down, and nobody could read them

export function SiteWall({ draft }: { draft: Draft }) {
  const live = useLive();
  const counts = useAttackCounts().data;
  const sites = byNeed(draft.sites, draft, live);
  const many = sites.length > 12;
  return (
    <div>
      <ul
        className={cn(
          "grid gap-3",
          // Many tiles fill the row; a few keep a normal size.
          many ? "grid-cols-2 @xl:grid-cols-[repeat(auto-fit,minmax(180px,1fr))]" : "@xl:grid-cols-2",
          !many && (sites.length > 2 ? "@3xl:grid-cols-[repeat(auto-fit,minmax(250px,1fr))]" : "@3xl:grid-cols-3"),
        )}
      >
        {sites.slice(0, shown).map((s) => (
          <Tile
            key={s.id}
            site={s.body}
            draft={draft}
            live={live}
            blocked={counts?.find((c) => c.site === s.id)?.blocked ?? 0}
          />
        ))}
      </ul>
      {sites.length > shown && (
        <p className="mt-2">
          <Link href="/sites" className="link">
            All {sites.length} sites
          </Link>
        </p>
      )}
    </div>
  );
}

type TileProps = { site: Site; draft: Draft; live: Sample | null; blocked: number };

function Tile({ site, draft, live, blocked }: TileProps) {
  const condition = conditionOf(site, draft, live);
  const [shape, word] = conditions[condition];
  const traffic = live?.sites?.[site.id];
  const fine = ["up", "unchecked", "unknown"].includes(condition);
  return (
    <li
      className={cn(
        "frame flex min-h-24 flex-col px-4 py-3 transition-colors hover:bg-panel",
        condition === "down" && "alarm",
        condition === "maintenance" && "outline-2 -outline-offset-2 outline-dashed outline-pending",
        condition === "off" && "text-muted",
      )}
    >
      <Link
        href={`/sites/${site.id}`}
        className="truncate text-[15px] font-medium after:absolute after:inset-0 after:rounded-xl"
      >
        {site.name}
      </Link>
      {fine && traffic && (
        <div className="mt-1.5 mb-3 flex items-end justify-between gap-4">
          <span className="whitespace-nowrap text-muted">
            <strong className="text-2xl leading-none font-semibold text-text">{perSecond(traffic.perSecond)}</strong>{" "}
            req/s
          </span>
          <span className="max-w-36 min-w-0 flex-1">
            <Sparkline site={site.id} className="h-7" />
          </span>
        </div>
      )}
      <div className="mt-auto flex flex-wrap justify-between gap-x-3 border-t pt-2 text-[13px]">
        <State state={shape}>{word}</State>
        {blocked > 0 && (
          <Link
            href={`/sites/${site.id}#attacks`}
            className="relative z-10 inline-flex items-center gap-1.5 text-stop hover:underline"
            title="In the last 24 hours"
          >
            <Shield />
            {blocked} blocked
          </Link>
        )}
      </div>
    </li>
  );
}
