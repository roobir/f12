// Host rewrites: the list and the editor.
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ObjectList } from "@/components/object-list";
import { RewritePreview } from "@/components/rewrite-preview";
import { Input, Switch } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";

export const Rewrites = () => (
  <ObjectList
    kind="rewrites"
    title="Host rewrites"
    what="host rewrite"
    about="A rewrite shows the app another hostname than the one the visitor used, and changes redirects and cookies back."
    head={["Visitor uses", "App sees", "Used by"]}
    cells={(r, draft) => [
      <code key="match">{r.match}</code>,
      <code key="to" className="text-accent">
        {r.to}
      </code>,
      draft.sites
        .filter((s) => s.body.rewriteId === r.id)
        .map((s) => s.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

export function RewriteEditor({ id }: { id: string }) {
  const editor = useEditor("rewrites", id, "/rewrites");
  const users = editor && editor !== "missing" ? editor.draft.sites.filter((s) => s.body.rewriteId === id) : [];
  return (
    <EditorPage what="host rewrite" home="/rewrites" editor={editor} usedBy={users.map((s) => s.body.name)}>
      {(ready) => <Fields editor={ready} hosts={ready.draft.sites.flatMap((s) => s.body.hostnames)} />}
    </EditorPage>
  );
}

function Fields({ editor: { body: r, change }, hosts }: { editor: Editor<"rewrites">; hosts: string[] }) {
  return (
    <Card>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Name" name="name" className="sm:col-span-2">
          {(c) => <Input {...c} value={r.name} onChange={(e) => change({ name: e.target.value })} required />}
        </Field>
        <Field
          label="Visitor uses"
          name="match"
          help={
            r.regex
              ? "An expression with groups, such as ^(.+)\\.example\\.com$."
              : "A hostname, or *.example.com for all names below it."
          }
        >
          {(c) => <Input {...c} mono value={r.match} onChange={(e) => change({ match: e.target.value })} />}
        </Field>
        <Field
          label="App sees"
          name="to"
          help={r.regex ? "$1 stands for the first group." : "Use *. here too if you use it on the left."}
        >
          {(c) => <Input {...c} mono value={r.to} onChange={(e) => change({ to: e.target.value })} />}
        </Field>
      </div>
      <div className="mt-5">
        <RewritePreview rewrite={r} hosts={hosts} />
      </div>
      <div className="mt-4">
        <Switch id="regex" label="Regular expression" checked={r.regex} onChange={(regex) => change({ regex })} />
        <Switch
          id="location"
          label="Change redirects back"
          checked={r.location}
          onChange={(location) => change({ location })}
        >
          Visitors stay on the name they used.
        </Switch>
        <Switch
          id="cookies"
          label="Change cookie domains back"
          checked={r.cookies}
          onChange={(cookies) => change({ cookies })}
        >
          Without this, browsers refuse cookies that the app sets for its own name.
        </Switch>
        <Switch
          id="origin"
          label="Rewrite Origin and Referer"
          checked={r.origin}
          onChange={(origin) => change({ origin })}
        >
          Apps that check where a request comes from expect their own name there.
        </Switch>
      </div>
    </Card>
  );
}
