// How F12 connects to the members of a pool.
import type { Pool } from "@/api/model";
import { Field } from "./form";
import type { PartProps } from "./pool-persistence";
import { Input, Switch, Textarea } from "./ui/controls";

/** How F12 talks to the members: encryption, protocol and limits. */
export function PoolConnection({ pool, change }: PartProps) {
  const { upstreamTls: tls, limits, outlier } = pool;
  const setTLS = (part: Partial<Pool["upstreamTls"]>) => change({ upstreamTls: { ...tls, ...part } });
  const limit = (label: string, key: keyof Pool["limits"]) => (
    <Field label={label} name="limits" help="0 uses Envoy's default.">
      {(c) => (
        <Input
          {...c}
          type="number"
          min={0}
          value={limits[key]}
          onChange={(e) => change({ limits: { ...limits, [key]: Number(e.target.value) } })}
        />
      )}
    </Field>
  );
  return (
    <>
      <Switch id="tls" label="Use HTTPS" checked={tls.enabled} onChange={(enabled) => setTLS({ enabled })} />
      {tls.enabled && (
        <>
          <Switch
            id="verify"
            label="Check the members' certificates"
            checked={tls.verify}
            onChange={(verify) => setTLS({ verify })}
          >
            Turn this off only for self-signed certificates that you cannot add below.
          </Switch>
          <div className="grid gap-5 border-t py-4 sm:grid-cols-2">
            <Field
              label="Server name"
              name="upstreamTls"
              help="Empty uses the hostname of the request, after any rewrite."
            >
              {(c) => (
                <Input
                  {...c}
                  mono
                  value={tls.sni ?? ""}
                  onChange={(e) => setTLS({ sni: e.target.value || undefined })}
                />
              )}
            </Field>
            <Field label="Trusted CA (PEM)" help="Empty trusts the public certificate authorities.">
              {(c) => (
                <Textarea
                  {...c}
                  mono
                  value={tls.caPem ?? ""}
                  onChange={(e) => setTLS({ caPem: e.target.value || undefined })}
                />
              )}
            </Field>
          </div>
        </>
      )}
      <Switch id="http2" label="HTTP/2" checked={pool.http2} onChange={(http2) => change({ http2 })}>
        Needed for gRPC apps.
      </Switch>
      <Switch
        id="outlier"
        label="Skip members that return errors"
        checked={outlier.enabled}
        onChange={(enabled) => change({ outlier: { ...outlier, enabled } })}
      >
        After {outlier.errors} failed requests in a row a member gets a break of {outlier.ejectSecs} seconds.
      </Switch>
      <div className="grid gap-5 border-t pt-4 sm:grid-cols-2 lg:grid-cols-4">
        {limit("Maximum connections", "maxConnections")}
        {limit("Maximum waiting requests", "maxPending")}
        {limit("Maximum retries", "maxRetries")}
        {limit("Connect timeout (seconds)", "connectTimeoutSecs")}
      </div>
    </>
  );
}
