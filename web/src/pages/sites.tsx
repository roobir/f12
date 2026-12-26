// All sites, with a search.
import { useState } from "react";
import { Link, useSearchParams } from "wouter";
import { useLive } from "@/api/live";
import { type Draft, useDraft } from "@/api/queries";
import { CheckAll } from "@/components/check-all";
import { Failure } from "@/components/form";
import { Empty, Loading, Page } from "@/components/layout";
import { SiteList } from "@/components/site-list";
import { SiteSearch } from "@/components/site-search";
import { Button } from "@/components/ui/button";
import { useAllowed } from "@/lib/roles";
import { findSites, readSearch, type Search, writeSearch } from "@/lib/site-search";
import { count } from "@/lib/utils";

export function Sites() {
  const { data: draft, error } = useDraft();
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  if (draft.sites.length === 0) {
    return (
      <Page title="Sites">
        <NoSites />
      </Page>
    );
  }
  return <AllSites draft={draft} />;
}

/** Hundreds of rows with live figures would slow the browser down. */
const step = 50;

function AllSites({ draft }: { draft: Draft }) {
  const live = useLive();
  const [params, setParams] = useSearchParams();
  const [limit, setLimit] = useState(step);
  const search = readSearch(params);
  const sites = findSites(draft, live, search);
  const change = (next: Search) => {
    setLimit(step);
    // Typing must not fill the history of the browser with every letter.
    setParams(writeSearch(next), { replace: true });
  };
  const all = draft.sites.length;
  return (
    <Page
      title="Sites"
      about={sites.length === all ? count(all, "site") : `${sites.length} of ${count(all, "site")}`}
      action={<AddSite />}
    >
      <CheckAll draft={draft} />
      <SiteSearch draft={draft} search={search} onChange={change} />
      {sites.length === 0 ? (
        <Empty
          title="No sites match"
          action={
            <Button onClick={() => change({ ...search, words: "", facets: [], group: "" })}>Show all sites</Button>
          }
        >
          Try fewer words, or take away a filter.
        </Empty>
      ) : (
        <div className="frame overflow-hidden">
          <SiteList sites={sites.slice(0, limit)} draft={draft} />
        </div>
      )}
      {sites.length > limit && (
        <div className="text-center">
          <Button onClick={() => setLimit(limit + step)}>Show {Math.min(step, sites.length - limit)} more</Button>
        </div>
      )}
    </Page>
  );
}

/** Without a site there is nothing to show yet, so the way to the first one is offered. */
export function NoSites() {
  const guide = useAllowed("admin") && (
    <Button asChild>
      <Link href="/welcome">Show me the steps</Link>
    </Button>
  );
  const ways = (
    <div className="flex flex-wrap justify-center gap-2">
      <AddSite />
      {guide}
    </div>
  );
  return (
    <Empty title="No sites yet" action={ways}>
      A site connects a hostname, such as app.example.com, to the server that runs the app.
    </Empty>
  );
}

export function AddSite() {
  if (!useAllowed("operator")) return null;
  return (
    <Button asChild look="go">
      <Link href="/sites/new">
        <svg viewBox="0 0 14 14" className="size-3.5" stroke="currentColor" strokeWidth="2" aria-hidden="true">
          <path d="M7 1.5v11M1.500 7h11" />
        </svg>
        Add site
      </Link>
    </Button>
  );
}
