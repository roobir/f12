// What every editor page has in common: find the object, change a copy, save or delete it.
import { useState } from "react";
import { useLocation } from "wouter";
import type { Bodies, Kind, Stored } from "@/api/model";
import { type Draft, saveDraft, useAction, useDraft } from "@/api/queries";
import { create } from "./defaults";

type Editable = Exclude<Kind, "settings">;

export type Editor<K extends Editable> = {
  draft: Draft;
  isNew: boolean;
  /** There are changes that are not saved. */
  unsaved: boolean;
  /** The object as it is stored; missing for a new one. */
  stored?: Stored<K>;
  body: Bodies[K];
  change: (part: Partial<Bodies[K]>) => void;
  save: () => void;
  remove: () => void;
  busy: boolean;
  error: Error | null;
};

type Options<K extends Editable> = {
  /** Saves what does not belong in the draft, once the object is there. */
  after?: (body: Bodies[K]) => Promise<unknown>;
  /** Turns the edited object into all that has to be saved with it, itself first. */
  complete?: (object: Stored<K>, draft: Draft) => Stored[];
};

/** Returns null while loading and "missing" if the object is gone. The address "new" creates one. */
export function useEditor<K extends Editable>(
  kind: K,
  id: string,
  home: string,
  options: Options<K> = {},
): Editor<K> | "missing" | null {
  const { data: draft } = useDraft();
  const [edited, setEdited] = useState<Stored<K> | null>(() => (id === "new" ? create(kind) : null));
  const [, go] = useLocation();
  const saving = useAction(async (input: Parameters<typeof saveDraft>[0]) => {
    await saveDraft(input);
    if (input.save.length > 0) await options.after?.(input.save[0]?.body as Bodies[K]);
  });
  if (!draft) return null;
  // Editing starts from what was stored when the first field changed. If someone else saves in
  // between, the version no longer matches and the server refuses to overwrite their work.
  const stored = (draft[kind] as unknown as Stored<K>[]).find((o) => o.id === id);
  const object = edited ?? stored;
  if (!object) return "missing";
  const done = { onSuccess: () => go(home) };
  return {
    draft,
    isNew: object.version === 0,
    unsaved: edited !== null,
    stored,
    body: object.body,
    change: (part) => setEdited({ ...object, body: { ...object.body, ...part } }),
    save: () => saving.mutate({ save: options.complete?.(object, draft) ?? [object as Stored] }, done),
    remove: () => saving.mutate({ save: [], remove: [object as Stored] }, done),
    busy: saving.isPending,
    error: saving.error,
  };
}
