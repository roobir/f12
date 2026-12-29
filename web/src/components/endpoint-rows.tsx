// The endpoints of a list. Their order does not matter: the most specific path decides.
import { useState } from "react";
import type { Endpoint, EndpointList } from "@/api/endpoints";
import { matches, newEndpoint, summary } from "@/lib/endpoints";
import { count } from "@/lib/utils";
import { EndpointFields } from "./endpoint-fields";
import { Card } from "./layout";
import { State } from "./state";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

type Props = { list: EndpointList; onChange: (endpoints: Endpoint[]) => void };

const shown = 100;

export function EndpointRows({ list, onChange }: Props) {
  const all = list.endpoints;
  const [open, setOpen] = useState<number | null>(null);
  // Fields keep what was typed, so rows that move to another place have to start again.
  const [round, setRound] = useState(0);
  const [typed, setTyped] = useState("");
  const [limit, setLimit] = useState(shown);
  const found = all.map((e, i) => [e, i] as const).filter(([e, i]) => i === open || matches(e, typed));
  const learning = all.filter((e) => e.learning).length;
  const setAll = (value: boolean) => onChange(all.map((e) => ({ ...e, learning: value || undefined })));
  const add = () => {
    onChange([newEndpoint(), ...all]);
    setTyped("");
    setOpen(0);
    setRound(round + 1);
  };
  return (
    <Card title="Endpoints" action={<Button onClick={add}>Add endpoint</Button>}>
      <p className="mb-4 max-w-prose text-muted">
        The most specific path decides, so the order does not matter: /users/me comes before /users/{"{id}"}, and that
        before /users/*. An endpoint that is learning only reports what does not fit.
      </p>
      {all.length > 0 && (
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <Input
            type="search"
            aria-label="Search endpoints"
            placeholder="Search by path or method"
            className="mr-auto max-w-xs"
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
          />
          <span role="status" className="text-[13px] text-muted">
            {learning} of {all.length} learning
          </span>
          {learning > 0 && <Button onClick={() => setAll(false)}>Stop learning on all</Button>}
          {learning < all.length && <Button onClick={() => setAll(true)}>Learn on all</Button>}
        </div>
      )}
      <ul className="grid gap-2">
        {found.slice(0, limit).map(([e, i]) => (
          <li key={`${round} ${i}`} className="rounded-lg border">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
              <button
                type="button"
                aria-expanded={open === i}
                onClick={() => setOpen(open === i ? null : i)}
                className="mr-auto min-w-0 flex-1 basis-60 text-left"
              >
                <span className="font-mono text-[13px] break-all">
                  <span className="text-muted">{e.methods.join(" ") || "No method"}</span> {e.path}
                </span>
                <span className="block text-[13px] break-words text-muted">{e.about || summary(e)}</span>
              </button>
              <State state={e.learning ? "unknown" : "healthy"}>{e.learning ? "Learning" : "In force"}</State>
              <Button
                look="quiet"
                aria-label={`Remove ${e.methods.join(" ")} ${e.path}`}
                onClick={() => {
                  onChange(all.toSpliced(i, 1));
                  setOpen(null);
                  setRound(round + 1);
                }}
              >
                Remove
              </Button>
            </div>
            {open === i && (
              <div className="border-t p-4">
                <EndpointFields
                  id={`endpoint-${i}`}
                  endpoint={e}
                  schemas={Object.keys(list.schemas ?? {})}
                  change={(more) => onChange(all.with(i, { ...e, ...more }))}
                />
              </div>
            )}
          </li>
        ))}
      </ul>
      {found.length > limit && (
        <Button className="mt-3" onClick={() => setLimit(limit + shown)}>
          Show more of {count(found.length, "endpoint")}
        </Button>
      )}
      {all.length > 0 && found.length === 0 && <p className="text-muted">No endpoint has this in its path.</p>}
    </Card>
  );
}
