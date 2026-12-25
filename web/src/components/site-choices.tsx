// What a site uses from elsewhere. Each can be added on the spot.
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import { TLSFields } from "@/pages/tls";
import { Field } from "./form";
import { QuickObject } from "./quick-object";
import { QuickPool } from "./quick-pool";
import { QuickRewrite } from "./quick-rewrite";
import { SelectOrAdd } from "./select-or-add";

export const named = (objects: { id: string; body: { name: string } }[], none: string) =>
  [["", none] as const, ...objects.map((o) => [o.id, o.body.name] as const)] as const;

type Props = { site: Site; draft: Draft; change: (part: Partial<Site>) => void };

export function SiteChoices({ site, draft, change }: Props) {
  const http = site.kind === "http";
  const text = (key: keyof Site) => (value: string) => change({ [key]: value || undefined });
  return (
    <>
      <Field label="Pool" name="poolId" help="Where requests go when no rule says otherwise.">
        {(c) => (
          <SelectOrAdd
            {...c}
            what="pool"
            dialog={(props) => <QuickPool {...props} name={site.name} monitors={named(draft.monitors, "None")} />}
            options={named(draft.pools, "Choose a pool")}
            value={site.poolId}
            onChange={(poolId) => change({ poolId })}
          />
        )}
      </Field>
      {http && (
        <>
          <Field
            label="Host rewrite"
            name="rewriteId"
            help="Only for apps that insist on a name other than the one visitors use."
          >
            {(c) => (
              <SelectOrAdd
                {...c}
                what="host rewrite"
                dialog={(props) => <QuickRewrite {...props} hosts={site.hostnames} />}
                options={named(draft.rewrites, "None")}
                value={site.rewriteId ?? ""}
                onChange={text("rewriteId")}
              />
            )}
          </Field>
          <Field label="TLS profile" name="tlsId">
            {(c) => (
              <SelectOrAdd
                {...c}
                what="TLS profile"
                dialog={(props) => (
                  <QuickObject kind="tls" what="TLS profile" {...props}>
                    {(body, change) => <TLSFields body={body} change={change} />}
                  </QuickObject>
                )}
                options={named(draft.tls, "F12 default (TLS 1.2 and later)")}
                value={site.tlsId ?? ""}
                onChange={text("tlsId")}
              />
            )}
          </Field>
        </>
      )}
    </>
  );
}
