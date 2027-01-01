// The access settings of a site in the full editor.
import type { Site } from "@/api/model";
import { Field } from "./form";
import { Card } from "./layout";
import { LimitField } from "./limit-field";
import { ListInput } from "./list-input";
import { Input, Switch } from "./ui/controls";

type Props = { site: Site; crowdSec: boolean; change: (part: Partial<Site>) => void };

/** Who may use a site, and whether it is open at all. */
export function SiteAccess({ site, crowdSec, change }: Props) {
  const http = site.kind === "http";
  return (
    <Card id="access" title="Access">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="Allowed networks"
          name="allowFrom"
          help="One per line, such as 192.168.0.0/16. Empty allows everyone."
        >
          {(c) => <ListInput {...c} value={site.allowFrom} onChange={(allowFrom) => change({ allowFrom })} />}
        </Field>
        <Field
          label="Idle timeout (seconds)"
          name="idleSecs"
          help="Ends a request when no data flows for this long. 0 means 300."
        >
          {(c) => (
            <Input
              {...c}
              type="number"
              min={0}
              value={site.idleSecs}
              onChange={(e) => change({ idleSecs: Number(e.target.value) })}
            />
          )}
        </Field>
        {http && (
          <LimitField
            limit={site.limit}
            name="limit"
            help="More requests get “too many requests”. A page with many images can need 100. Rules can have their own limit, for example for a sign-in page."
            onChange={(limit) => change({ limit })}
          />
        )}
      </div>
      <div className="mt-4">
        <Switch id="enabled" label="Site is on" checked={site.enabled} onChange={(enabled) => change({ enabled })} />
        {http && (
          <>
            <Switch
              id="maintenance"
              label="Maintenance page"
              checked={site.maintenance}
              onChange={(maintenance) => change({ maintenance })}
            >
              Visitors see a notice instead of the site. The app gets no requests.
            </Switch>
            {crowdSec && (
              <Switch
                id="reputation"
                label="Let listed addresses in"
                checked={site.anyReputation ?? false}
                onChange={(anyReputation) => change({ anyReputation: anyReputation || undefined })}
              >
                CrowdSec does not apply to this site.
              </Switch>
            )}
            <Switch
              id="plain"
              label="Allow plain HTTP"
              checked={site.allowHttp && !site.signIn}
              disabled={!!site.signIn}
              onChange={(allowHttp) => change({ allowHttp })}
            >
              {site.signIn
                ? "Never for sites with sign-in, as others could take over a session."
                : "When off, visitors who use http:// are sent to https://."}
            </Switch>
          </>
        )}
      </div>
    </Card>
  );
}
