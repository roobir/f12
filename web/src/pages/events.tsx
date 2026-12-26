// The event log: problems with sites, servers, hosts and F12 itself, from their start to their end.
import { useState } from "react";
import { Link, useSearchParams } from "wouter";
import type { FlowEvent } from "@/api/health";
import { useEvents } from "@/api/queries";
import { Failure } from "@/components/form";
import { Empty, Loading, Page, Table } from "@/components/layout";
import { State } from "@/components/state";
import { Button } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/controls";
import { type EventFilter, findEvents, lasting, pageOf, shapeOf, toLines, wordOf } from "@/lib/events";
import { saveText } from "@/lib/files";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";

const pageSize = 100; // of the server
const shows = [
  ["", "Problems and news"],
  ["problems", "Problems"],
  ["open", "Open problems"],
  ["news", "News"],
] as const;
const news: Record<string, string> = { problems: "false", open: "false", news: "true" };
const groups = [
  ["", "All kinds"],
  ["sites", "Sites and servers"],
  ["hosts", "Hosts"],
  ["certificates", "Certificates"],
  ["protection", "Protection"],
  ["settings", "Settings"],
  ["system", "F12 itself"],
] as const;

export function Events() {
  const [params, setParams] = useSearchParams();
  const [before, setBefore] = useState(0);
  const auditor = useAllowed("auditor");
  const show = params.get("show") ?? "";
  const group = params.get("group") ?? "";
  const { data, error } = useEvents({ before, news: news[show], group });
  const filter: EventFilter = { words: params.get("q") ?? "", open: show === "open" };
  const set = (name: string, value: string) => {
    setBefore(0);
    setParams(
      (now) => {
        if (value) now.set(name, value);
        else now.delete(name);
        return now;
      },
      { replace: true },
    );
  };
  const found = findEvents(data ?? [], filter);
  return (
    <Page
      title="Event log"
      about={
        <>
          A problem is one entry, from its start to its end. News is what changed. F12 keeps 5,000 of each, for 180
          days.
          {auditor && (
            <>
              {" "}
              Who did something is in the{" "}
              <Link href="/audit" className="link">
                audit log
              </Link>
              .
            </>
          )}
        </>
      }
      action={
        <Button disabled={found.length === 0} onClick={() => saveText(toLines(found), "f12-events.jsonl")}>
          Download
        </Button>
      }
    >
      <div className="frame flex flex-wrap gap-2 p-3">
        <Input
          type="search"
          aria-label="Search events"
          placeholder="Search by name, code or text"
          className="min-w-56 flex-1"
          value={filter.words}
          onChange={(e) => set("q", e.target.value)}
        />
        <Select
          aria-label="Show"
          className="w-auto"
          options={shows}
          value={show}
          onChange={(value) => set("show", value)}
        />
        <Select
          aria-label="Kind"
          className="w-auto"
          options={groups}
          value={group}
          onChange={(value) => set("group", value)}
        />
      </div>
      {!data && (error ? <Failure error={error} /> : <Loading />)}
      {data?.length === 0 && before === 0 && (
        <Empty title={show === "" || show === "news" ? "Nothing has happened yet" : "No problems"}>
          {show === "" || show === "news"
            ? "Problems are listed here, such as a site without a server, a certificate about to expire or a full disk. So is news: a new version, a host that takes over, published settings or a renewed certificate."
            : "That is good. F12 looks at sites, servers, certificates, hosts and itself every half minute."}
        </Empty>
      )}
      {data && data.length > 0 && found.length === 0 && <p className="text-muted">No event on this page matches.</p>}
      {found.length > 0 && <List events={found} />}
      <div className="flex gap-2">
        {before > 0 && <Button onClick={() => setBefore(0)}>Newest</Button>}
        {data?.length === pageSize && <Button onClick={() => setBefore(data.at(-1)?.id ?? 0)}>Older</Button>}
      </div>
    </Page>
  );
}

const List = ({ events }: { events: FlowEvent[] }) => (
  <Table head={["State", "Started", "Lasted", "What happened", "Code"]}>
    {events.map((e) => {
      const page = pageOf(e);
      const open = e.endedAt === 0;
      return (
        <tr key={e.id}>
          <td className="whitespace-nowrap">
            <State state={shapeOf(e)}>{wordOf(e)}</State>
          </td>
          <td className="whitespace-nowrap">{when(e.startedAt)}</td>
          <td className="whitespace-nowrap">
            {e.severity === "info"
              ? ""
              : open
                ? `${lasting(Date.now() / 1000 - e.startedAt)} so far`
                : lasting(e.endedAt - e.startedAt)}
          </td>
          <td className="min-w-72">
            {page ? (
              <Link href={page} className="hover:link">
                {e.message}
              </Link>
            ) : (
              e.message
            )}
          </td>
          <td>
            <code className="text-muted">{e.code}</code>
          </td>
        </tr>
      );
    })}
  </Table>
);
