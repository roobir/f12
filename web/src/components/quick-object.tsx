// Adds an object with few settings without leaving the page that needs it.
import { type ReactNode, useState } from "react";
import type { Bodies, Kind, Stored } from "@/api/model";
import { saveDraft, useAction } from "@/api/queries";
import { create } from "@/lib/defaults";
import { Form } from "./form";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

type Props<K extends Exclude<Kind, "settings">> = {
  kind: K;
  what: string; // "TLS profile"
  wide?: boolean;
  children: (body: Bodies[K], change: (part: Partial<Bodies[K]>) => void) => ReactNode;
  onAdded: (id: string) => void;
  onClose: () => void;
};

export function QuickObject<K extends Exclude<Kind, "settings">>(props: Props<K>) {
  const { kind, what, wide, children, onAdded, onClose } = props;
  const [object, setObject] = useState<Stored<K>>(() => create(kind));
  const saving = useAction(saveDraft);
  const change = (part: Partial<Bodies[K]>) => setObject({ ...object, body: { ...object.body, ...part } });
  return (
    <Dialog
      open
      wide={wide}
      onClose={onClose}
      title={`Add ${what}`}
      description="It is chosen for this site as soon as you add it."
    >
      <Form
        onSubmit={() => saving.mutate({ save: [object as Stored] }, { onSuccess: () => onAdded(object.id) })}
        error={saving.error}
      >
        {children(object.body, change)}
        <div className="flex gap-2">
          <Button type="submit" look="go" disabled={saving.isPending}>
            {saving.isPending ? "Adding..." : `Add ${what}`}
          </Button>
          <Button onClick={onClose}>Cancel</Button>
        </div>
      </Form>
    </Dialog>
  );
}
