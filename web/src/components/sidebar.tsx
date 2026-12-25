// Beside every page: the sections, the pages of the current one, and the own settings. A menu on small screens.
import { useState } from "react";
import { Link, useLocation } from "wouter";
import { call } from "@/api/client";
import { useAction, useDraft, useHosts, useMe, useStatus } from "@/api/queries";
import type { View } from "@/api/types";
import { isAt, type Section, sections } from "@/lib/nav";
import { cn } from "@/lib/utils";
import { Logo } from "./logo";
import { NavIcon } from "./nav-icon";
import { QuickSearch } from "./quick-search";
import { SignOut } from "./sign-out";
import { State } from "./state";
import { ThemePicker } from "./theme-picker";
import { Button } from "./ui/button";

export function Sidebar() {
  const me = useMe().data;
  const [open, setOpen] = useState(false); // only matters on small screens
  return (
    <header className="px-4 pt-3 lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col lg:overflow-y-auto lg:border-r lg:bg-card/60 lg:py-5">
      <div className="flex items-center justify-between">
        <Link href="/" aria-label="F12, to the dashboard" className="flex items-center gap-2.5">
          <Logo />
          <span className="leading-tight">
            <span className="block text-lg font-semibold">F12</span>
            <span className="block text-xs text-muted">Proxy and WAF</span>
          </span>
        </Link>
        <Button className="lg:hidden" aria-expanded={open} onClick={() => setOpen(!open)}>
          Menu
        </Button>
      </div>
      <div className={cn("mt-5 flex-1 flex-col gap-5 lg:flex", open ? "flex" : "hidden")}>
        <QuickSearch />
        <nav aria-label="Pages">
          <ul className="grid gap-0.5">
            {sections(me?.view, me?.role).map((s) => (
              <Entry key={s.label} section={s} onOpen={() => setOpen(false)} />
            ))}
          </ul>
        </nav>
        <div className="mt-auto grid gap-3.5 border-t pt-4">
          <Health />
          <ThemePicker />
          <ViewToggle />
          <div className="flex items-center justify-between gap-2">
            <span className="truncate font-medium">{me?.name}</span>
            <SignOut />
          </div>
        </div>
      </div>
    </header>
  );
}

const entry =
  "relative flex items-center gap-2.5 rounded-md px-3 py-1.5 transition-colors hover:bg-panel aria-[current]:font-semibold aria-[current=page]:bg-traffic/10 aria-[current=page]:text-traffic";
/** The bar at the left of the page that is open. */
const bar =
  "aria-[current=page]:before:absolute aria-[current=page]:before:inset-y-1.5 aria-[current=page]:before:left-0 aria-[current=page]:before:w-[3px] aria-[current=page]:before:rounded-full aria-[current=page]:before:bg-traffic";

/** A section leads to its first page. The others appear once one is inside. */
function Entry({ section: { label, pages }, onOpen }: { section: Section; onOpen: () => void }) {
  const [location] = useLocation();
  const inside = pages.some(([path]) => isAt(path, location));
  const single = pages.length === 1;
  return (
    <li className={cn("rounded-md", inside && !single && "bg-panel/50")}>
      <Link
        href={pages[0]?.[0] ?? "/"}
        onClick={onOpen}
        aria-current={inside ? (single ? "page" : "true") : undefined}
        className={cn(entry, bar)}
      >
        <NavIcon name={label} />
        {label}
        {label === "Sites" && <SiteCount />}
      </Link>
      {inside && !single && (
        <ul aria-label={label} className="pb-1.5">
          {pages.map(([path, name]) => (
            <li key={path}>
              <Link
                href={path}
                onClick={onOpen}
                aria-current={isAt(path, location) ? "page" : undefined}
                className={cn(entry, bar, "py-1 pl-[38px] text-muted hover:text-text")}
              >
                {name}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

/** Only for the eye; the page itself says it in words. */
function SiteCount() {
  const sites = useDraft().data?.sites.length ?? 0;
  if (sites === 0) return null;
  return (
    <span aria-hidden="true" className="ml-auto rounded-full bg-panel px-2 text-xs font-medium text-muted">
      {sites}
    </span>
  );
}

/** Problems are explained in the notices beside this; here is only whether there are any. */
function Health() {
  const status = useStatus().data;
  const hosts = useHosts().data?.hosts ?? [];
  if (!status) return null;
  const up = hosts.filter((h) => h.online && h.engineUp).length;
  return (
    <div className="flex flex-wrap gap-x-4 gap-y-1 text-[13px] text-muted">
      {status.localEngine && (
        <State state={status.engineUp ? "healthy" : "failed"}>Proxy {status.engineUp ? "runs" : "is down"}</State>
      )}
      {hosts.length > 1 && (
        <State state={up === hosts.length ? "healthy" : "failed"}>
          {up}/{hosts.length} hosts
        </State>
      )}
    </div>
  );
}

function ViewToggle() {
  const view = useMe().data?.view;
  const change = useAction((next: View) => call("PUT", "me/view", { view: next }));
  const option = (value: View, label: string) => (
    <button
      type="button"
      aria-pressed={view === value}
      onClick={() => view !== value && change.mutate(value)}
      className="flex-1 px-2 py-1 text-[13px] text-muted hover:text-text aria-pressed:bg-traffic/10 aria-pressed:font-medium aria-pressed:text-traffic"
    >
      {label}
    </button>
  );
  return (
    <fieldset aria-label="View" className="flex overflow-hidden rounded-md border border-control">
      {option("quick", "Quick")}
      {option("enterprise", "Enterprise")}
    </fieldset>
  );
}
