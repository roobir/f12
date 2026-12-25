// The control hosts that share a database: which one is active, and whether another can take over.
import type { ControlHost } from "@/api/control";
import { Card, Table } from "@/components/layout";
import { State } from "@/components/state";
import { when } from "@/lib/utils";

export function ControlHosts({ list }: { list: ControlHost[] }) {
  const standby = list.some((host) => host.online && !host.active);
  return (
    <Card title="Control hosts">
      <p className="mb-4 text-muted">
        {standby
          ? "One is active. If it fails, another takes over within about 15 seconds. Sites keep running meanwhile."
          : "No other control host is ready to take over. Sites keep running if this one fails, but settings cannot change."}
      </p>
      <Table head={["Name", "Version", "State"]}>
        {list.map((host) => (
          <tr key={`${host.name} ${host.active}`}>
            <td className="font-semibold">{host.name}</td>
            <td>
              <code>{host.version}</code>
            </td>
            <td>
              <ControlState host={host} />
            </td>
          </tr>
        ))}
      </Table>
    </Card>
  );
}

function ControlState({ host }: { host: ControlHost }) {
  if (!host.online) return <State state="failed">Away since {when(host.seenAt)}</State>;
  return host.active ? <State state="healthy">Active</State> : <State state="unknown">Ready to take over</State>;
}
