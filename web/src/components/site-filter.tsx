// The attack filter of a site: its mode, its profile and what it makes exceptions for.
import { Link } from "wouter";
import type { Exclusion, Site, SiteWAF } from "@/api/model";
import { useStatus } from "@/api/queries";
import { describeExclusion } from "@/lib/attacks";
import { useAllowed } from "@/lib/roles";
import { WAFFields } from "@/pages/waf";
import { Field } from "./form";
import { Card } from "./layout";
import { QuickObject } from "./quick-object";
import { SelectOrAdd } from "./select-or-add";
import { Button } from "./ui/button";
import { Select } from "./ui/controls";

type Mode = SiteWAF["mode"];

const modes: readonly (readonly [Mode, string])[] = [
  ["learn", "Learning: report attacks, block nothing"],
  ["block", "Blocking"],
  ["", "Off"],
];
const about: Record<Mode, string> = {
  learn:
    "Use the site normally for a few days, then decide in the learning report what to allow before you start blocking.",
  block: "Requests that look like an attack get an error page and never reach the app.",
  "": "F12 does not look for attacks on this site.",
};

const apps = [
  ["", "Another app"],
  ["webdav", "Nextcloud or WebDAV"],
  ["git", "Git: Forgejo, Gitea, GitLab"],
] as const;
const aboutApp = {
  "": "Choose Nextcloud or Git if the site is one: their normal requests look like attacks.",
  webdav: "Allows synchronising. Files that people store are not searched for attacks, everything else is.",
  git: "Allows push and pull. The code that they carry is not searched for attacks, everything else is.",
};

export function FilterMode({ mode, onChange }: { mode: Mode; onChange: (mode: Mode) => void }) {
  const missing = useStatus().data?.attackFilter === false;
  return (
    <Field
      label="Attack filter"
      name="waf"
      help={missing ? "This F12 runs without the filter. Only Off can be published." : about[mode]}
    >
      {(c) => <Select {...c} options={modes} value={mode} onChange={(value) => onChange(value as Mode)} />}
    </Field>
  );
}

type Props = {
  site: Site;
  profiles: readonly (readonly [string, string])[];
  change: (part: Partial<Site>) => void;
};

export function SiteFilter({ site: { id, waf }, profiles, change }: Props) {
  const auditor = useAllowed("auditor");
  const set = (part: Partial<SiteWAF>) => change({ waf: { ...waf, ...part } });
  const exclusions = waf.exclusions ?? [];
  return (
    <Card title="Attack filter">
      <div className="grid gap-5 sm:grid-cols-2">
        <FilterMode mode={waf.mode} onChange={(mode) => set({ mode })} />
        <Field label="Filter profile" help="How strict the filter is, and how much of an upload it reads.">
          {(c) => (
            <SelectOrAdd
              {...c}
              what="filter profile"
              dialog={(props) => (
                <QuickObject kind="waf" what="filter profile" {...props}>
                  {(body, change) => <WAFFields body={body} change={change} />}
                </QuickObject>
              )}
              options={profiles}
              value={waf.profileId ?? ""}
              onChange={(id) => set({ profileId: id || undefined })}
            />
          )}
        </Field>
        {waf.mode !== "" && (
          <Field label="App" name="wafApp" help={aboutApp[waf.app ?? ""]}>
            {(c) => (
              <Select
                {...c}
                options={apps}
                value={waf.app ?? ""}
                onChange={(app) => set({ app: (app || undefined) as SiteWAF["app"] })}
              />
            )}
          </Field>
        )}
      </div>
      {auditor && waf.mode === "learn" && (
        <p className="mt-4">
          <Link href={`/attacks/${id}`} className="link">
            Open the learning report
          </Link>{" "}
          <span className="text-muted">to decide what to allow before you start blocking.</span>
        </p>
      )}
      {exclusions.length > 0 && (
        <>
          <h3 className="mt-5 mb-2 font-medium">Exceptions</h3>
          <ul className="rounded-md border">
            {exclusions.map((e) => (
              <Exception
                key={`${e.ruleId} ${e.target} ${e.pathKind} ${e.path}`}
                exclusion={e}
                onRemove={() => set({ exclusions: exclusions.filter((other) => other !== e) })}
              />
            ))}
          </ul>
        </>
      )}
    </Card>
  );
}

const Exception = ({ exclusion, onRemove }: { exclusion: Exclusion; onRemove: () => void }) => (
  <li className="flex items-center justify-between gap-3 border-t px-3 py-2 first:border-t-0">
    <span className="min-w-0 break-words">
      {describeExclusion(exclusion)}
      {exclusion.note && <span className="block text-[13px] text-muted">{exclusion.note}</span>}
    </span>
    <Button look="quiet" onClick={onRemove} aria-label={`Remove the exception for rule ${exclusion.ruleId}`}>
      Remove
    </Button>
  </li>
);
