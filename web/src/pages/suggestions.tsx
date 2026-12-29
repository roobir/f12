// Endpoints that F12 worked out from the traffic of a site. Somebody decides which of them are right.
import { useState } from "react";
import { Link, useLocation } from "wouter";
import { call } from "@/api/client";
import { type Learned, type Suggestion, useLearned } from "@/api/endpoints";
import type { Stored } from "@/api/model";
import { saveDraft, useAction, useDraft } from "@/api/queries";
import { Failure } from "@/components/form";
import { Card, Empty, Loading, Page } from "@/components/layout";
import { SuggestionRow } from "@/components/suggestion-row";
import { Button } from "@/components/ui/button";
import { create } from "@/lib/defaults";
import { accept, keyOf } from "@/lib/endpoints";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";

export function Suggestions({ id }: { id: string }) {
  const draft = useDraft();
  const learned = useLearned(id);
  const error = draft.error ?? learned.error;
  const site = draft.data?.sites.find((s) => s.id === id);
  if (error) return <Failure error={error} />;
  if (!draft.data || !learned.data) return <Loading />;
  if (!site) return <Page title="No such site">It was deleted.</Page>;
  const list = draft.data.endpoints.find((l) => l.id === site.body.waf.endpointsId);
  return <Decide site={site} list={list} learned={learned.data} />;
}

type Props = { site: Stored<"sites">; list?: Stored<"endpoints">; learned: Learned };

function Decide({ site, list, learned: { pages, suggestions } }: Props) {
  const operator = useAllowed("operator");
  const [left, setLeft] = useState<ReadonlySet<string>>(new Set()); // not to be added
  const [, go] = useLocation();
  const chosen = suggestions.filter((s) => !left.has(keyOf(s)));
  const add = useAction(async (take: Suggestion[]) => {
    const base = list ?? create("endpoints", { name: site.body.name });
    const next = { ...base, body: accept(base.body, take) };
    const waf = { ...site.body.waf, endpointsId: base.id, endpoints: site.body.waf.endpoints ?? ("watch" as const) };
    await saveDraft({ save: [next as Stored, ...(list ? [] : [{ ...site, body: { ...site.body, waf } } as Stored])] });
    if (!list) go(`/endpoints/${base.id}`);
  });
  const forget = useAction(() => call("DELETE", `endpoints/learned/${site.id}`));
  const toggle = (s: Suggestion, on: boolean) => {
    const next = new Set(left);
    if (on) next.delete(keyOf(s));
    else next.add(keyOf(s));
    setLeft(next);
  };
  const title = `Suggested endpoints: ${site.body.name}`;
  if (suggestions.length === 0) {
    return (
      <Page title={title}>
        <Empty
          title={pages > 0 ? "The list has everything that was seen" : "Nothing was seen yet"}
          action={
            <Button asChild>
              <Link href={`/sites/${site.id}`}>Open the site</Link>
            </Button>
          }
        >
          {pages > 0
            ? "Values that do not fit are under Attacks. When nothing new comes for some days, stop learning on the endpoints and let the site refuse the rest."
            : 'Switch on "Suggest endpoints from traffic" on the site and publish it. Then use the app from one of the chosen networks: every page and every form that people need.'}
        </Empty>
      </Page>
    );
  }
  return (
    <Page
      title={title}
      about={`F12 saw ${count(pages, "address", "addresses")}. Add those that belong to the app. New endpoints start in learning, so adding them refuses nothing.`}
      action={
        operator && (
          <Button disabled={forget.isPending} onClick={() => forget.mutate()}>
            Forget what was seen
          </Button>
        )
      }
    >
      {operator && (
        <div className="frame z-20 flex flex-wrap items-center gap-2 px-4 py-3 lg:sticky lg:top-0">
          <p role="status" className="mr-auto">
            {chosen.length} of {suggestions.length} chosen
          </p>
          <Button onClick={() => setLeft(chosen.length > 0 ? new Set(suggestions.map(keyOf)) : new Set())}>
            {chosen.length > 0 ? "Choose none" : "Choose all"}
          </Button>
          <Button look="go" disabled={chosen.length === 0 || add.isPending} onClick={() => add.mutate(chosen)}>
            {list ? `Add to ${list.body.name}` : "Make a list for this site"}
          </Button>
        </div>
      )}
      <Failure error={add.error ?? forget.error} />
      <Card flush>
        <ul>
          {suggestions.map((s) => (
            <SuggestionRow
              key={keyOf(s)}
              suggestion={s}
              chosen={!left.has(keyOf(s))}
              onChoose={operator ? (on) => toggle(s, on) : undefined}
            />
          ))}
        </ul>
      </Card>
    </Page>
  );
}
