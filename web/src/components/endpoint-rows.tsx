// The endpoints of a list. Their order does not matter: the most specific path decides.
import { useState } from "react";
import type { Endpoint, EndpointList } from "@/api/endpoints";
import { arrange, type Open, putBack, type Row } from "@/lib/endpoint-order";
import { newEndpoint } from "@/lib/endpoints";
import { count } from "@/lib/utils";
import { EndpointRow } from "./endpoint-row";
import { ChosenEndpoints, FindEndpoints, type View } from "./endpoint-tools";
import { Card } from "./layout";
import { Button } from "./ui/button";

type Props = { list: EndpointList; onChange: (endpoints: Endpoint[]) => void };

const page = 100;

export function EndpointRows({ list, onChange }: Props) {
  const all = list.endpoints;
  const [open, setOpen] = useState<Open>(null);
  // Fields keep what was typed, so rows that move to another place have to start again.
  const [round, setRound] = useState(0);
  const [view, setView] = useState<View>({ typed: "", shown: "all", order: "list" });
  const [limit, setLimit] = useState(page);
  const [chosen, setChosen] = useState<ReadonlySet<number>>(new Set());
  const [removed, setRemoved] = useState<Row[]>([]);
  const found = arrange(all, view.typed, view.shown, view.order, open);
  const picked = found.filter(([, at]) => chosen.has(at)); // what is hidden is never changed

  const move = (endpoints: Endpoint[], next: Open = null, gone: Row[] = []) => {
    onChange(endpoints);
    setOpen(next);
    setRemoved(gone);
    setChosen(new Set());
    setRound(round + 1);
  };
  const insert = (e: Endpoint, at: number) => {
    move(all.toSpliced(at, 0, e), { at, was: e });
    setView({ ...view, typed: "", shown: "all" });
  };
  const remove = (rows: Row[]) => {
    const gone = new Set(rows.map(([, at]) => at));
    move(
      all.filter((_, at) => !gone.has(at)),
      null,
      rows,
    );
  };
  const changeAll = (more: Partial<Endpoint>) => {
    const some = new Set(picked.map(([, at]) => at));
    onChange(all.map((e, at) => (some.has(at) ? { ...e, ...more } : e)));
    setRound(round + 1);
  };
  const choose = (at: number, on: boolean) => {
    const next = new Set(chosen);
    if (on) next.add(at);
    else next.delete(at);
    setChosen(next);
  };

  return (
    <Card title="Endpoints" action={<Button onClick={() => insert(newEndpoint(), 0)}>Add endpoint</Button>}>
      <p className="mb-4 max-w-prose text-muted">
        The most specific path decides, so the order does not matter: /users/me comes before /users/{"{id}"}, and that
        before /users/*. An endpoint that is learning only reports what does not fit.
      </p>
      {all.length > 0 && <FindEndpoints view={view} onChange={(more) => setView({ ...view, ...more })} />}
      {removed.length > 0 && (
        <div role="status" className="mb-3 flex items-center gap-3 rounded-md bg-panel px-3 py-2">
          {count(removed.length, "endpoint")} removed.
          <Button onClick={() => move(putBack(all, removed))}>Undo</Button>
        </div>
      )}
      {found.length > 0 && (
        <ChosenEndpoints
          chosen={picked.length}
          found={found.length}
          onAll={(on) => setChosen(new Set(on ? found.map(([, at]) => at) : []))}
          change={changeAll}
          onRemove={() => remove(picked)}
        />
      )}
      <ul className="grid gap-2">
        {found.slice(0, limit).map((row) => {
          const [e, at] = row;
          return (
            <EndpointRow
              key={`${round} ${at}`}
              id={`endpoint-${at}`}
              endpoint={e}
              schemas={Object.keys(list.schemas ?? {})}
              open={open?.at === at}
              chosen={chosen.has(at)}
              onOpen={() => setOpen(open?.at === at ? null : { at, was: e })}
              onChoose={(on) => choose(at, on)}
              change={(more) => onChange(all.with(at, { ...e, ...more }))}
              onDuplicate={() => insert(structuredClone(e), at + 1)}
              onRemove={() => remove([row])}
            />
          );
        })}
      </ul>
      {found.length > limit && (
        <Button className="mt-3" onClick={() => setLimit(limit + page)}>
          Show more of {count(found.length, "endpoint")}
        </Button>
      )}
      {all.length > 0 && found.length === 0 && <p className="text-muted">No endpoint fits this search.</p>}
    </Card>
  );
}
