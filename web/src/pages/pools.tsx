// The list of pools with the state of their members.
import { sentence } from "@/api/client";
import { useLive } from "@/api/live";
import type { Pool } from "@/api/model";
import { ObjectList } from "@/components/object-list";
import { State } from "@/components/state";
import { usesPool } from "@/lib/quick";
import { liveMember, memberState, stateNames, whyFailed } from "@/lib/site-view";
import { algorithms } from "./pool-options";

export const Pools = () => (
  <ObjectList
    kind="pools"
    title="Pools"
    what="pool"
    about="A pool is a group of servers that run the same app. F12 spreads requests over its healthy members."
    head={["Method", "Members", "Used by"]}
    cells={(pool, draft) => [
      algorithms.find(([value]) => value === pool.algorithm)?.[1],
      <Members key="members" pool={pool} />,
      draft.sites
        .filter((s) => usesPool(s.body, pool.id))
        .map((s) => s.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

function Members({ pool }: { pool: Pool }) {
  const reported = useLive()?.pools?.[pool.id] ?? [];
  return (
    <ul>
      {pool.members.map((m) => {
        const live = liveMember(m, reported);
        const [state, why] = [memberState(m.state, live), whyFailed(live)];
        return (
          <li key={`${m.address}:${m.port}`}>
            <State state={state}>
              <code>
                {m.address}:{m.port}
              </code>{" "}
              <span className="text-muted">
                {stateNames[state]}
                {live && live.active > 0 && `, ${live.active} active`}
              </span>
            </State>
            {why && <span className="block pl-5 text-[13px] text-stop">{sentence(why)}</span>}
          </li>
        );
      })}
    </ul>
  );
}
