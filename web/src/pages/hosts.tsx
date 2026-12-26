// The hosts that carry traffic, and whether each runs the newest settings.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useHosts, useStatus } from "@/api/queries";
import type { Host, JoinCode } from "@/api/types";
import { AddHost, StartHost } from "@/components/add-host";
import { ControlHosts } from "@/components/control-hosts";
import { Failure } from "@/components/form";
import { HostStandby } from "@/components/host-standby";
import { HostLink, HostRole, HostState, HostVersion } from "@/components/host-state";
import { Empty, Loading, Page, Table } from "@/components/layout";
import { State } from "@/components/state";
import { TrafficPicture } from "@/components/traffic-picture";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { useGroups } from "@/lib/groups";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";

export function Hosts() {
  const { data, error } = useHosts();
  const groups = useGroups();
  const admin = useAllowed("admin");
  const [adding, setAdding] = useState(false);
  const [code, setCode] = useState<JoinCode | null>(null);
  if (!data) return error ? <Failure error={error} /> : <Loading />;
  const add = admin && (
    <Button look="go" onClick={() => setAdding(true)}>
      Add host
    </Button>
  );
  const none = data.hosts.length + data.invited.length === 0;
  return (
    <Page title="Hosts" action={!none && add}>
      {none ? (
        <Empty title="No host carries traffic yet" action={add}>
          This control host only holds the settings. Add a host that visitors connect to.
        </Empty>
      ) : (
        <Table head={["Name", "Group", "Role", "Settings", "Version", "Connection", "Actions"]}>
          {data.hosts.map((host) => (
            <Row key={host.id} host={host} removable={admin && !host.local} several={data.hosts.length > 1} />
          ))}
          {data.invited.map((host) => (
            <tr key={`invited ${host.name}`}>
              <td className="font-semibold">{host.name}</td>
              <td>{host.group}</td>
              <td>
                <State state="unknown">Invited, can join until {when(host.expiresAt)}</State>
              </td>
              <td />
              <td />
              <td />
              <td />
            </tr>
          ))}
        </Table>
      )}
      {data.hosts.length > 0 && <TrafficPicture hosts={data.hosts} />}
      {data.control.length > 0 && <ControlHosts list={data.control} />}
      <Dialog open={adding} onClose={() => setAdding(false)} title="Add a host">
        <AddHost
          groups={groups}
          onAdded={(made) => {
            setAdding(false);
            setCode(made);
          }}
        />
      </Dialog>
      <Dialog open={code !== null} onClose={() => setCode(null)} title={`Start ${code?.name}`}>
        {code && <StartHost code={code} onDone={() => setCode(null)} />}
      </Dialog>
    </Page>
  );
}

type RowProps = { host: Host; removable: boolean; several: boolean };

function Row({ host, removable, several }: RowProps) {
  const own = useStatus().data;
  const [asked, setAsked] = useState(false);
  const remove = useAction(() => call("DELETE", `hosts/${host.id}`));
  return (
    <tr>
      <td>
        <span className="font-semibold whitespace-nowrap">{host.local ? "This host" : host.name}</span>
        {host.address && <span className="block text-muted">{host.address}</span>}
      </td>
      <td>{host.group}</td>
      <td>
        <HostRole host={host} />
      </td>
      <td>
        <HostState host={host} />
      </td>
      <td>
        <HostVersion host={host} own={own} />
      </td>
      <td>
        <HostLink host={host} />
      </td>
      <td>
        {(several || host.standby) && <HostStandby host={host} />}
        {removable && (
          <Button look="quiet" onClick={() => (asked ? remove.mutate() : setAsked(true))} disabled={remove.isPending}>
            {asked ? `Yes, remove ${host.name}` : "Remove"}
          </Button>
        )}
        {asked && (
          <p className="max-w-64 text-[13px] text-muted">
            It gets no more settings, but keeps serving its last ones until you stop its container.
          </p>
        )}
        <Failure error={remove.error} />
      </td>
    </tr>
  );
}
