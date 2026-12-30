// Compares a list with a newer description of the same API, and takes over what somebody chooses.
import { useState } from "react";
import type { EndpointList, Imported } from "@/api/endpoints";
import { compare, type Difference, take } from "@/lib/endpoint-compare";
import { count } from "@/lib/utils";
import { ImportNotes, ReadOpenAPI } from "./read-openapi";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

const kinds = [
  ["new", "New", "Added in learning."],
  ["changed", "Changed", "Takes over what the description says, and learns again. Your own changes to these are lost."],
  ["gone", "Not in the description", "Removed from the list if you select them."],
] as const;

type Props = { list: EndpointList; onChange: (list: EndpointList) => void };

export function ImportAgain({ list, onChange }: Props) {
  const [open, setOpen] = useState(false);
  const [found, setFound] = useState<Imported | null>(null);
  const [chosen, setChosen] = useState<Difference[]>([]);
  const all = found ? compare(list, found.list) : [];
  const has = (d: Difference) => chosen.some((x) => x.key === d.key);
  const choose = (some: Difference[], on: boolean) =>
    setChosen([...chosen.filter((x) => !some.some((d) => d.key === x.key)), ...(on ? some : [])]);
  const close = () => {
    setOpen(false);
    setFound(null);
  };
  const read = (next: Imported) => {
    setFound(next);
    setChosen(compare(list, next.list).filter((d) => d.kind === "new"));
  };
  return (
    <>
      <Button onClick={() => setOpen(true)}>Compare with OpenAPI</Button>
      <Dialog
        open={open}
        onClose={close}
        title="Compare with OpenAPI"
        description="Shows what a newer description of the app has that this list does not. You choose what to take over."
      >
        {!found ? (
          <ReadOpenAPI onRead={read} />
        ) : (
          <div className="grid gap-5">
            {all.length === 0 && <p>The list has everything that the description says, and nothing else.</p>}
            {kinds.map(([kind, title, about]) => {
              const some = all.filter((d) => d.kind === kind);
              if (some.length === 0) return null;
              return (
                <fieldset key={kind}>
                  <legend className="w-full">
                    <label className="flex items-center gap-2.5 font-medium">
                      <input
                        type="checkbox"
                        checked={some.every(has)}
                        onChange={(e) => choose(some, e.target.checked)}
                      />
                      {title}: {some.length}
                    </label>
                  </legend>
                  <p className="mt-1 text-[13px] text-muted">{about}</p>
                  <ul className="mt-2 grid max-h-60 gap-1.5 overflow-y-auto rounded-md border p-3">
                    {some.map((d) => (
                      <li key={d.key}>
                        <label className="flex items-start gap-2.5">
                          <input
                            type="checkbox"
                            className="mt-1"
                            checked={has(d)}
                            onChange={(e) => choose([d], e.target.checked)}
                          />
                          <span className="min-w-0">
                            <span className="font-mono text-[13px] break-all">
                              {d.method} {d.endpoint.path}
                            </span>
                            {d.about && <span className="block text-[13px] text-muted">{d.about}</span>}
                          </span>
                        </label>
                      </li>
                    ))}
                  </ul>
                </fieldset>
              );
            })}
            <ImportNotes notes={found.notes} />
            <div>
              <Button
                look="go"
                disabled={chosen.length === 0}
                onClick={() => {
                  onChange(take(list, found.list, chosen));
                  close();
                }}
              >
                Take over {count(chosen.length, "endpoint")}
              </Button>
            </div>
          </div>
        )}
      </Dialog>
    </>
  );
}
