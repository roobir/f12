// A request limit: a number and the time it is for. No number means no limit.
import type { Limit } from "@/api/model";
import { Field } from "./form";
import { Input, Select } from "./ui/controls";

const times = [
  [1, "per second"],
  [10, "per 10 seconds"],
  [60, "per minute"],
  [3600, "per hour"],
] as const;

type Props = { limit?: Limit; name?: string; help: string; onChange: (limit: Limit | undefined) => void };

export function LimitField({ limit, name, help, onChange }: Props) {
  const seconds = limit?.seconds ?? 60;
  // The API takes any time, so an unusual one must stay visible.
  const known = times.some(([time]) => time === seconds);
  const options = [...times, ...(known ? [] : [[seconds, `per ${seconds} seconds`] as const])].map(
    ([time, label]) => [String(time), label] as const,
  );
  return (
    <Field label="Requests per visitor" name={name} help={help}>
      {(c) => (
        <div className="flex gap-2">
          <Input
            {...c}
            type="number"
            min={1}
            placeholder="No limit"
            value={limit?.requests ?? ""}
            onChange={(e) => onChange(e.target.value ? { requests: Number(e.target.value), seconds } : undefined)}
          />
          <Select
            id={`${c.id}-time`}
            aria-label="Time of the limit"
            options={options}
            value={String(seconds)}
            disabled={!limit}
            onChange={(time) => limit && onChange({ ...limit, seconds: Number(time) })}
          />
        </div>
      )}
    </Field>
  );
}
