// What a script does with an example request, renewed while it is being typed.
import { useState } from "react";
import type { Trial } from "@/api/scripts";
import { compare, type Example, type Line, requestOf, typicalAnswer } from "@/lib/scripts";
import { Field } from "./form";
import { Card } from "./layout";
import { State } from "./state";
import { Input, Select, Textarea } from "./ui/controls";

const methods = ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"].map((m) => [m, m] as const);

type Props = {
  example: Example;
  onChange: (part: Partial<Example>) => void;
  trial?: Trial;
  error: Error | null;
};

export function ScriptTrial({ example, onChange, trial, error }: Props) {
  return (
    <Card title="Try it">
      <p className="mb-4 text-muted">F12 runs the script on this example while you type. No visitor notices it.</p>
      <div className="grid gap-4 sm:grid-cols-[8rem_minmax(0,1fr)]">
        <Field label="Method">
          {(c) => (
            <Select {...c} options={methods} value={example.method} onChange={(method) => onChange({ method })} />
          )}
        </Field>
        <Field label="Path">
          {(c) => <Input {...c} mono value={example.path} onChange={(e) => onChange({ path: e.target.value })} />}
        </Field>
        <Field label="More headers" help="One per line, such as Accept: text/html." className="sm:col-span-2">
          {(c) => (
            <Textarea
              {...c}
              mono
              rows={2}
              value={example.extra}
              onChange={(e) => onChange({ extra: e.target.value })}
            />
          )}
        </Field>
      </div>
      <div className="mt-5 grid gap-5" aria-live="polite">
        {error ? <State state="draining">{error.message}</State> : trial && <Outcome example={example} trial={trial} />}
      </div>
    </Card>
  );
}

function Outcome({ example, trial }: { example: Example; trial: Trial }) {
  if (!trial.request) return null; // the mistake is shown at the script
  const status = trial.answer?.find((h) => h.name === ":status")?.value;
  return (
    <>
      <Headers title="The app gets" lines={trial.answer ? [] : compare(requestOf(example), trial.request)}>
        {trial.answer && "Nothing, because the script answers itself."}
      </Headers>
      {trial.answer ? (
        <Headers title="The visitor gets" lines={trial.answer.map((h) => ({ ...h, change: "added" }))}>
          {trial.body || (status ? `An empty page with status ${status}.` : "")}
        </Headers>
      ) : (
        <Headers title="The visitor gets" lines={compare(typicalAnswer, trial.response ?? [])} />
      )}
      {trial.logs && (
        <Headers title="Container log" lines={trial.logs.map((h) => ({ ...h, change: "" }))}>
          {trial.logs.some((l) => ["trace", "debug", "info"].includes(l.name)) &&
            "With real traffic, only logWarn and above are written."}
        </Headers>
      )}
    </>
  );
}

const looks: Record<Line["change"], string> = {
  "": "text-muted",
  added: "text-accent",
  removed: "text-muted line-through decoration-stop",
};
const marks: Record<Line["change"], [sign: string, word: string]> = {
  "": ["", ""],
  added: ["+", "added: "],
  removed: ["−", "removed: "],
};

function Headers({ title, lines, children }: { title: string; lines: Line[]; children?: React.ReactNode }) {
  const [all, setAll] = useState(false);
  const changed = lines.filter((l) => l.change !== "");
  const same = lines.length - changed.length;
  const shown = all || changed.length === 0 ? lines : changed;
  return (
    <section>
      <h3 className="label mb-2">{title}</h3>
      {shown.length > 0 && (
        <ul className="rounded-md bg-input px-3 py-2 font-mono text-[13px]">
          {shown.map((l, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: headers can be there twice
            <li key={i} className={`grid grid-cols-[1rem_minmax(0,1fr)] break-all ${looks[l.change]}`}>
              <span aria-hidden="true">{marks[l.change][0]}</span>
              <span>
                <span className="sr-only">{marks[l.change][1]}</span>
                {l.name}: {l.value}
              </span>
            </li>
          ))}
        </ul>
      )}
      {changed.length > 0 && same > 0 && (
        <button type="button" className="mt-1.5 text-[13px] link" onClick={() => setAll(!all)}>
          {all ? "Show only changes" : `Show ${same} unchanged`}
        </button>
      )}
      {lines.length > 0 && changed.length === 0 && title !== "Container log" && (
        <p className="mt-1.5 text-[13px] text-muted">Nothing changes here.</p>
      )}
      {children && <p className="mt-1.5 whitespace-pre-wrap text-muted">{children}</p>}
    </section>
  );
}
