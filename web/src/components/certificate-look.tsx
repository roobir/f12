// The dialog that looks into a stored certificate: its content, its sites, and what visitors really get.
import { type Served, useCertificate, useServed } from "@/api/certificates";
import type { Certificate } from "@/api/types";
import { count } from "@/lib/utils";
import { CertificateFacts } from "./certificate-facts";
import { Failure } from "./form";
import { Loading } from "./layout";
import { State } from "./state";

export function CertificateLook({ id }: { id: string }) {
  const { data, error } = useCertificate(id);
  if (!data) return error ? <Failure error={error} /> : <Loading />;
  return (
    <div className="grid gap-6">
      <CertificateFacts chain={data.chain} />
      <UsedBy sites={data.sites} />
      {data.sites.length > 0 && <Shown id={id} />}
    </div>
  );
}

export const UsedBy = ({ sites }: { sites: Certificate["sites"] }) => (
  <section>
    <h3 className="mb-1 font-medium">Sites</h3>
    {sites.length > 0 ? (
      <p>Its names fit {sites.map((s) => s.name).join(", ")}.</p>
    ) : (
      <State state="draining">No live site has a name that fits this certificate.</State>
    )}
  </section>
);

const problems: Record<string, string> = {
  other: "Another certificate",
  none: "No certificate: nothing answers there",
};

/** One line per host, and one for each name where a visitor does not get this certificate. */
function Shown({ id }: { id: string }) {
  const { data, error, dataUpdatedAt } = useServed(id);
  const list = data ?? [];
  const late = dataUpdatedAt - firstAsked(id) > 12_000;
  const wrong = list.filter((s) => s.state in problems);
  return (
    <section>
      <h3 className="mb-1 font-medium">What visitors get now</h3>
      <p className="mb-2 text-[13px] text-muted">
        Every host connects to its own proxy, as a visitor does, and compares the fingerprint.
      </p>
      {error && <Failure error={error} />}
      <ul className="rounded-md border">
        {[...new Set(list.map((s) => s.host))].map((host) => (
          <li key={host} className="flex flex-wrap justify-between gap-x-4 border-t px-3 py-2 first:border-t-0">
            <span>{host || "This host"}</span>
            <Verdict of={list.filter((s) => s.host === host)} late={late} />
          </li>
        ))}
      </ul>
      {wrong.length > 0 && (
        <>
          <ul className="mt-2 max-h-52 overflow-y-auto rounded-md border border-stop">
            {wrong.map((s) => (
              <li key={`${s.host} ${s.name}`} className="border-t px-3 py-2 first:border-t-0">
                <code className="break-all">{s.name}</code>{" "}
                <span className="text-muted">
                  on {s.host || "this host"}: {problems[s.state]}
                </span>
              </li>
            ))}
          </ul>
          <p className="mt-2 text-[13px] text-muted">
            Another certificate with the same name comes first there, or the host has not taken over the newest one yet.
          </p>
        </>
      )}
    </section>
  );
}

function Verdict({ of: names, late }: { of: Served[]; late: boolean }) {
  const same = names.filter((s) => s.state === "same").length;
  if (names.some((s) => s.state === "waiting"))
    return <State state="unknown">{late ? "No answer: an older F12 cannot say" : "Asking..."}</State>;
  if (same === names.length) return <State state="healthy">This certificate, for {count(names.length, "name")}</State>;
  return (
    <State state="failed">
      This certificate for {same} of {count(names.length, "name")}
    </State>
  );
}

const asked = new Map<string, number>();
/** When someone first looked at this certificate. An old host never answers, and that takes a while to know. */
function firstAsked(id: string): number {
  const at = asked.get(id) ?? Date.now();
  asked.set(id, at);
  return at;
}
