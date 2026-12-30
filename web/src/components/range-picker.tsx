// Which time the charts of a page show.
import { type RangeName, ranges } from "@/api/figures";

type Props = { value: RangeName; onChange: (range: RangeName) => void; without?: RangeName };

export const RangePicker = ({ value, onChange, without }: Props) => (
  <fieldset className="inline-flex flex-wrap overflow-hidden rounded-md border border-control">
    <legend className="sr-only">Time shown</legend>
    {ranges
      .filter(([name]) => name !== without)
      .map(([name, label]) => (
        <button
          key={name}
          type="button"
          aria-pressed={name === value}
          onClick={() => onChange(name)}
          className="border-l px-3 py-1.5 transition-colors first-of-type:border-l-0 hover:bg-panel focus-visible:-outline-offset-2 aria-pressed:bg-panel aria-pressed:font-semibold aria-pressed:shadow-[inset_0_-2px_var(--traffic)]"
        >
          {label}
        </button>
      ))}
  </fieldset>
);
