// The editor of a pool.
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { MemberList } from "@/components/members";
import { PoolConnection } from "@/components/pool-connection";
import { PoolPersistence } from "@/components/pool-persistence";
import { Input, Select } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";
import { simpleCheck, withCheck } from "@/lib/health-check";
import { usesPool } from "@/lib/quick";
import { algorithms } from "./pool-options";

export function PoolEditor({ id }: { id: string }) {
  const editor = useEditor("pools", id, "/pools", { complete: withCheck });
  const users = editor && editor !== "missing" ? editor.draft.sites.filter((s) => usesPool(s.body, id)) : [];
  return (
    <EditorPage what="pool" home="/pools" editor={editor} usedBy={users.map((s) => s.body.name)}>
      {(ready) => <Fields editor={ready} />}
    </EditorPage>
  );
}

function Fields({ editor: { body: pool, change, draft, isNew } }: { editor: Editor<"pools"> }) {
  const simple = simpleCheck(draft.monitors);
  // Until somebody chooses, a new pool shows the check that it gets.
  const proposed = isNew && pool.monitorId === undefined ? simple.monitor.id : "";
  const monitors = proposed && simple.isNew ? [simple.monitor, ...draft.monitors] : draft.monitors;
  return (
    <>
      <Card title="General">
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Name" name="name">
            {(c) => <Input {...c} value={pool.name} onChange={(e) => change({ name: e.target.value })} required />}
          </Field>
          <Field label="Load balancing" name="algorithm">
            {(c) => (
              <Select
                {...c}
                options={algorithms}
                value={pool.algorithm}
                onChange={(algorithm) => change({ algorithm })}
              />
            )}
          </Field>
          <Field label="Health monitor" name="monitorId" help="Checks the members and skips those that fail.">
            {(c) => (
              <Select
                {...c}
                options={[["", "None"], ...monitors.map((m) => [m.id, m.body.name] as const)]}
                value={pool.monitorId ?? proposed}
                onChange={(id) => change({ monitorId: id || (isNew ? "" : undefined) })}
              />
            )}
          </Field>
          <Field
            label="Minimum active members"
            name="minActive"
            help="Below this number in group 0, the standby groups help out."
          >
            {(c) => (
              <Input
                {...c}
                type="number"
                min={0}
                value={pool.minActive}
                onChange={(e) => change({ minActive: Number(e.target.value) })}
              />
            )}
          </Field>
        </div>
      </Card>
      <MemberList members={pool.members} onChange={(members) => change({ members })} />
      <Card title="Persistence">
        <PoolPersistence pool={pool} change={change} />
      </Card>
      <Card title="Connection to the members">
        <PoolConnection pool={pool} change={change} />
      </Card>
    </>
  );
}
