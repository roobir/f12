// A choice between existing objects, with a button beside it that adds a new one on the spot.
import { type ComponentProps, type ReactNode, useState } from "react";
import { useAllowed } from "@/lib/roles";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

type Dialog = { onAdded: (id: string) => void; onClose: () => void };
type Props = ComponentProps<typeof Select> & {
  /** What the button adds, such as "pool". */
  what: string;
  dialog: (props: Dialog) => ReactNode;
};

export function SelectOrAdd({ what, dialog, onChange, ...props }: Props) {
  const [adding, setAdding] = useState(false);
  const operator = useAllowed("operator");
  const close = () => setAdding(false);
  const added = (id: string) => {
    onChange(id);
    close();
  };
  return (
    <div className="flex gap-2">
      <Select {...props} onChange={onChange} />
      {operator && (
        <Button aria-label={`Add a new ${what}`} title={`Add a new ${what}`} onClick={() => setAdding(true)}>
          <svg viewBox="0 0 12 12" className="size-3" stroke="currentColor" strokeWidth="1.75" aria-hidden="true">
            <path d="M6 1v10M1 6h10" />
          </svg>
          New
        </Button>
      )}
      {adding && dialog({ onAdded: added, onClose: close })}
    </div>
  );
}
