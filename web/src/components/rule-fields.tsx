// The fields of one rule of a site.
import type { Rule } from "@/api/model";
import { Field } from "./form";
import { LimitField } from "./limit-field";
import { ListInput } from "./list-input";
import { HeaderFields } from "./rule-headers";
import type { PoolOptions } from "./rules";
import { Input, Select, Switch } from "./ui/controls";

const pathKinds = [
  ["prefix", "Path starts with"],
  ["exact", "Path is exactly"],
  ["regex", "Path matches expression"],
] as const;
const actions = [
  ["pool", "Send to a pool"],
  ["redirect", "Redirect"],
  ["deny", "Deny"],
] as const;

type Props = {
  rule: Rule;
  index: number;
  pools: PoolOptions;
  signIn: boolean;
  onChange: (part: Partial<Rule>) => void;
};

export function RuleFields({ rule, index, pools, signIn, onChange }: Props) {
  const text = (label: string, key: keyof Rule, help?: string) => (
    <Field label={label} help={help}>
      {(c) => (
        <Input
          {...c}
          mono
          value={String(rule[key] ?? "")}
          onChange={(e) => onChange({ [key]: e.target.value || undefined })}
        />
      )}
    </Field>
  );
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label="Rule name" name={`rules.${index}`}>
        {(c) => <Input {...c} value={rule.name} onChange={(e) => onChange({ name: e.target.value })} />}
      </Field>
      <Field label="Method" help="Empty matches all.">
        {(c) => (
          <Input
            {...c}
            mono
            value={rule.method ?? ""}
            onChange={(e) => onChange({ method: e.target.value.toUpperCase() || undefined })}
          />
        )}
      </Field>
      <Field label="Match">
        {(c) => (
          <Select {...c} options={pathKinds} value={rule.pathKind} onChange={(pathKind) => onChange({ pathKind })} />
        )}
      </Field>
      <Field label="Path">
        {(c) => <Input {...c} mono value={rule.path} onChange={(e) => onChange({ path: e.target.value })} />}
      </Field>
      {text("Header name", "headerName", "Optional: only match requests with this header.")}
      {text("Header value", "headerValue")}
      <Field label="Allowed networks" help="Replaces the list of the site. Empty keeps it.">
        {(c) => <ListInput {...c} value={rule.allowFrom ?? []} onChange={(allowFrom) => onChange({ allowFrom })} />}
      </Field>
      <Field label="Action">
        {(c) => (
          <Select
            {...c}
            options={actions}
            value={rule.action}
            onChange={(action) => onChange({ action, ...(action !== "pool" && { limit: undefined }) })}
          />
        )}
      </Field>
      {rule.action === "redirect" && text("Redirect to", "redirectTo", "A path, or a full URL.")}
      {rule.action === "pool" && (
        <>
          <Field label="Pool">
            {(c) => (
              <Select {...c} options={pools} value={rule.poolId ?? ""} onChange={(poolId) => onChange({ poolId })} />
            )}
          </Field>
          <LimitField
            limit={rule.limit}
            help="Replaces the limit of the site for this rule. Empty keeps it."
            onChange={(limit) => onChange({ limit })}
          />
          {text("Replace path with", "pathRewrite", "Optional.")}
          <Field label="Canary pool" help="Gets a share of the requests, to try a new version.">
            {(c) => (
              <Select
                {...c}
                options={[["", "None"], ...pools.slice(1)]}
                value={rule.canaryPoolId ?? ""}
                onChange={(id) =>
                  onChange({
                    canaryPoolId: id || undefined,
                    canaryPercent: id ? (rule.canaryPercent ?? 10) : undefined,
                  })
                }
              />
            )}
          </Field>
          {rule.canaryPoolId && (
            <Field label="Canary share (%)">
              {(c) => (
                <Input
                  {...c}
                  type="number"
                  min={0}
                  max={100}
                  value={rule.canaryPercent ?? 0}
                  onChange={(e) => onChange({ canaryPercent: Number(e.target.value) })}
                />
              )}
            </Field>
          )}
          <HeaderFields rule={rule} onChange={onChange} />
        </>
      )}
      {signIn && (
        <div className="sm:col-span-2">
          <Switch
            id={`open-${index}`}
            label="Open without sign-in"
            checked={rule.open ?? false}
            onChange={(open) => onChange({ open: open || undefined })}
          >
            For programs that cannot sign in, such as webhooks and phone apps. The app has to check these itself.
          </Switch>
        </div>
      )}
    </div>
  );
}
