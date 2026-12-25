// The member table of a pool.
import type { Member, MemberState } from "@/api/model";
import { newMember } from "@/lib/defaults";
import { memberStates } from "@/pages/pool-options";
import { Card } from "./layout";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

type Props = { members: Member[]; onChange: (members: Member[]) => void };

export function MemberList({ members, onChange }: Props) {
  const set = (i: number, part: Partial<Member>) =>
    onChange(members.map((m, at) => (at === i ? { ...m, ...part } : m)));
  const number = (i: number, key: "port" | "weight" | "group", label: string) => (
    <Input
      type="number"
      min={0}
      className="w-24"
      aria-label={`${label} of member ${i + 1}`}
      value={members[i]?.[key]}
      onChange={(e) => set(i, { [key]: Number(e.target.value) })}
    />
  );
  return (
    <Card title="Members" action={<Button onClick={() => onChange([...members, newMember()])}>Add member</Button>}>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[860px] text-left">
          <thead className="text-muted">
            <tr className="[&_th]:pr-3 [&_th]:pb-2 [&_th]:font-medium">
              <th className="w-full min-w-48">Address</th>
              <th>Port</th>
              <th>Weight</th>
              <th>Group</th>
              <th>State</th>
              <th />
            </tr>
          </thead>
          <tbody className="[&_td]:pr-3 [&_td]:pb-2">
            {members.map((m, i) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: members have no ID, and an address being typed is no key
              <tr key={i}>
                <td>
                  <Input
                    mono
                    aria-label={`Address of member ${i + 1}`}
                    value={m.address}
                    placeholder="192.168.1.20 or app.internal"
                    onChange={(e) => set(i, { address: e.target.value.trim() })}
                  />
                </td>
                <td>{number(i, "port", "Port")}</td>
                <td>{number(i, "weight", "Weight")}</td>
                <td>{number(i, "group", "Group")}</td>
                <td>
                  <Select
                    className="w-56"
                    aria-label={`State of member ${i + 1}`}
                    options={memberStates}
                    value={m.state}
                    onChange={(state) => set(i, { state: state as MemberState })}
                  />
                </td>
                <td>
                  <Button
                    look="quiet"
                    aria-label={`Remove member ${i + 1}`}
                    onClick={() => onChange(members.toSpliced(i, 1))}
                  >
                    Remove
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-2 text-[13px] text-muted">
        Group 0 serves first. Higher groups stand by until too few members of the lower ones are healthy.
      </p>
    </Card>
  );
}
