// The learning report of a site: decide what to allow, then let the filter block the rest.
import { useState } from "react";
import { Link } from "wouter";
import type { Stored } from "@/api/model";
import { useDraft, useLearningReport } from "@/api/queries";
import type { Finding, LearningReport } from "@/api/report";
import { FindingRow } from "@/components/finding-row";
import { Failure } from "@/components/form";
import { Card, Empty, Loading, Page } from "@/components/layout";
import { StartBlocking } from "@/components/start-blocking";
import { Button } from "@/components/ui/button";
import { saveText } from "@/lib/files";
import { type Choice, type Choices, hintFor, isCovered, keyOf, toCSV } from "@/lib/report";
import { useAllowed } from "@/lib/roles";
import { count, when } from "@/lib/utils";

export function Learning({ id }: { id: string }) {
  const draft = useDraft();
  const report = useLearningReport(id);
  const site = draft.data?.sites.find((s) => s.id === id);
  const error = draft.error ?? report.error;
  if (error) return <Failure error={error} />;
  if (!draft.data || !report.data) return <Loading />;
  if (!site) {
    return (
      <Page title="No such site">
        <p className="text-muted">It was deleted.</p>
      </Page>
    );
  }
  if (report.data.groups.length === 0) return <Nothing site={site} />;
  return <Decide site={site} report={report.data} />;
}

const Nothing = ({ site }: { site: Stored<"sites"> }) => (
  <Page title={`Learning report: ${site.body.name}`}>
    <Empty
      title="Nothing to decide"
      action={
        <Button asChild>
          <Link href={`/sites/${site.id}`}>Open the site</Link>
        </Button>
      }
    >
      The filter has reported nothing for this site in the last 30 days. If people have used it normally since it began
      learning, it can start to block: set the attack filter of the site to Blocking.
    </Empty>
  </Page>
);

function Decide({ site, report }: { site: Stored<"sites">; report: LearningReport }) {
  const operator = useAllowed("operator");
  const [choices, setChoices] = useState<Choices>({});
  const [saving, setSaving] = useState<"learn" | "block" | null>(null);
  const covered = (f: Finding) => isCovered(site.body, f);
  const undecided = report.groups.filter((f) => !covered(f) && !choices[keyOf(f)]);
  const decided = Object.keys(choices).length;
  const all = (findings: Finding[], choice: Choice) =>
    setChoices({ ...choices, ...Object.fromEntries(findings.map((f) => [keyOf(f), choice])) });
  const normal = undecided.filter((f) => hintFor(f) === "normal");
  const about = `${count(report.requests, "request")} from ${count(report.visitors, "visitor")} looked like an attack between ${when(report.first / 1000)} and ${when(report.last / 1000)}. Allow what is normal for this site; the rest is blocked.`;
  const download = () => saveText(toCSV(report.groups, choices), `learning-${site.body.name}.csv`);
  return (
    <Page
      title={`Learning report: ${site.body.name}`}
      about={about}
      action={<Button onClick={download}>Download as table</Button>}
    >
      {operator && (
        <div className="frame z-20 flex flex-wrap items-center gap-2 px-4 py-3 lg:sticky lg:top-0">
          <p role="status" className="mr-auto">
            {undecided.length > 0 ? `${undecided.length} still to decide` : "Everything is decided"}
          </p>
          {normal.length > 0 && (
            <Button onClick={() => all(normal, "allow")}>Allow {normal.length} that look normal</Button>
          )}
          {undecided.length > 0 && <Button onClick={() => all(undecided, "block")}>Block the rest</Button>}
          {site.body.waf.mode !== "block" && (
            <Button disabled={decided === 0} onClick={() => setSaving("learn")}>
              Save, keep learning
            </Button>
          )}
          <Button look="go" disabled={undecided.length > 0} onClick={() => setSaving("block")}>
            {site.body.waf.mode === "block" ? "Save decisions" : "Start blocking"}
          </Button>
        </div>
      )}
      <Card flush>
        <ul>
          {report.groups.map((f) => (
            <FindingRow
              key={keyOf(f)}
              finding={f}
              choice={choices[keyOf(f)]}
              covered={covered(f)}
              onChoose={operator ? (choice) => all([f], choice) : undefined}
            />
          ))}
        </ul>
      </Card>
      {(report.hidden > 0 || report.lost > 0) && (
        <p className="text-[13px] text-muted">
          {report.hidden > 0 && `${report.hidden} rarer findings are not listed, and will be blocked. `}
          {report.lost > 0 && `${report.lost} requests came too fast to be recorded.`}
        </p>
      )}
      {saving && (
        <StartBlocking
          site={site}
          report={report}
          choices={choices}
          mode={saving}
          onDone={() => {
            setSaving(null);
            setChoices({});
          }}
          onClose={() => setSaving(null)}
        />
      )}
    </Page>
  );
}
