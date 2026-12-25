// Adds a host rewrite without leaving the site that needs it.
import { useState } from "react";
import { saveDraft, useAction } from "@/api/queries";
import { create } from "@/lib/defaults";
import { advice } from "@/lib/rewrite";
import { Field, Form } from "./form";
import { RewritePreview } from "./rewrite-preview";
import { Button } from "./ui/button";
import { Input } from "./ui/controls";
import { Dialog } from "./ui/dialog";

type Props = { hosts: string[]; onAdded: (id: string) => void; onClose: () => void };

export function QuickRewrite({ hosts, onAdded, onClose }: Props) {
  const [object, setObject] = useState(() => create("rewrites", { match: hosts[0] ?? "" }));
  const saving = useAction(saveDraft);
  const { body } = object;
  const change = (part: Partial<typeof body>) => setObject({ ...object, body: { ...body, ...part } });
  const save = () => {
    const named = { ...object, body: { ...body, name: body.name || body.match } };
    saving.mutate({ save: [named] }, { onSuccess: () => onAdded(object.id) });
  };
  return (
    <Dialog
      open
      onClose={onClose}
      title="Add host rewrite"
      description="For an app that only answers to a name of its own. The new rewrite is chosen for you."
    >
      <Form onSubmit={save} error={saving.error}>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Visitor uses" name="match">
            {(c) => <Input {...c} mono value={body.match} onChange={(e) => change({ match: e.target.value.trim() })} />}
          </Field>
          <Field label="App sees" name="to">
            {(c) => (
              <Input
                {...c}
                mono
                value={body.to}
                placeholder="photos.internal.lan"
                onChange={(e) => change({ to: e.target.value.trim() })}
              />
            )}
          </Field>
        </div>
        <RewritePreview rewrite={body} hosts={hosts} />
        <div className="flex gap-2">
          <Button
            type="submit"
            look="go"
            disabled={saving.isPending || !body.match || !body.to || advice(body) !== null}
          >
            {saving.isPending ? "Adding..." : "Add host rewrite"}
          </Button>
          <Button onClick={onClose}>Cancel</Button>
        </div>
      </Form>
    </Dialog>
  );
}
