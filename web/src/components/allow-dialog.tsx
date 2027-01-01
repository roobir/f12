// Turns a false alarm into an exception of the site, as narrow as possible unless asked otherwise.
import { useState } from "react";
import type { Exclusion, Stored } from "@/api/model";
import { saveDraft, useAction } from "@/api/queries";
import type { Attack, AttackRule } from "@/api/types";
import { describeExclusion, describeTarget, isPatch, withExclusion } from "@/lib/attacks";
import { when } from "@/lib/utils";
import { Field, Form } from "./form";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";
import { Dialog } from "./ui/dialog";

type Props = { event: Attack; rule: AttackRule; site: Stored<"sites">; onClose: () => void };

export function AllowDialog({ event, rule, site, onClose }: Props) {
  const [everywhere, setEverywhere] = useState("");
  const [whole, setWhole] = useState(rule.target && !isPatch(rule.id) ? "" : "whole");
  const saving = useAction(saveDraft);
  const exclusion: Exclusion = {
    ruleId: rule.id,
    ...(!whole && { target: rule.target }),
    ...(!everywhere && { pathKind: "exact", path: event.path }),
    note: `${rule.message}, ${when(event.at / 1000)}`,
  };
  const save = () =>
    saving.mutate({ save: [{ ...site, body: withExclusion(site.body, exclusion) }] }, { onSuccess: onClose });
  return (
    <Dialog
      open
      onClose={onClose}
      title={`Allow this on ${site.body.name}`}
      description="Do this only if you know that the request was harmless. All other rules keep working. It counts once you publish it."
    >
      <Form onSubmit={save} error={saving.error}>
        <Field label="Where">
          {(c) => (
            <Select
              {...c}
              options={[
                ["", `Only on ${event.path}`],
                ["everywhere", "On every page of this site"],
              ]}
              value={everywhere}
              onChange={setEverywhere}
            />
          )}
        </Field>
        {rule.target && !isPatch(rule.id) && (
          <Field label="What">
            {(c) => (
              <Select
                {...c}
                options={[
                  ["", `Only in the ${describeTarget(rule.target ?? "")}`],
                  ["whole", "Anywhere in the request"],
                ]}
                value={whole}
                onChange={setWhole}
              />
            )}
          </Field>
        )}
        <p className="text-muted">{describeExclusion(exclusion)}.</p>
        <div className="flex gap-2">
          <Button type="submit" look="go" disabled={saving.isPending}>
            Add exception
          </Button>
          <Button onClick={onClose}>Cancel</Button>
        </div>
      </Form>
    </Dialog>
  );
}
