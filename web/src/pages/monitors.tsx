// Health monitors: the list and the editor.
import type { Monitor } from "@/api/model";
import { CheckTrial } from "@/components/check-trial";
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ObjectList } from "@/components/object-list";
import { Input, Select } from "@/components/ui/controls";
import { hostHelp } from "@/lib/check-host";
import { type Editor, useEditor } from "@/lib/editor";

const kinds = [
  ["http", "HTTP request"],
  ["tcp", "TCP connection"],
  ["grpc", "gRPC health check"],
] as const;

/** Pages that say whether an app works, and answer without a sign-in. */
const templates = [
  { name: "Web page", kind: "http", path: "/", statuses: "200-399,401,403", contains: "" },
  { name: "Nextcloud", kind: "http", path: "/status.php", statuses: "200", contains: '"maintenance":false' },
] satisfies Partial<Monitor>[];

export const Monitors = () => (
  <ObjectList
    kind="monitors"
    title="Health monitors"
    what="health monitor"
    about="A monitor asks every member of a pool regularly whether it works, and takes it out when it does not."
    head={["Check", "Every", "Used by"]}
    cells={(m, draft) => [
      m.kind === "http" ? <code key="path">{`GET ${m.path}`}</code> : kinds.find(([k]) => k === m.kind)?.[1],
      `${m.intervalSecs} s`,
      draft.pools
        .filter((p) => p.body.monitorId === m.id)
        .map((p) => p.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

export function MonitorEditor({ id }: { id: string }) {
  const editor = useEditor("monitors", id, "/monitors");
  const users = editor && editor !== "missing" ? editor.draft.pools.filter((p) => p.body.monitorId === id) : [];
  return (
    <EditorPage what="health monitor" home="/monitors" editor={editor} usedBy={users.map((p) => p.body.name)}>
      {(ready) => (
        <>
          <Fields id={id} editor={ready} />
          <CheckTrial id={id} monitor={ready.body} draft={ready.draft} />
        </>
      )}
    </EditorPage>
  );
}

function Fields({ id, editor: { body: m, change, draft, isNew } }: { id: string; editor: Editor<"monitors"> }) {
  const text = (label: string, key: "path" | "host" | "statuses" | "contains", help?: string) => (
    <Field label={label} name={key} help={help}>
      {(c) => <Input {...c} mono value={m[key] ?? ""} onChange={(e) => change({ [key]: e.target.value })} />}
    </Field>
  );
  const number = (label: string, key: keyof Pick<Monitor, "intervalSecs" | "timeoutSecs" | "rise" | "fall">) => (
    <Field label={label} name={key}>
      {(c) => (
        <Input
          {...c}
          type="number"
          min={1}
          value={m[key]}
          onChange={(e) => change({ [key]: Number(e.target.value) })}
        />
      )}
    </Field>
  );
  return (
    <Card>
      <div className="grid gap-5 sm:grid-cols-2">
        {isNew && (
          <Field label="Start from" className="sm:col-span-2" help="Fills in the fields below. You can change them.">
            {(c) => (
              <Select
                {...c}
                options={[["", "Nothing"], ...templates.map((t) => [t.name, t.name] as const)]}
                value={templates.find((t) => t.path === m.path && t.name === m.name)?.name ?? ""}
                onChange={(name) => change(templates.find((t) => t.name === name) ?? {})}
              />
            )}
          </Field>
        )}
        <Field label="Name" name="name">
          {(c) => <Input {...c} value={m.name} onChange={(e) => change({ name: e.target.value })} required />}
        </Field>
        <Field label="Check" name="kind">
          {(c) => <Select {...c} options={kinds} value={m.kind} onChange={(kind) => change({ kind })} />}
        </Field>
        {m.kind === "http" && (
          <>
            {text("Path", "path")}
            {text("Accepted status codes", "statuses", "Codes and ranges, such as 200-299,401.")}
            {text("Host header", "host", hostHelp(id, draft))}
            {text("Answer must contain", "contains", "Optional.")}
          </>
        )}
        {number("Interval (seconds)", "intervalSecs")}
        {number("Timeout (seconds)", "timeoutSecs")}
        {number("Good checks before a member returns", "rise")}
        {number("Failed checks before a member is skipped", "fall")}
      </div>
    </Card>
  );
}
