// The editor of one list of endpoints.
import { useState } from "react";
import type { EndpointList } from "@/api/endpoints";
import type { Stored } from "@/api/model";
import { EditorPage } from "@/components/editor";
import { EndpointRows } from "@/components/endpoint-rows";
import { EndpointTry } from "@/components/endpoint-try";
import { Field } from "@/components/form";
import { ImportAgain } from "@/components/import-again";
import { Card } from "@/components/layout";
import { SchemaList } from "@/components/schema-list";
import { Input, Switch } from "@/components/ui/controls";
import { useEditor } from "@/lib/editor";
import { sitesWith, tidy } from "@/lib/endpoints";

const complete = (list: Stored<"endpoints">): Stored[] => [{ ...list, body: tidy(list.body) } as Stored];

export function EndpointEditor({ id }: { id: string }) {
  const editor = useEditor("endpoints", id, "/endpoints", { complete });
  const [round, setRound] = useState(0); // rows start again after an import
  const takeOver = (change: (more: Partial<EndpointList>) => void, next: EndpointList) => {
    change(next);
    setRound(round + 1);
  };
  const users = editor && editor !== "missing" ? sitesWith(editor.draft, id) : [];
  return (
    <EditorPage what="list" home="/endpoints" editor={editor} usedBy={users}>
      {({ body, change }) => (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-5 @[120rem]:col-span-full">
          <Card title="List" action={<ImportAgain list={body} onChange={(next) => takeOver(change, next)} />}>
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
            <div className="mt-5">
              <Switch
                id="tracking"
                label="Allow tracking parameters in links"
                checked={body.tracking ?? false}
                onChange={(on) => change({ tracking: on || undefined })}
              >
                Newsletters, search engines and social networks add them, such as utm_source, fbclid, gclid and trk. The
                attack filter still searches them.
              </Switch>
            </div>
          </Card>
          <EndpointRows key={round} list={body} onChange={(endpoints) => change({ endpoints })} />
          <EndpointTry list={body} />
          <SchemaList list={body} onChange={change} />
        </div>
      )}
    </EditorPage>
  );
}
