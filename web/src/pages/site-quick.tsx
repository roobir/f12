// Quick mode's only form: a hostname and where its traffic goes.
import { useState } from "react";
import { useLocation } from "wouter";
import { saveDraft, useAction, useDraft } from "@/api/queries";
import { Coverage } from "@/components/coverage";
import { Actions } from "@/components/editor";
import { Field, Form } from "@/components/form";
import { Card, Page } from "@/components/layout";
import { SiteAttacks } from "@/components/site-attacks";
import { FilterMode } from "@/components/site-filter";
import { SiteMap } from "@/components/site-map";
import { SitePerformance } from "@/components/site-performance";
import { Input, Switch } from "@/components/ui/controls";
import { type Parts, parseTarget, type QuickSite, suggestsRewrite, toObjects } from "@/lib/quick";

const blank: QuickSite = {
  host: "",
  target: "",
  rewrite: false,
  verify: true,
  allowHttp: false,
  enabled: true,
  filter: "learn",
};

export function QuickSiteForm({ existing }: { existing?: { form: QuickSite; parts: Parts } }) {
  const [form, setForm] = useState(existing?.form ?? blank);
  // Until the switch is touched on a new site, it follows what the addresses suggest.
  const [rewriteChosen, setRewriteChosen] = useState(existing !== undefined);
  const [, go] = useLocation();
  const saving = useAction(saveDraft);
  const draft = useDraft().data;
  const change = (part: Partial<QuickSite>) => {
    const next = { ...form, ...part };
    if (!rewriteChosen && !("rewrite" in part)) next.rewrite = suggestsRewrite(next.host, parseTarget(next.target));
    setForm(next);
  };
  const target = parseTarget(form.target);
  const invalid = form.target !== "" && !target;
  const done = { onSuccess: () => go("/sites") };
  const save = () =>
    target &&
    draft &&
    form.host &&
    saving.mutate(toObjects(form, target, draft?.monitors ?? [], existing?.parts), done);
  const remove = () => {
    if (!existing) return;
    const { site, pool, rewrite } = existing.parts;
    saving.mutate({ save: [], remove: rewrite ? [site, pool, rewrite] : [site, pool] }, done);
  };
  return (
    <Page title={existing ? existing.form.host : "Add site"}>
      {existing && draft && <SiteMap site={existing.parts.site.body} draft={draft} settings={false} />}
      {existing && <SitePerformance id={existing.parts.site.id} />}
      <Form onSubmit={save} error={saving.error}>
        <Card>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label="Hostname" name="hostnames" help={<Coverage host={form.host} />}>
              {(c) => (
                <Input
                  {...c}
                  mono
                  value={form.host}
                  onChange={(e) => change({ host: e.target.value.trim().toLowerCase() })}
                  placeholder="app.example.com"
                  autoFocus={!existing}
                  required
                />
              )}
            </Field>
            <Field
              label="Send traffic to"
              name="members"
              help={
                invalid
                  ? "Enter an address without a path, such as http://192.168.1.20:8080."
                  : "The address of the app, as F12 can reach it."
              }
            >
              {(c) => (
                <Input
                  {...c}
                  mono
                  aria-invalid={invalid || c["aria-invalid"]}
                  value={form.target}
                  onChange={(e) => change({ target: e.target.value })}
                  placeholder="http://192.168.1.20:8080"
                  required
                />
              )}
            </Field>
            <FilterMode mode={form.filter} onChange={(filter) => change({ filter })} />
          </div>
          <div className="mt-5">
            <Switch
              id="rewrite"
              label="Rewrite the hostname"
              checked={form.rewrite}
              onChange={(rewrite) => {
                setRewriteChosen(true);
                change({ rewrite });
              }}
            >
              {form.rewrite && target ? (
                <>
                  The app sees <code>{target.host}</code>. Redirects and cookies are changed back for the visitor.
                </>
              ) : (
                "For apps that only answer to their own name."
              )}
            </Switch>
            {target?.secure && (
              <Switch
                id="verify"
                label="Check the app's certificate"
                checked={form.verify}
                onChange={(verify) => change({ verify })}
              >
                Turn this off if the app uses a self-signed certificate.
              </Switch>
            )}
            <Switch
              id="plain"
              label="Allow plain HTTP"
              checked={form.allowHttp}
              onChange={(allowHttp) => change({ allowHttp })}
            >
              When off, visitors who use http:// are sent to https://.
            </Switch>
            {existing && (
              <Switch
                id="enabled"
                label="Site is on"
                checked={form.enabled}
                onChange={(enabled) => change({ enabled })}
              >
                When off, the hostname is not served.
              </Switch>
            )}
          </div>
        </Card>
        <Actions what="site" home="/sites" usedBy={[]} editor={{ isNew: !existing, busy: saving.isPending, remove }} />
      </Form>
      {existing && <SiteAttacks site={existing.parts.site} />}
    </Page>
  );
}
