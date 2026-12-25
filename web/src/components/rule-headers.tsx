// The request headers that a rule changes on the way to the app.
import type { Rule } from "@/api/model";
import { Field } from "./form";
import { ListInput } from "./list-input";
import { Textarea } from "./ui/controls";

export const HeaderFields = ({ rule, onChange }: { rule: Rule; onChange: (part: Partial<Rule>) => void }) => (
  <>
    <Field label="Set request headers" help="One per line, as Name: value.">
      {(c) => (
        <Textarea
          {...c}
          mono
          defaultValue={formatHeaders(rule.setHeaders)}
          onChange={(e) => onChange({ setHeaders: parseHeaders(e.target.value) })}
        />
      )}
    </Field>
    <Field label="Remove request headers" help="One per line.">
      {(c) => (
        <ListInput {...c} value={rule.removeHeaders ?? []} onChange={(removeHeaders) => onChange({ removeHeaders })} />
      )}
    </Field>
  </>
);

const formatHeaders = (headers: Record<string, string> = {}): string =>
  Object.entries(headers)
    .map(([name, value]) => `${name}: ${value}`)
    .join("\n");

/** Reads "Name: value" lines. A line without a colon is kept as a name, so the server can object. */
export function parseHeaders(text: string): Record<string, string> {
  const lines = text.split("\n").filter((line) => line.trim() !== "");
  return Object.fromEntries(
    lines.map((line) => {
      const [name = "", ...value] = line.split(":");
      return [name.trim(), value.join(":").trim()];
    }),
  );
}
