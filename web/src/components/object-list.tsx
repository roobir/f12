// The list page of a kind of object. Every row leads to its editor.
import type { ReactNode } from "react";
import { Link } from "wouter";
import type { Bodies, Kind, Stored } from "@/api/model";
import { type Draft, useDraft } from "@/api/queries";
import { useAllowed } from "@/lib/roles";
import { Failure } from "./form";
import { Empty, Loading, Page, Table } from "./layout";
import { Button } from "./ui/button";

type Props<K extends Exclude<Kind, "settings">> = {
  kind: K;
  title: string;
  what: string;
  about: string;
  head: string[];
  cells: (body: Bodies[K], draft: Draft) => ReactNode[];
};

export function ObjectList<K extends Exclude<Kind, "settings">>({ kind, title, what, about, head, cells }: Props<K>) {
  const { data: draft, error } = useDraft();
  const operator = useAllowed("operator");
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  const add = operator && (
    <Button asChild look="go">
      <Link href={`/${kind}/new`}>Add {what}</Link>
    </Button>
  );
  const objects = (draft[kind] as unknown as Stored<K>[]).toSorted((a, b) => nameOf(a).localeCompare(nameOf(b)));
  return (
    <Page title={title} about={objects.length > 0 && about} action={objects.length > 0 && add}>
      {objects.length === 0 ? (
        <Empty title={`No ${what}s yet`} action={add}>
          {about}
        </Empty>
      ) : (
        <Table head={["Name", ...head]}>
          {objects.map((o) => (
            <tr key={o.id}>
              <td>
                <Link href={`/${kind}/${o.id}`} className="font-medium hover:underline">
                  {nameOf(o)}
                </Link>
              </td>
              {cells(o.body, draft).map((cell, i) => (
                <td key={head[i]}>{cell}</td>
              ))}
            </tr>
          ))}
        </Table>
      )}
    </Page>
  );
}

const nameOf = (o: { body: object }): string => (o.body as { name: string }).name;
