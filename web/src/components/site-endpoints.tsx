// Which list of endpoints a site has, what happens to everything else, and whether F12 learns from its traffic.
import { Link } from "wouter";
import type { SiteWAF } from "@/api/model";
import { useDraft } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { Field } from "./form";
import { Card } from "./layout";
import { ListInput } from "./list-input";
import { Select, Switch } from "./ui/controls";

const rest = [
  ["watch", "Only report"],
  ["block", "Refuse"],
] as const;
const about = {
  watch: "Requests that do not fit the list still reach the app. You find them under Attacks.",
  block: "Requests that do not fit the list never reach the app, except at endpoints that are still learning.",
};
const home = ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"];

type Props = { id: string; waf: SiteWAF; change: (part: Partial<SiteWAF>) => void };

export function SiteEndpoints({ id, waf, change }: Props) {
  const lists = useDraft().data?.endpoints ?? [];
  const auditor = useAllowed("auditor");
  const recording = waf.recordFrom !== undefined;
  const choose = (endpointsId: string) =>
    change(
      endpointsId
        ? { endpointsId, endpoints: waf.endpoints ?? "watch" }
        : { endpointsId: undefined, endpoints: undefined },
    );
  return (
    <Card id="endpoints" title="Endpoints">
      <p className="mb-4 max-w-prose text-muted">
        The attack filter looks for what is bad. A list of endpoints says what is good, and works in addition: which
        addresses the app answers to, with which parameters and content.
      </p>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="List"
          name="endpointsId"
          help={
            <Link href={waf.endpointsId ? `/endpoints/${waf.endpointsId}` : "/endpoints"} className="link">
              {waf.endpointsId ? "Open this list" : "All lists, import and ready-made ones"}
            </Link>
          }
        >
          {(c) => (
            <Select
              {...c}
              options={[["", "None: every address reaches the app"], ...lists.map((l) => [l.id, l.body.name] as const)]}
              value={waf.endpointsId ?? ""}
              onChange={choose}
            />
          )}
        </Field>
        {waf.endpointsId && (
          <Field label="Everything that does not fit" name="endpoints" help={about[waf.endpoints ?? "watch"]}>
            {(c) => (
              <Select
                {...c}
                options={rest}
                value={waf.endpoints ?? "watch"}
                onChange={(v) => change({ endpoints: v as SiteWAF["endpoints"] })}
              />
            )}
          </Field>
        )}
      </div>
      <div className="mt-4 border-t pt-2">
        <Switch
          id="record"
          label="Suggest endpoints from traffic"
          checked={recording}
          onChange={(on) => change({ recordFrom: on ? home : undefined })}
        >
          F12 notes addresses, names of parameters, their types and lengths. It never notes a value. Switch it off when
          the list is complete.
        </Switch>
        {recording && (
          <Field
            label="Learn only from these networks"
            name="recordFrom"
            help="Anybody else could teach F12 what an attack needs. Enter networks of people you trust, or their addresses."
          >
            {(c) => <ListInput {...c} value={waf.recordFrom ?? []} onChange={(recordFrom) => change({ recordFrom })} />}
          </Field>
        )}
        {auditor && (recording || waf.endpointsId) && (
          <p className="mt-3">
            <Link href={`/endpoints/learned/${id}`} className="link">
              Open the suggestions
            </Link>
          </p>
        )}
      </div>
    </Card>
  );
}
