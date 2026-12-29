// Apps: what is normal for an app whose requests look like attacks. F12 knows some; people add their own.
import { Link, useLocation } from "wouter";
import { useBuiltInApps } from "@/api/apps";
import type { App, Stored } from "@/api/model";
import { type Draft, saveDraft, useAction, useDraft } from "@/api/queries";
import { AppParts } from "@/components/app-parts";
import { EditorPage } from "@/components/editor";
import { Failure, Field } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { ListInput } from "@/components/list-input";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/controls";
import { create } from "@/lib/defaults";
import { type Editor, useEditor } from "@/lib/editor";
import { useAllowed } from "@/lib/roles";

const usersOf = (draft: Draft, id: string): string[] =>
  draft.sites.filter((s) => s.body.waf.app === id).map((s) => s.body.name);

export function Apps() {
  const builtIn = useBuiltInApps();
  const { data: draft, error } = useDraft();
  const operator = useAllowed("operator");
  const [, go] = useLocation();
  const copy = useAction(async (app: App) => {
    const next = create("apps", { ...app, name: `${app.name} (copy)`, base: app.id });
    await saveDraft({ save: [next as Stored] });
    go(`/apps/${next.id}`);
  });
  if (!draft || !builtIn.data) {
    const failed = error ?? builtIn.error;
    return failed ? <Failure error={failed} /> : <Loading />;
  }
  return (
    <Page
      title="Apps"
      about="Some apps send normal requests that look like attacks, such as files, code or queries. An app says which parts of them the attack filter must not search. Choose it on the site."
      action={
        operator && (
          <Button asChild look="go">
            <Link href="/apps/new">Add app</Link>
          </Button>
        )
      }
    >
      <Failure error={copy.error} />
      <Card title="Your apps" flush>
        {draft.apps.length === 0 ? (
          <p className="px-5 py-6 text-muted">
            None yet. Copy one below and change it, or start from the learning report of a site: it shows what the
            filter finds in normal use.
          </p>
        ) : (
          <ul>
            {draft.apps.map(({ id, body }) => (
              <Row key={id} app={body} users={usersOf(draft, id)}>
                <Button asChild>
                  <Link href={`/apps/${id}`}>{operator ? "Edit" : "Look"}</Link>
                </Button>
              </Row>
            ))}
          </ul>
        )}
      </Card>
      <Card title="Built in" flush>
        <ul>
          {builtIn.data.map((app) => (
            <Row key={app.id} app={app} users={usersOf(draft, app.id)}>
              {operator && (
                <Button disabled={copy.isPending} onClick={() => copy.mutate(app)} aria-label={`Copy ${app.name}`}>
                  Copy
                </Button>
              )}
            </Row>
          ))}
        </ul>
      </Card>
    </Page>
  );
}

type RowProps = { app: App; users: string[]; children: React.ReactNode };

const Row = ({ app, users, children }: RowProps) => (
  <li className="flex flex-wrap items-start justify-between gap-3 border-t px-5 py-3 first:border-t-0">
    <details className="min-w-0 flex-1 basis-72">
      <summary className="cursor-pointer">
        <span className="font-medium">{app.name}</span>
        {users.length > 0 && <span className="text-muted"> Used by {users.join(", ")}</span>}
        {app.about && <span className="mt-0.5 block max-w-prose text-[13px] text-muted">{app.about}</span>}
      </summary>
      <ul className="mt-2 grid gap-1 text-[13px]">
        {app.parts.map((p) => (
          <li key={`${p.name} ${p.path}`} className="min-w-0">
            {p.name}: <code className="break-all text-muted">{p.path}</code>
          </li>
        ))}
      </ul>
    </details>
    {children}
  </li>
);

export function AppEditor({ id }: { id: string }) {
  const editor = useEditor("apps", id, "/apps");
  const users = editor && editor !== "missing" ? usersOf(editor.draft, id) : [];
  return (
    <EditorPage what="app" home="/apps" editor={editor} usedBy={users}>
      {(ready) => <AppFields {...ready} />}
    </EditorPage>
  );
}

function AppFields({ body: a, change }: Pick<Editor<"apps">, "body" | "change">) {
  return (
    <>
      <Card title="App">
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Name" name="name">
            {(c) => <Input {...c} value={a.name} onChange={(e) => change({ name: e.target.value })} required />}
          </Field>
          <Field label="Note" name="about" help="People see it when they choose the app for a site.">
            {(c) => (
              <Input {...c} value={a.about ?? ""} onChange={(e) => change({ about: e.target.value || undefined })} />
            )}
          </Field>
          <Field
            label="More methods"
            name="methods"
            help="Such as PROPFIND. GET, POST, PUT, PATCH and DELETE always work."
          >
            {(c) => <ListInput {...c} value={a.methods ?? []} onChange={(methods) => change({ methods })} />}
          </Field>
          <Field
            label="More content types"
            name="types"
            help="Such as application/vnd.api+json. The usual ones always work."
          >
            {(c) => <ListInput {...c} value={a.types ?? []} onChange={(types) => change({ types })} />}
          </Field>
        </div>
      </Card>
      <AppParts parts={a.parts} onChange={(parts) => change({ parts })} />
    </>
  );
}
