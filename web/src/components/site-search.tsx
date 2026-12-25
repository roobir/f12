// The bar above the list of sites: search, order and filters with their counts.
import { useEffect, useRef } from "react";
import { useLive } from "@/api/live";
import type { Draft } from "@/api/queries";
import { useGroups } from "@/lib/groups";
import { type Facet, facets, findSites, orders, type Search } from "@/lib/site-search";
import { State } from "./state";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

type Props = { draft: Draft; search: Search; onChange: (search: Search) => void };

export function SiteSearch({ draft, search, onChange }: Props) {
  const groups = useGroups();
  const set = (part: Partial<Search>) => onChange({ ...search, ...part });
  return (
    <div className="frame z-20 shadow-[0_6px_0_var(--canvas)] grid gap-3 p-3 lg:sticky lg:top-0">
      <div className="flex flex-wrap gap-2">
        <SearchBox value={search.words} onChange={(words) => set({ words })} />
        {groups.length > 1 && (
          <Select
            aria-label="Host group"
            className="w-auto"
            options={[["", "All host groups"], ...groups.map((g) => [g, g] as const)]}
            value={search.group}
            onChange={(group) => set({ group })}
          />
        )}
        <Select
          aria-label="Order"
          className="w-auto"
          options={orders}
          value={search.order}
          onChange={(order) => set({ order })}
        />
      </div>
      <Chips draft={draft} search={search} onChange={onChange} />
    </div>
  );
}

function SearchBox({ value, onChange }: { value: string; onChange: (words: string) => void }) {
  const box = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const focus = (event: KeyboardEvent) => {
      const typing = event.target instanceof Element && event.target.closest("input, textarea, select, [role=dialog]");
      if (event.key !== "/" || event.metaKey || event.ctrlKey || typing) return;
      event.preventDefault();
      box.current?.focus();
    };
    window.addEventListener("keydown", focus);
    return () => window.removeEventListener("keydown", focus);
  }, []);
  return (
    <div className="relative min-w-56 flex-1">
      <Input
        ref={box}
        type="search"
        aria-label="Search sites"
        aria-keyshortcuts="/"
        placeholder="Search by name, hostname, pool or server"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      {!value && (
        <kbd className="pointer-events-none absolute top-1/2 right-2.5 hidden -translate-y-1/2 rounded-sm border border-control px-1.5 text-[12px] text-muted sm:block">
          /
        </kbd>
      )}
    </div>
  );
}

function Chips({ draft, search, onChange }: Props) {
  const live = useLive();
  const active = search.words || search.facets.length > 0 || search.group;
  // What a click would show: everything else that was chosen still counts.
  const countOf = (f: Facet) => {
    const others = search.facets.filter((id) => facets.find((x) => x.id === id)?.set !== f.set);
    return findSites(draft, live, { ...search, facets: [...others, f.id], order: "name" }).length;
  };
  const toggle = (id: string) => {
    const on = search.facets.includes(id);
    onChange({ ...search, facets: on ? search.facets.filter((x) => x !== id) : [...search.facets, id] });
  };
  return (
    <fieldset aria-label="Filters" className="flex flex-wrap items-center gap-2">
      {facets.map((f, i) => {
        const n = countOf(f);
        const on = search.facets.includes(f.id);
        return (
          <button
            key={f.id}
            type="button"
            aria-pressed={on}
            disabled={n === 0 && !on}
            onClick={() => toggle(f.id)}
            className={`flex min-h-8 items-center gap-2 rounded-md border border-border bg-input px-2.5 text-[13px] transition hover:border-control disabled:opacity-45 aria-pressed:border-accent aria-pressed:bg-panel ${i > 0 && facets[i - 1]?.set !== f.set ? "ml-2" : ""}`}
          >
            {f.shape ? <State state={f.shape}>{f.label}</State> : f.label}
            <span className="text-muted">{n}</span>
          </button>
        );
      })}
      {active && (
        <Button
          look="quiet"
          className="ml-auto text-[13px]"
          onClick={() => onChange({ words: "", facets: [], group: "", order: search.order })}
        >
          Clear filters
        </Button>
      )}
    </fieldset>
  );
}
