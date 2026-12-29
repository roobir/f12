// Virtual patches: protection against known flaws until the app itself is updated.
import { useState } from "react";
import { Link } from "wouter";
import { type PatchChoices, type PatchMode, usePatchCounts, usePatches } from "@/api/patches";
import { saveDraft, useAction, useDraft, useStatus } from "@/api/queries";
import { Failure, Field } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { NewPatches } from "@/components/new-patches";
import { PatchRow } from "@/components/patch-row";
import { State } from "@/components/state";
import { Button } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/controls";
import { defaults } from "@/lib/defaults";
import { age, decide, matching, modeOf, patchGroups, patchModes } from "@/lib/patches";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";

const bulk: Record<PatchMode, string> = { off: "Turn these off", watch: "Watch these", block: "Block these" };

const about =
  "A virtual patch stops the requests that use one known flaw. It wins time until you update the app; it does not replace the update. Patches work on every site with an attack filter, also while the site is learning. A site can choose something else on its own page.";

export function Patches() {
  const list = usePatches();
  const counts = usePatchCounts().data ?? {};
  const { data: draft, error } = useDraft();
  const operator = useAllowed("operator");
  const missing = useStatus().data?.attackFilter === false;
  const save = useAction(saveDraft);
  const [filter, setFilter] = useState({ text: "", group: "", mode: "" });
  if (!draft || !list.data) {
    const failed = error ?? list.error;
    return failed ? <Failure error={failed} /> : <Loading />;
  }
  const stored = draft.settings[0] ?? {
    kind: "settings" as const,
    id: "settings",
    version: 0,
    body: defaults().settings,
  };
  const choices = stored.body.patches;
  const change = (patches: PatchChoices) => save.mutate({ save: [{ ...stored, body: { ...stored.body, patches } }] });
  const all = list.data.patches;
  const shown = matching(all, choices, filter).toSorted(
    (a, b) => (counts[b.id]?.last ?? 0) - (counts[a.id]?.last ?? 0) || age(b) - age(a),
  );
  const own = draft.sites.map((s) => s.body).filter((s) => s.waf.mode !== "" && s.waf.patches);
  const inMode = (mode: PatchMode) => all.filter((p) => modeOf(p, choices) === mode).length;
  return (
    <Page title="Virtual patches" about={about}>
      <Card title="Overview">
        <div className="grid gap-5 sm:grid-cols-2">
          <div>
            <p>
              {count(all.length, "patch", "patches")} in list <code>{list.data.version}</code>: {inMode("block")} block,{" "}
              {inMode("watch")} watch, {inMode("off")} are off.
            </p>
            {missing && <p className="mt-1 text-muted">This F12 runs without the filter, so they do nothing.</p>}
            {inMode("block") === 0 && (
              <p className="mt-3">
                <State state="draining">Nothing is blocked yet. Patches only report what they find.</State>
              </p>
            )}
            {own.length > 0 && (
              <p className="mt-3">
                These sites have a choice of their own:{" "}
                {own.map((s, i) => (
                  <span key={s.id}>
                    {i > 0 && ", "}
                    <Link href={`/sites/${s.id}`} className="link">
                      {s.name}
                    </Link>
                  </span>
                ))}
              </p>
            )}
            <div className="mt-4">
              <NewPatches />
            </div>
          </div>
          <Field
            label="Patches without a decision"
            name="newPatches"
            help="Also those that a newer list brings. Watch only reports. After a few days without harmless requests among the finds, choose Block: that is the protection you want."
          >
            {(c) => (
              <Select
                {...c}
                disabled={!operator || save.isPending}
                options={patchModes}
                value={choices?.new ?? "watch"}
                onChange={(mode) => change({ ...choices, new: mode as PatchMode })}
              />
            )}
          </Field>
        </div>
      </Card>
      <Failure error={save.error} />
      <section className="frame overflow-hidden">
        <div className="grid gap-3 border-b p-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]">
          <Input
            type="search"
            aria-label="Search patches"
            placeholder="Search by product or CVE"
            value={filter.text}
            onChange={(e) => setFilter({ ...filter, text: e.target.value })}
          />
          <Select
            aria-label="Kind of app"
            options={[["", "All kinds of apps"], ...Object.entries(patchGroups)]}
            value={filter.group}
            onChange={(group) => setFilter({ ...filter, group })}
          />
          <Select
            aria-label="What they do"
            options={[["", "All, whatever they do"], ...patchModes]}
            value={filter.mode}
            onChange={(mode) => setFilter({ ...filter, mode })}
          />
        </div>
        {operator && shown.length > 0 && (
          <div className="flex flex-wrap items-center gap-2 border-b bg-panel/50 px-4 py-2">
            <span className="mr-auto text-muted">{count(shown.length, "patch", "patches")} shown</span>
            {patchModes.map(([mode]) => (
              <Button key={mode} disabled={save.isPending} onClick={() => change(decide(choices, shown, mode))}>
                {bulk[mode]}
              </Button>
            ))}
          </div>
        )}
        {shown.length === 0 && <p className="px-4 py-8 text-center text-muted">No patch matches this search.</p>}
        <ul>
          {shown.map((p) => (
            <PatchRow
              key={p.id}
              patch={p}
              mode={modeOf(p, choices)}
              found={counts[p.id]}
              disabled={!operator || save.isPending}
              onChange={(mode) => change(decide(choices, [p], mode))}
            />
          ))}
        </ul>
      </section>
    </Page>
  );
}
