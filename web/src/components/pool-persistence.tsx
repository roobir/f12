// How a pool keeps a visitor on one member.
import type { Pool } from "@/api/model";
import { persistence, sameSite } from "@/pages/pool-options";
import { Field } from "./form";
import { Input, Select } from "./ui/controls";

export type PartProps = { pool: Pool; change: (part: Partial<Pool>) => void };

export function PoolPersistence({ pool: { persistence: p }, change }: PartProps) {
  const set = (part: Partial<Pool["persistence"]>) => change({ persistence: { ...p, ...part } });
  const choose = (kind: string) =>
    change({ persistence: kind === "cookie" ? { kind, cookieName: "f12_member" } : { kind } });
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field
        label="Keep a visitor on one member by"
        name="persistence"
        help="Client address and header need Ring hash or Maglev."
      >
        {(c) => <Select {...c} options={persistence} value={p.kind} onChange={choose} />}
      </Field>
      {p.kind === "header" && (
        <Field label="Header name">
          {(c) => <Input {...c} mono value={p.header ?? ""} onChange={(e) => set({ header: e.target.value })} />}
        </Field>
      )}
      {p.kind === "cookie" && (
        <>
          <Field label="Cookie name">
            {(c) => (
              <Input {...c} mono value={p.cookieName ?? ""} onChange={(e) => set({ cookieName: e.target.value })} />
            )}
          </Field>
          <Field label="Cookie life (seconds)" help="0 ends with the browser session.">
            {(c) => (
              <Input
                {...c}
                type="number"
                min={0}
                value={p.ttlSecs ?? 0}
                onChange={(e) => set({ ttlSecs: Number(e.target.value) })}
              />
            )}
          </Field>
          <Field label="SameSite">
            {(c) => (
              <Select {...c} options={sameSite} value={p.sameSite ?? ""} onChange={(v) => set({ sameSite: v })} />
            )}
          </Field>
        </>
      )}
    </div>
  );
}
