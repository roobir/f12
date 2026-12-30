// The scripts of a site, in the order in which they run.
import { Link } from "wouter";
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import { ScriptFields } from "@/pages/scripts";
import { Field } from "./form";
import { Card } from "./layout";
import { QuickObject } from "./quick-object";
import { SelectOrAdd } from "./select-or-add";
import { Button } from "./ui/button";

type Props = { site: Site; draft: Draft; change: (part: Partial<Site>) => void };

export function SiteScripts({ site, draft, change }: Props) {
  const chosen = site.scriptIds ?? [];
  const set = (ids: string[]) => change({ scriptIds: ids.length > 0 ? ids : undefined });
  const nameOf = (id: string) => draft.scripts.find((s) => s.id === id)?.body.name ?? "A script that was just added";
  const left = draft.scripts.filter((s) => !chosen.includes(s.id)).map((s) => [s.id, s.body.name] as const);
  return (
    <Card id="scripts" title="Scripts">
      {chosen.length > 0 && (
        <ol className="mb-4 rounded-md border">
          {chosen.map((id, i) => (
            <li key={id} className="flex flex-wrap items-center gap-2 border-t px-3 py-1.5 first:border-t-0">
              <span className="w-5 text-muted">{i + 1}</span>
              <Link href={`/scripts/${id}`} className="mr-auto font-medium hover:underline">
                {nameOf(id)}
              </Link>
              {i > 0 && (
                <Button
                  look="quiet"
                  aria-label={`Run ${nameOf(id)} earlier`}
                  onClick={() => set(chosen.with(i - 1, id).with(i, chosen[i - 1] ?? ""))}
                >
                  Up
                </Button>
              )}
              <Button
                look="quiet"
                aria-label={`Remove ${nameOf(id)} from this site`}
                onClick={() => set(chosen.toSpliced(i, 1))}
              >
                Remove
              </Button>
            </li>
          ))}
        </ol>
      )}
      <div className="sm:max-w-[50%]">
        <Field
          label="Add a script"
          name="scriptIds"
          help="Changes requests and answers in ways that no setting covers."
        >
          {(c) => (
            <SelectOrAdd
              {...c}
              what="script"
              dialog={(props) => (
                <QuickObject kind="scripts" what="script" wide {...props}>
                  {(body, change) => <ScriptFields body={body} change={change} host={site.hostnames[0]} />}
                </QuickObject>
              )}
              options={[["", left.length > 0 ? "Choose a script" : "No other script yet"], ...left]}
              value=""
              onChange={(id) => id && set([...chosen, id])}
            />
          )}
        </Field>
      </div>
    </Card>
  );
}
