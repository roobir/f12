// Who changed what, and from where.
import { useState } from "react";
import { useAudit } from "@/api/queries";
import { Failure } from "@/components/form";
import { Loading, Page, Table } from "@/components/layout";
import { Input } from "@/components/ui/controls";
import { when } from "@/lib/utils";

export function Audit() {
  const { data, error, isPending } = useAudit();
  const [filter, setFilter] = useState("");
  if (isPending) return <Loading />;
  if (error) return <Failure error={error} />;
  const wanted = filter.toLowerCase();
  const entries = (data ?? []).filter((e) =>
    `${e.actor} ${e.client} ${e.action} ${e.target}`.toLowerCase().includes(wanted),
  );
  return (
    <Page
      title="Audit log"
      action={
        <Input
          type="search"
          aria-label="Filter the log"
          placeholder="Filter"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
      }
    >
      <Table head={["Time", "Who", "From", "Action", "Object"]}>
        {entries.map((e) => (
          <tr key={e.id}>
            <td className="whitespace-nowrap">{when(e.at)}</td>
            <td>{e.actor}</td>
            <td>
              <code>{e.client}</code>
            </td>
            <td>{e.action}</td>
            <td>
              <code className="break-all">{e.target}</code>
            </td>
          </tr>
        ))}
      </Table>
      <p className="text-muted">
        {entries.length === 0 ? "No entry matches." : "The latest 500 entries. Nobody can change or delete them here."}
      </p>
    </Page>
  );
}
