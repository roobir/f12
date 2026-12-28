// One listed visitor on one site: a line that opens to show the requests and what CrowdSec knows.
import { useState } from "react";
import { type Listed, useListedNow, useListedRequests } from "@/api/listed";
import { describeListing, isOneAddress } from "@/lib/listed";
import { when } from "@/lib/utils";
import { Failure } from "./form";
import { Loading } from "./layout";
import { NeverBlock } from "./never-block";

export const columns = "@3xl:grid-cols-[11.5rem_10rem_8rem_5rem_minmax(0,1fr)]";

type Props = { visitor: Listed; site: string; open?: boolean };

export function ListedRow({ visitor: v, site, open = false }: Props) {
  const [opened, setOpened] = useState(open);
  const total = v.blocked + v.watched;
  return (
    <li className="border-t first:border-t-0">
      <details open={opened} onToggle={(e) => setOpened(e.currentTarget.open)}>
        <summary
          className={`grid cursor-pointer grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-1 px-3 py-2.5 hover:bg-panel/50 ${columns}`}
        >
          <span className="text-muted @max-3xl:order-4 @max-3xl:text-right">{when(v.last / 1000)}</span>
          <code className="break-all">{v.client}</code>
          <span className="truncate @max-3xl:order-3">{site}</span>
          <span className="@max-3xl:text-right">
            <strong className="font-semibold">{total.toLocaleString("en")}</strong>
            <span className="@3xl:sr-only"> {total === 1 ? "request" : "requests"}</span>
          </span>
          <span className="@max-3xl:order-5 @max-3xl:col-span-2">{describeListing(v) ?? "Not known any more"}</span>
        </summary>
        {opened && <Details visitor={v} total={total} />}
      </details>
    </li>
  );
}

function Details({ visitor: v, total }: { visitor: Listed; total: number }) {
  const { data: requests, error } = useListedRequests(v.site, v.client);
  const now = useListedNow(v.client).data;
  const hosts = [...new Set((requests ?? []).map((r) => r.node || "the control host"))];
  const network = now?.listed ? now.network : v.network;
  return (
    <div className="grid gap-3 border-t bg-panel/40 px-3 py-3">
      <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 [&_dt]:text-muted">
        <dt>Outcome</dt>
        <dd>
          {[
            v.blocked > 0 && `${v.blocked.toLocaleString("en")} blocked`,
            v.watched > 0 && `${v.watched.toLocaleString("en")} let in, as F12 was only watching`,
          ]
            .filter(Boolean)
            .join(", ")}
        </dd>
        {now && (
          <>
            <dt>Now</dt>
            <dd>{stateNow(now)}</dd>
          </>
        )}
        {network && (
          <>
            <dt>Listed as</dt>
            <dd>
              {isOneAddress(network) ? (
                "this one address"
              ) : (
                <>
                  the network <code>{network}</code>
                </>
              )}
            </dd>
          </>
        )}
        {hosts.length > 0 && (
          <>
            <dt>Seen by</dt>
            <dd>{hosts.join(", ")}</dd>
          </>
        )}
      </dl>
      {error && <Failure error={error} />}
      {!requests && !error && <Loading />}
      {requests && requests.length > 0 && (
        <div>
          <p className="mb-1.5 font-medium">
            {requests.length < total
              ? `The last ${requests.length} of ${total.toLocaleString("en")} requests`
              : "All requests"}
          </p>
          <ul className="rounded-md border bg-card">
            {requests.map((r) => (
              <li
                key={r.request || r.at}
                className="grid gap-x-4 gap-y-0.5 border-t px-3 py-2 first:border-t-0 @3xl:grid-cols-[11.5rem_minmax(0,1fr)_auto]"
              >
                <span className="text-muted">{when(r.at / 1000)}</span>
                <code className="break-all">
                  {r.method} {r.host}
                  {r.path}
                </code>
                {/* Only who is kept out sees an ID, and it has this letter. */}
                {r.blocked && <code className="break-all text-muted">L-{r.request}</code>}
              </li>
            ))}
          </ul>
        </div>
      )}
      <NeverBlock address={v.client} />
    </div>
  );
}

export function stateNow(now: { listed: boolean; allowed: boolean; until: number }): string {
  if (now.allowed) return "never blocked, as you chose";
  return now.listed ? `listed until ${when(now.until)}, unless CrowdSec extends it` : "not listed any more";
}
