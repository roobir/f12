// The start page: is everything all right, how busy is it, and who is attacking.
import { useLive, useLiveHistory } from "@/api/live";
import { type Draft, useDraft, useHealth, useStatus } from "@/api/queries";
import { AttackSummary, RecentAttacks } from "@/components/attack-summary";
import { Failure } from "@/components/form";
import { HealthPanel } from "@/components/health-panel";
import { Loading, Page } from "@/components/layout";
import { Meters } from "@/components/meters";
import { Problems } from "@/components/problems";
import { SiteWall } from "@/components/site-wall";
import { type Mood, StatusBanner } from "@/components/status-banner";
import { TrafficChart } from "@/components/traffic-chart";
import { useAllowed } from "@/lib/roles";
import { conditionOf } from "@/lib/site-view";
import { count, when } from "@/lib/utils";
import { AddSite, NoSites } from "./sites";

export function Dashboard() {
  const { data: draft, error } = useDraft();
  const snapshot = useStatus().data?.snapshot;
  const auditor = useAllowed("auditor");
  const news = useNews(draft);
  const points = useLiveHistory();
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  if (draft.sites.length === 0) {
    return (
      <Page title="Dashboard">
        <NoSites />
      </Page>
    );
  }
  const live = snapshot?.createdAt && `Version ${snapshot.seq} is live since ${when(snapshot.createdAt)}`;
  return (
    <>
      <title>Dashboard - F12</title>
      <StatusBanner {...news} about={live} action={<AddSite />} />
      <Problems />
      <SiteWall draft={draft} />
      <Meters draft={draft} />
      {/* One column, two with the attacks below, or three on a very wide screen. */}
      <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @4xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] @[120rem]:grid-cols-[minmax(0,5fr)_minmax(0,3fr)_minmax(0,6fr)]">
        <TrafficChart points={points} />
        <HealthPanel />
        <div className="grid grid-cols-[minmax(0,1fr)] content-start items-start gap-4 @4xl:col-span-2 @7xl:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] @[120rem]:col-span-1 @[120rem]:grid-cols-[minmax(0,1fr)]">
          <AttackSummary sites={draft.sites} />
          {auditor && <RecentAttacks sites={draft.sites} />}
        </div>
      </div>
    </>
  );
}

/** The answer to the first question, in words. */
function useNews(draft: Draft | undefined): { mood: Mood; headline: string } {
  const live = useLive();
  const problems = useHealth().data?.problems;
  const none = { mood: "no news", headline: "Dashboard" } as const;
  if (!draft) return none;
  const states = draft.sites.map((s) => conditionOf(s.body, draft, live));
  const having = (state: string) => states.filter((s) => s === state).length;
  // The log needs a moment to notice what the live figures already show.
  const needs = Math.max(problems?.length ?? 0, having("down"));
  if (needs === 0 && !(live && problems)) return none; // no news is not good news
  const up = having("up");
  const first = needs === 0 ? "Nothing needs you." : `${count(needs, "thing")} ${needs === 1 ? "needs" : "need"} you.`;
  const rest = up === 0 ? "" : ` ${count(up, "site")} ${up === 1 ? "is" : "are"} fine.`;
  return { mood: needs === 0 ? "fine" : "trouble", headline: first + rest };
}
