// Scripts: the list and the editor, with a trial beside it.
import { useEffect, useState } from "react";
import type { Script } from "@/api/model";
import { useTrial } from "@/api/scripts";
import { CodeEditor } from "@/components/code-editor";
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ObjectList } from "@/components/object-list";
import { ScriptHelp } from "@/components/script-help";
import { ScriptTrial } from "@/components/script-trial";
import { State } from "@/components/state";
import { Input, Select, Switch } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";
import { useAllowed } from "@/lib/roles";
import { templates } from "@/lib/script-templates";
import { blank, type Example, lineOf, requestOf, typicalAnswer } from "@/lib/scripts";

export const Scripts = () => (
  <ObjectList
    kind="scripts"
    title="Scripts"
    what="script"
    about="A script changes requests and answers in ways that no setting covers, like an iRule. Start from a template, try it on an example, then choose it on a site."
    head={["Works on", "If it fails", "Used by"]}
    cells={(s, draft) => [
      parts(s.source),
      s.refuse ? "Refuse the request" : "Go on without it",
      draft.sites
        .filter((site) => site.body.scriptIds?.includes(s.id))
        .map((site) => site.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

const parts = (source: string): string =>
  [source.includes("envoy_on_request") && "Requests", source.includes("envoy_on_response") && "Answers"]
    .filter(Boolean)
    .join(" and ");

export function ScriptEditor({ id }: { id: string }) {
  const editor = useEditor("scripts", id, "/scripts");
  const users = editor && editor !== "missing" ? editor.draft.sites.filter((s) => s.body.scriptIds?.includes(id)) : [];
  const host = users[0]?.body.hostnames[0]?.replace("*", "www");
  return (
    <EditorPage what="script" home="/scripts" editor={editor} usedBy={users.map((s) => s.body.name)}>
      {(ready) => <ScriptFields {...ready} host={host} />}
    </EditorPage>
  );
}

type Props = Pick<Editor<"scripts">, "body" | "change"> & { host?: string };

export function ScriptFields({ body: s, change, host = "www.example.com" }: Props) {
  const [example, setExample] = useState<Example>({ method: "GET", path: "/", host, extra: "Accept: text/html" });
  const input = useSettled({ name: "script", source: s.source, request: requestOf(example), response: typicalAnswer });
  const operator = useAllowed("operator");
  const { data: trial, error } = useTrial(input, operator && input.source.trim() !== "");
  return (
    <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <Card title="Script">
        <div className="grid gap-5">
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label="Name" name="name">
              {(c) => <Input {...c} value={s.name} onChange={(e) => change({ name: e.target.value })} required />}
            </Field>
            <Template script={s} change={change} />
          </div>
          <Field label="Source" name="source" help={<Verdict problem={trial?.problem} known={trial !== undefined} />}>
            {(c) => (
              <CodeEditor
                {...c}
                value={s.source}
                wrong={trial?.problem ? lineOf(trial.problem, "script") : undefined}
                onChange={(source) => change({ source })}
              />
            )}
          </Field>
          <ScriptHelp />
          <Switch
            id="refuse"
            label="Refuse the request if the script fails"
            checked={s.refuse}
            onChange={(refuse) => change({ refuse })}
          >
            Turn this on for scripts that keep somebody out. Otherwise the request goes on as if the script were not
            there.
          </Switch>
        </div>
      </Card>
      {operator && (
        <ScriptTrial
          example={example}
          onChange={(part) => setExample({ ...example, ...part })}
          trial={trial}
          error={error}
        />
      )}
    </div>
  );
}

/** Templates are only offered while nothing would be lost. */
function Template({ script, change }: { script: Script; change: Props["change"] }) {
  const untouched = script.source === blank || templates.some((t) => t.source === script.source);
  if (!untouched) return null;
  const chosen = templates.findIndex((t) => t.source === script.source);
  const choose = (value: string) => {
    const next = templates[Number(value)];
    const named = script.name === "" || templates.some((t) => t.name === script.name);
    change({ source: next?.source ?? blank, ...(named && { name: next?.name ?? "" }) });
  };
  return (
    <Field label="Start from" help={templates[chosen]?.about}>
      {(c) => (
        <Select
          {...c}
          options={[["-1", "An empty script"], ...templates.map((t, i) => [String(i), t.name] as const)]}
          value={String(chosen)}
          onChange={choose}
        />
      )}
    </Field>
  );
}

const Verdict = ({ problem, known }: { problem?: string; known: boolean }) => {
  const text = problem?.replace(/^script:(\d+): /, "Line $1: ");
  return (
    <span role="status">
      {text ? <State state="failed">{text}</State> : known && <State state="healthy">The script runs.</State>}
    </span>
  );
};

/** The value once nobody has changed it for a moment. */
function useSettled<T>(value: T): T {
  const text = JSON.stringify(value);
  const [settled, setSettled] = useState(text);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(text), 400);
    return () => clearTimeout(timer);
  }, [text]);
  return JSON.parse(settled);
}
