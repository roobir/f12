// All sites in one line that opens to a tile for each. This browser remembers whether it is open.
import { useState } from "react";
import { Link } from "wouter";
import { useLive } from "@/api/live";
import type { Draft } from "@/api/queries";
import { type Condition, conditionOf, conditions } from "@/lib/site-view";
import { count } from "@/lib/utils";
import { SiteWall } from "./site-wall";
import { State } from "./state";

const place = "f12-dashboard-sites";
const few = 12; // so many fit below the chart without hiding the rest

const words: Record<Condition, string> = {
  down: "down",
  maintenance: "in maintenance",
  up: "healthy",
  unchecked: "not checked",
  unknown: "without news yet",
  off: "turned off",
};

export function AllSites({ draft }: { draft: Draft }) {
  const live = useLive();
  const [open, setOpen] = useState(() => {
    const known = localStorage.getItem(place);
    return known ? known === "open" : draft.sites.length <= few;
  });
  const states = draft.sites.map((s) => conditionOf(s.body, draft, live));
  const toggle = (now: boolean) => {
    setOpen(now);
    localStorage.setItem(place, now ? "open" : "closed");
  };
  return (
    <section aria-label="Sites" className="frame">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2 px-5 py-3.5">
        <button
          type="button"
          aria-expanded={open}
          aria-controls="all-sites"
          onClick={() => toggle(!open)}
          className="flex flex-1 flex-wrap items-center gap-x-6 gap-y-1.5 text-left"
        >
          <span className="flex items-center gap-2 text-[15px] font-semibold">
            <svg
              viewBox="0 0 12 12"
              aria-hidden="true"
              className={`size-3 transition-transform ${open ? "rotate-90" : ""}`}
            >
              <path d="M4 2l4 4-4 4" fill="none" stroke="currentColor" strokeWidth="1.5" />
            </svg>
            {count(states.length, "site")}
          </span>
          {(Object.keys(words) as Condition[]).map((c) => {
            const n = states.filter((s) => s === c).length;
            return (
              n > 0 && (
                <State key={c} state={conditions[c][0]}>
                  {n} {words[c]}
                </State>
              )
            );
          })}
        </button>
        <Link href="/sites" className="link">
          Search and filter
        </Link>
      </div>
      {open && (
        <div id="all-sites" className="@container border-t p-4">
          <SiteWall draft={draft} />
        </div>
      )}
    </section>
  );
}
