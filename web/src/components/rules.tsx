// Traffic rules of a site. The first one that matches decides, so their order matters.
import { useState } from "react";
import type { Rule } from "@/api/model";
import { newRule } from "@/lib/defaults";
import { Card } from "./layout";
import { RuleFields } from "./rule-fields";
import { Button } from "./ui/button";

export type PoolOptions = readonly (readonly [string, string])[];
type Props = { rules: Rule[]; pools: PoolOptions; signIn: boolean; onChange: (rules: Rule[]) => void };

export function RuleList({ rules, pools, signIn, onChange }: Props) {
  const [open, setOpen] = useState<number | null>(null);
  const move = (from: number, to: number) => {
    const next = [...rules];
    next.splice(to, 0, ...next.splice(from, 1));
    onChange(next);
    setOpen(null);
  };
  const add = () => {
    onChange([...rules, newRule()]);
    setOpen(rules.length);
  };
  return (
    <Card id="rules" title="Rules" action={<Button onClick={add}>Add rule</Button>}>
      {rules.length === 0 && (
        <p className="text-muted">
          No rules: every request goes to the pool above. Rules can choose another pool, redirect or deny.
        </p>
      )}
      <ol className="grid gap-2">
        {rules.map((rule, i) => (
          // Rules have no ID of their own; while one is open the list cannot be reordered.
          // biome-ignore lint/suspicious/noArrayIndexKey: see above
          <li key={i} className="rounded-lg border">
            <div className="flex flex-wrap items-center gap-2 px-3 py-2">
              <span className="w-5 text-muted">{i + 1}</span>
              <button
                type="button"
                aria-expanded={open === i}
                onClick={() => setOpen(open === i ? null : i)}
                className="mr-auto text-left"
              >
                <span className="font-medium">{rule.name || "Unnamed rule"}</span>{" "}
                <span className="text-muted">{summary(rule, pools)}</span>
              </button>
              <Button
                look="quiet"
                aria-label={`Move rule ${i + 1} up`}
                disabled={i === 0}
                onClick={() => move(i, i - 1)}
              >
                Up
              </Button>
              <Button
                look="quiet"
                aria-label={`Move rule ${i + 1} down`}
                disabled={i === rules.length - 1}
                onClick={() => move(i, i + 1)}
              >
                Down
              </Button>
              <Button
                look="quiet"
                aria-label={`Remove rule ${i + 1}`}
                onClick={() => {
                  onChange(rules.toSpliced(i, 1));
                  setOpen(null);
                }}
              >
                Remove
              </Button>
            </div>
            {open === i && (
              <div className="border-t p-4">
                <RuleFields
                  rule={rule}
                  index={i}
                  pools={pools}
                  signIn={signIn}
                  onChange={(part) => onChange(rules.with(i, { ...rule, ...part }))}
                />
              </div>
            )}
          </li>
        ))}
      </ol>
    </Card>
  );
}

function summary(rule: Rule, pools: PoolOptions): string {
  const path = { prefix: `${rule.path}*`, exact: rule.path, regex: `~ ${rule.path}` }[rule.pathKind] ?? rule.path;
  const pool = pools.find(([id]) => id === rule.poolId)?.[1] ?? "no pool chosen";
  const action =
    { deny: "is denied", redirect: `redirects to ${rule.redirectTo ?? "?"}` }[rule.action] ?? `goes to ${pool}`;
  return `${rule.method ? `${rule.method} ` : ""}${path} ${action}`;
}
