// Enterprise mode: every setting of a site.
import { useEffect } from "react";
import { Coverage } from "@/components/coverage";
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ListInput } from "@/components/list-input";
import { RuleList } from "@/components/rules";
import { SiteAccess } from "@/components/site-access";
import { SiteAttacks } from "@/components/site-attacks";
import { named, SiteChoices } from "@/components/site-choices";
import { SiteEndpoints } from "@/components/site-endpoints";
import { SiteFilter } from "@/components/site-filter";
import { SiteGroups } from "@/components/site-groups";
import { SiteMap } from "@/components/site-map";
import { SitePerformance } from "@/components/site-performance";
import { SiteScripts } from "@/components/site-scripts";
import { SiteSignIn } from "@/components/site-sign-in";
import { Input, Select } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";

const kinds = [
  ["http", "Website (HTTP and HTTPS)"],
  ["passthrough", "Encrypted pass-through (F12 does not decrypt)"],
  ["tcp", "Plain TCP port"],
] as const;

export const SiteEditor = ({ id }: { id: string }) => (
  <EditorPage what="site" home="/sites" editor={useEditor("sites", id, "/sites")}>
    {(editor) => <Fields editor={editor} />}
  </EditorPage>
);

function Fields({ editor }: { editor: Editor<"sites"> }) {
  const { body: site, change, draft } = editor;
  const http = site.kind === "http";
  // A link to one of the settings, such as #filter, arrives before they are there.
  useEffect(() => {
    if (window.location.hash) document.getElementById(window.location.hash.slice(1))?.scrollIntoView?.();
  }, []);
  // Only what F12 decrypts can be filtered or counted.
  const changeKind = (kind: string) =>
    change({
      kind,
      ...(kind !== "http" && {
        waf: { ...site.waf, mode: "" },
        limit: undefined,
        signIn: undefined,
        scriptIds: undefined,
      }),
    });
  return (
    <>
      {site.poolId && <SiteMap site={site} draft={draft} settings />}
      {http && !editor.isNew && <SitePerformance id={site.id} />}
      <Card title="General">
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Name" name="name">
            {(c) => <Input {...c} value={site.name} onChange={(e) => change({ name: e.target.value })} required />}
          </Field>
          <Field label="Type" name="kind">
            {(c) => <Select {...c} options={kinds} value={site.kind} onChange={changeKind} />}
          </Field>
          {site.kind === "tcp" ? (
            <Field label="Listening port" name="port" help="1024 to 65535. Publish the same port on the container.">
              {(c) => (
                <Input
                  {...c}
                  type="number"
                  value={site.port ?? ""}
                  onChange={(e) => change({ port: Number(e.target.value) })}
                />
              )}
            </Field>
          ) : (
            <Field
              label="Hostnames"
              name="hostnames"
              help={
                site.hostnames[0] && http ? (
                  <Coverage host={site.hostnames[0]} />
                ) : (
                  "One per line. *.example.com is allowed."
                )
              }
            >
              {(c) => (
                <ListInput
                  {...c}
                  value={site.hostnames}
                  onChange={(hostnames) => change({ hostnames: hostnames.map((h) => h.toLowerCase()) })}
                />
              )}
            </Field>
          )}
          <SiteChoices site={site} draft={draft} change={change} />
        </div>
      </Card>
      <SiteAccess site={site} crowdSec={Boolean(draft.settings[0]?.body.crowdSec?.mode)} change={change} />
      {http && (
        <SiteSignIn
          site={site}
          providers={named(draft.identity, "Nothing, the site is open")}
          port={draft.settings[0]?.body.publicHttpsPort ?? 443}
          change={change}
        />
      )}
      {http && <SiteFilter site={site} profiles={named(draft.waf, "F12 default (level 1)")} change={change} />}
      {http && site.waf.mode !== "" && (
        <SiteEndpoints id={site.id} waf={site.waf} change={(part) => change({ waf: { ...site.waf, ...part } })} />
      )}
      {http && editor.stored && <SiteAttacks site={editor.stored} unsaved={editor.unsaved} />}
      <SiteGroups site={site} change={change} />
      {http && (
        <RuleList
          rules={site.rules}
          pools={named(draft.pools, "Choose a pool")}
          signIn={site.signIn !== undefined}
          onChange={(rules) => change({ rules })}
        />
      )}
      {http && <SiteScripts site={site} draft={draft} change={change} />}
    </>
  );
}
