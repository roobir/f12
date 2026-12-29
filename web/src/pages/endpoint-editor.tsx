// The editor of one list of endpoints.
import type { Stored } from "@/api/model";
import { EditorPage } from "@/components/editor";
import { EndpointRows } from "@/components/endpoint-rows";
import { EndpointTry } from "@/components/endpoint-try";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { SchemaList } from "@/components/schema-list";
import { Input } from "@/components/ui/controls";
import { useEditor } from "@/lib/editor";
import { sitesWith, tidy } from "@/lib/endpoints";

const complete = (list: Stored<"endpoints">): Stored[] => [{ ...list, body: tidy(list.body) } as Stored];

export function EndpointEditor({ id }: { id: string }) {
  const editor = useEditor("endpoints", id, "/endpoints", { complete });
  const users = editor && editor !== "missing" ? sitesWith(editor.draft, id) : [];
  return (
    <EditorPage what="list" home="/endpoints" editor={editor} usedBy={users}>
      {({ body, change }) => (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-5 @[120rem]:col-span-full">
          <Card title="List">
            <div className="grid gap-5 sm:grid-cols-2">
              <Field label="Name" name="name">
                {(c) => <Input {...c} value={body.name} onChange={(e) => change({ name: e.target.value })} required />}
              </Field>
              <Field label="Note" name="about">
                {(c) => (
                  <Input
                    {...c}
                    value={body.about ?? ""}
                    onChange={(e) => change({ about: e.target.value || undefined })}
                  />
                )}
              </Field>
            </div>
          </Card>
          <EndpointRows list={body} onChange={(endpoints) => change({ endpoints })} />
          <EndpointTry list={body} />
          <SchemaList list={body} onChange={change} />
        </div>
      )}
    </EditorPage>
  );
}
