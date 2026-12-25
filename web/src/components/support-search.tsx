// Finds out why a visitor was kept out, by the support ID they pass on. The ID is in the address, so a colleague can open it.
import { useState } from "react";
import { useSearchParams } from "wouter";
import type { Stored } from "@/api/model";
import { useAttackById } from "@/api/queries";
import { readSupportId } from "@/lib/support-id";
import { AttackRow } from "./attack-row";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";

export function SupportSearch({ sites }: { sites: Stored<"sites">[] }) {
  const [params, setParams] = useSearchParams();
  const asked = params.get("id") ?? "";
  const go = (id: string) => setParams(id ? { id } : {});
  return (
    <Card title="Find a support ID">
      <Search key={asked} asked={asked} go={go} />
      {asked && <Answer asked={asked} sites={sites} />}
    </Card>
  );
}

function Search({ asked, go }: { asked: string; go: (id: string) => void }) {
  const [typed, setTyped] = useState(asked);
  return (
    <form
      className="flex flex-wrap gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        go(typed.trim());
      }}
    >
      <Input
        type="search"
        mono
        className="max-w-xl min-w-56 flex-1"
        aria-label="Support ID"
        placeholder="The ID on the page that the visitor got"
        value={typed}
        onChange={(e) => setTyped(e.target.value)}
      />
      <Button type="submit">Find</Button>
      {asked && (
        <Button look="quiet" onClick={() => go("")}>
          Clear
        </Button>
      )}
    </form>
  );
}

function Answer({ asked, sites }: { asked: string; sites: Stored<"sites">[] }) {
  const read = readSupportId(asked);
  const { data: events, error } = useAttackById(read && !read.reason ? read.id : "");
  const say = (text: string) => (
    <p role="status" className="mt-4">
      {text}
    </p>
  );
  if (!read)
    return say("This is not a support ID. It has 36 characters, with one letter and a dash before some of them.");
  if (read.reason) return say(`${read.reason} F12 does not store such requests one by one.`);
  if (error) return <Failure error={error} />;
  if (!events) return <Loading />;
  if (events.length === 0)
    return say("F12 has no request with this ID. It keeps them for 30 days, and a new one arrives within seconds.");
  return (
    <ul className="mt-4 rounded-md border">
      {events.map((e) => (
        <AttackRow key={e.id} event={e} site={sites.find((s) => s.id === e.site)} open />
      ))}
    </ul>
  );
}
