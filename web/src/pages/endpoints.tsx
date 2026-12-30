// Lists of endpoints: what apps answer to. Everything else can be refused before it reaches them.
import { useState } from "react";
import { Link, useLocation } from "wouter";
import { type EndpointList, useKnownEndpoints } from "@/api/endpoints";
import type { Stored } from "@/api/model";
import { saveDraft, useAction, useDraft } from "@/api/queries";
import { Failure } from "@/components/form";
import { ImportOpenAPI } from "@/components/import-openapi";
import { Card, Loading, Page } from "@/components/layout";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { create } from "@/lib/defaults";
import { sitesWith } from "@/lib/endpoints";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";

export function Endpoints() {
  const { data: draft, error } = useDraft();
  const known = useKnownEndpoints();
  const operator = useAllowed("operator");
  const [importing, setImporting] = useState(false);
  const [, go] = useLocation();
  const add = useAction(async (list: EndpointList) => {
    const taken = new Set(draft?.endpoints.map((l) => l.body.name));
    let name = list.name;
    for (let i = 2; taken.has(name); i++) name = `${list.name} (${i})`;
    const next = create("endpoints", { ...list, name, tracking: true });
    await saveDraft({ save: [next as Stored] });
    go(`/endpoints/${next.id}`);
  });
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  return (
    <Page
      title="Endpoints"
      about="A list says which addresses an app answers to, and what each of them takes. A site with a list can refuse everything else, so an attack that nobody knows yet has little to reach."
      action={
        operator && (
          <>
            <Button onClick={() => setImporting(true)}>Import OpenAPI</Button>
            <Button asChild look="go">
              <Link href="/endpoints/new">Add list</Link>
            </Button>
          </>
        )
      }
    >
      <Failure error={add.error} />
      <Card title="Your lists" flush>
        {draft.endpoints.length === 0 ? (
          <p className="max-w-prose px-5 py-6 text-muted">
            None yet. Import the OpenAPI description of your app if it has one, copy a ready-made list below, or let F12
            suggest one: open a site and switch on "Suggest endpoints from traffic".
          </p>
        ) : (
          <ul>
            {draft.endpoints.map(({ id, body }) => (
              <Row key={id} list={body} users={sitesWith(draft, id)}>
                <Button asChild>
                  <Link href={`/endpoints/${id}`}>{operator ? "Edit" : "Look"}</Link>
                </Button>
              </Row>
            ))}
          </ul>
        )}
      </Card>
      <Card title="Ready-made" flush>
        <p className="max-w-prose px-5 pt-3 pb-4 text-muted">
          A start for well-known apps. Copy one and let it learn for some days: versions and add-ons differ.
        </p>
        <ul className="border-t">
          {(known.data ?? []).map((list) => (
            <Row key={list.id} list={list} users={[]}>
              {operator && (
                <Button disabled={add.isPending} aria-label={`Copy ${list.name}`} onClick={() => add.mutate(list)}>
                  Copy
                </Button>
              )}
            </Row>
          ))}
        </ul>
      </Card>
      <Dialog
        open={importing}
        onClose={() => setImporting(false)}
        title="Import OpenAPI"
        description="F12 reads OpenAPI 3 and Swagger 2 files, as JSON or YAML. It never loads anything that the file only links to."
      >
        <ImportOpenAPI busy={add.isPending} error={add.error} onAdd={(list) => add.mutate(list)} />
      </Dialog>
    </Page>
  );
}

type RowProps = { list: EndpointList; users: string[]; children: React.ReactNode };

function Row({ list, users, children }: RowProps) {
  const learning = list.endpoints.filter((e) => e.learning).length;
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 border-t px-5 py-3 first:border-t-0">
      <div className="min-w-0 flex-1 basis-72">
        <span className="font-medium">{list.name}</span>
        <span className="block text-[13px] text-muted">
          {count(list.endpoints.length, "endpoint")}
          {learning > 0 && learning < list.endpoints.length && `, ${learning} still learning`}
          {learning === list.endpoints.length && ", all learning"}
          {users.length > 0 && `. Used by ${users.join(", ")}`}
        </span>
        {list.about && <span className="block max-w-prose text-[13px] text-muted">{list.about}</span>}
      </div>
      {children}
    </li>
  );
}
