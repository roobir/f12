// Who CrowdSec kept out, or would have kept out while F12 is only watching.
import { useSearchParams } from "wouter";
import { listedPage, useListed, useListedCounts } from "@/api/listed";
import type { Stored } from "@/api/model";
import { useHosts, useStatus } from "@/api/queries";
import { count } from "@/lib/utils";
import { AddressCheck } from "./address-check";
import { Failure } from "./form";
import { Card, Loading } from "./layout";
import { columns, ListedRow } from "./listed-row";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

export function ListedVisitors({ sites, on }: { sites: Stored<"sites">[]; on: boolean }) {
  // In the address, so that a site can lead here.
  const [params, setParams] = useSearchParams();
  const filter = {
    site: params.get("site") ?? "",
    address: params.get("address") ?? "",
    offset: Number(params.get("offset") ?? 0),
  };
  const set = (part: Partial<typeof filter>) =>
    setParams(
      (now) => {
        for (const [name, value] of Object.entries({ offset: 0, ...part }))
          value ? now.set(name, String(value)) : now.delete(name);
        return now;
      },
      { replace: true },
    );
  const { data: visitors, error } = useListed(filter);
  const names = [["", "All sites"] as const, ...sites.map((s) => [s.id, s.body.name] as const)];
  const nameOf = (id: string) => sites.find((s) => s.id === id)?.body.name ?? "Deleted site";
  return (
    <div id="visitors" className="scroll-mt-4">
      <Card title="Who CrowdSec kept out">
        <Summary />
        {on && <AddressCheck />}
        <div className="my-4 flex flex-wrap items-end gap-3">
          <Select
            className="w-full sm:w-56"
            aria-label="Site"
            options={names}
            value={filter.site}
            onChange={(site) => set({ site })}
          />
          <form
            key={filter.address}
            className="flex gap-2"
            onSubmit={(event) => {
              event.preventDefault();
              set({ address: String(new FormData(event.currentTarget).get("address") ?? "").trim() });
            }}
          >
            <Input
              name="address"
              type="search"
              mono
              aria-label="Only this address"
              placeholder="Any address"
              defaultValue={filter.address}
            />
            <Button type="submit">Filter</Button>
          </form>
        </div>
        {error && <Failure error={error} />}
        {!visitors && !error && <Loading />}
        {visitors?.length === 0 && <p className="text-muted">Nobody yet.</p>}
        {visitors && visitors.length > 0 && (
          <div className="rounded-md border">
            <div aria-hidden="true" className={`label hidden gap-x-4 border-b px-3 py-2 @3xl:grid ${columns}`}>
              <span>Last</span>
              <span>Address</span>
              <span>Site</span>
              <span>Requests</span>
              <span>Why it is listed</span>
            </div>
            <ul>
              {visitors.map((v) => (
                <ListedRow key={`${v.site} ${v.client}`} visitor={v} site={nameOf(v.site)} />
              ))}
            </ul>
          </div>
        )}
        <div className="mt-3 flex gap-2 empty:hidden">
          {filter.offset > 0 && <Button onClick={() => set({ offset: 0 })}>Newest</Button>}
          {visitors?.length === listedPage && (
            <Button onClick={() => set({ offset: filter.offset + listedPage })}>Older</Button>
          )}
        </div>
        <p className="mt-3 text-[13px] text-muted">
          Kept for 30 days. Sites of the type TCP or TLS passthrough are not covered by CrowdSec. <OlderHosts />
        </p>
      </Card>
    </div>
  );
}

function Summary() {
  const counts = useListedCounts().data;
  if (!counts) return null;
  const sum = (kind: "blocked" | "watched") => counts.sites.reduce((all, s) => all + s[kind], 0);
  const [blocked, watched] = [sum("blocked"), sum("watched")];
  if (blocked + watched === 0)
    return <p className="mb-4 text-muted">No requests from listed addresses in the last 24 hours.</p>;
  return (
    <p className="mb-4 text-muted">
      In the last 24 hours, {count(counts.addresses, "listed address", "listed addresses")} came.{" "}
      {blocked > 0 && `${count(blocked, "request")} got an error page instead of a site. `}
      {watched > 0 && (
        <>
          {count(watched, "request")} <strong className="font-semibold text-text">would have been blocked</strong>, but
          got in, because CrowdSec was on Watching. If nobody you know is in this list, it is safe to change to
          Blocking.
        </>
      )}
    </p>
  );
}

/** A host with an older version blocks as well, but does not report whom. */
function OlderHosts() {
  const version = useStatus().data?.version;
  const old = (useHosts().data?.hosts ?? []).filter((h) => version && h.version && h.version !== version);
  if (old.length === 0) return null;
  return <>Hosts with another version may report nothing: {old.map((h) => h.name).join(", ")}.</>;
}
