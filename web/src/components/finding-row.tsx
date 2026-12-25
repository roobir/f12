// One finding of the learning report: what it was, who did it, and the choice.
import type { Finding } from "@/api/report";
import { describeTarget } from "@/lib/attacks";
import { type Choice, type Hint, hintFor, hintWords, reasonFor } from "@/lib/report";
import { cn, count, when } from "@/lib/utils";
import { State, type StateName } from "./state";

const shapes: Record<Hint, StateName> = { normal: "healthy", attack: "blocked", unclear: "draining" };

type Props = { finding: Finding; choice?: Choice; covered: boolean; onChoose?: (choice: Choice) => void };

export function FindingRow({ finding: f, choice, covered, onChoose }: Props) {
  const hint = hintFor(f);
  const page = f.pathKind === "prefix" ? `everything below ${f.path}` : f.path;
  return (
    <li className="grid gap-x-6 gap-y-3 border-t px-5 py-4 first:border-t-0 md:grid-cols-[minmax(0,1fr)_auto]">
      <div className="min-w-0">
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h3 className="font-medium">{f.message}</h3>
          <span className="text-[13px]">
            <State state={covered ? "healthy" : shapes[hint]}>
              {covered ? "Has an exception already" : hintWords[hint]}
            </State>
          </span>
        </div>
        <p className="mt-1 text-muted">
          {f.target ? `In the ${describeTarget(f.target)}, on ` : "On "}
          <code className="break-all text-text">{page}</code>
        </p>
        {f.value && (
          <pre className="mt-2 max-h-24 overflow-auto rounded-md bg-input px-3 py-2 font-mono text-[12.5px] break-all whitespace-pre-wrap">
            {f.value}
          </pre>
        )}
        <p className="mt-2 text-[13px] text-muted">
          {count(f.requests, "request")} from {count(f.visitors, "visitor")}, last {when(f.last / 1000)}. Rule{" "}
          {f.ruleId}. {!covered && reasonFor(f)}
        </p>
      </div>
      {!covered && (
        <fieldset aria-label={`Decision for ${f.message} on ${page}`} className="flex self-start" disabled={!onChoose}>
          <Option value="allow" chosen={choice} disabled={f.fixed} onChoose={onChoose} />
          <Option value="block" chosen={choice} onChoose={onChoose} />
        </fieldset>
      )}
    </li>
  );
}

type OptionProps = { value: Choice; chosen?: Choice; disabled?: boolean; onChoose?: (choice: Choice) => void };

const Option = ({ value, chosen, disabled, onChoose }: OptionProps) => (
  <button
    type="button"
    aria-pressed={chosen === value}
    disabled={disabled}
    onClick={() => onChoose?.(value)}
    className={cn(
      "min-h-9 w-20 border border-control bg-panel font-medium text-muted transition first:rounded-l-md last:rounded-r-md last:border-l-0 hover:text-text disabled:opacity-45",
      "aria-pressed:border-accent aria-pressed:bg-accent aria-pressed:text-on-accent",
    )}
  >
    {value === "allow" ? "Allow" : "Block"}
  </button>
);
