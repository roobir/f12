// The frame of an editor page: title, form, and the save and delete buttons.
import { type ReactNode, useState } from "react";
import { Link } from "wouter";
import type { Kind } from "@/api/model";
import type { Editor } from "@/lib/editor";
import { useAllowed } from "@/lib/roles";
import { Form } from "./form";
import { Card, Empty, Loading, Page } from "./layout";
import { Button } from "./ui/button";

type Props<K extends Exclude<Kind, "settings">> = {
  what: string; // "pool"
  home: string;
  editor: Editor<K> | "missing" | null;
  /** Why the object cannot be deleted now. */
  usedBy?: string[];
  children: (editor: Editor<K>) => ReactNode;
};

export function EditorPage<K extends Exclude<Kind, "settings">>({
  what,
  home,
  editor,
  usedBy = [],
  children,
}: Props<K>) {
  if (editor === null) return <Loading />;
  if (editor === "missing") {
    return (
      <Page title={`No such ${what}`}>
        <Empty title={`This ${what} no longer exists`} action={<BackButton home={home} />}>
          It was deleted, or the changes that added it were discarded.
        </Empty>
      </Page>
    );
  }
  return (
    <Page title={editor.isNew ? `Add ${what}` : editor.body.name}>
      <Form onSubmit={editor.save} error={editor.error} className="items-start @[120rem]:grid-cols-2">
        {children(editor)}
        <Actions what={what} home={home} editor={editor} usedBy={usedBy} />
      </Form>
    </Page>
  );
}

const BackButton = ({ home }: { home: string }) => (
  <Button asChild>
    <Link href={home}>Back to the list</Link>
  </Button>
);

type ActionsProps = {
  what: string;
  home: string;
  usedBy: string[];
  editor: { isNew: boolean; busy: boolean; remove: () => void };
};

export function Actions({ what, home, editor, usedBy }: ActionsProps) {
  const [deleting, setDeleting] = useState(false);
  const allowed = useAllowed("operator");
  if (!allowed) return <p className="text-muted">Your role can look at this but not change it.</p>;
  return (
    <Card className="@[120rem]:col-span-full">
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" look="go" disabled={editor.busy}>
          {editor.busy ? "Saving..." : editor.isNew ? `Add ${what}` : "Save changes"}
        </Button>
        <Button asChild look="quiet">
          <Link href={home}>Cancel</Link>
        </Button>
        {!editor.isNew && usedBy.length === 0 && (
          <Button
            look="danger"
            className="ml-auto"
            disabled={editor.busy}
            onClick={() => (deleting ? editor.remove() : setDeleting(true))}
          >
            {deleting ? `Yes, delete this ${what}` : `Delete ${what}`}
          </Button>
        )}
        {!editor.isNew && usedBy.length > 0 && (
          <span className="ml-auto text-muted">In use by {usedBy.join(", ")}</span>
        )}
      </div>
      <p className="mt-3 text-[13px] text-muted">Changes go live when you publish them.</p>
    </Card>
  );
}
