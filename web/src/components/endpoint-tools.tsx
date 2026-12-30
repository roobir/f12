// Above the endpoints of a list: finding them, and changing several at once.
import type { Endpoint } from "@/api/endpoints";
import { type Order, orders, type Shown, states } from "@/lib/endpoint-order";
import { count } from "@/lib/utils";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

export type View = { typed: string; shown: Shown; order: Order };

type FindProps = { view: View; onChange: (more: Partial<View>) => void };

export const FindEndpoints = ({ view, onChange }: FindProps) => (
  <div className="mb-3 flex flex-wrap items-center gap-2">
    <Input
      type="search"
      aria-label="Search endpoints"
      placeholder="Search by path or method"
      className="mr-auto max-w-xs"
      value={view.typed}
      onChange={(e) => onChange({ typed: e.target.value })}
    />
    <Select
      aria-label="Show"
      className="w-auto"
      options={states}
      value={view.shown}
      onChange={(shown) => onChange({ shown: shown as Shown })}
    />
    <Select
      aria-label="Order"
      className="w-auto"
      options={orders}
      value={view.order}
      onChange={(order) => onChange({ order: order as Order })}
    />
  </div>
);

const levels = [
  ["", "Filter level..."],
  ["0", "Like the site"],
  ["1", "Level 1"],
  ["2", "Level 2"],
  ["3", "Level 3"],
  ["4", "Level 4"],
] as const;

type ChosenProps = {
  chosen: number;
  found: number;
  onAll: (on: boolean) => void;
  change: (more: Partial<Endpoint>) => void;
  onRemove: () => void;
};

export const ChosenEndpoints = ({ chosen, found, onAll, change, onRemove }: ChosenProps) => (
  <div className="mb-2 flex min-h-9 flex-wrap items-center gap-2 px-3">
    <label className="mr-auto flex items-center gap-3 text-[13px]">
      <input
        type="checkbox"
        checked={chosen > 0 && chosen >= found}
        ref={(box) => {
          if (box) box.indeterminate = chosen > 0 && chosen < found;
        }}
        onChange={(e) => onAll(e.target.checked)}
      />
      {chosen > 0 ? `${count(chosen, "endpoint")} selected` : `Select ${count(found, "endpoint")}`}
    </label>
    {chosen > 0 && (
      <>
        <Button onClick={() => change({ learning: true })}>Learn</Button>
        <Button onClick={() => change({ learning: undefined })}>Put in force</Button>
        <Select
          aria-label="Filter level of the selected"
          className="w-auto"
          options={levels}
          value=""
          onChange={(level) => level && change({ level: Number(level) || undefined })}
        />
        <Button onClick={onRemove}>Remove</Button>
      </>
    )}
  </div>
);
