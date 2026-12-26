// What the attack filter found: one request by its support ID, the rules, the sites that still learn, and every event.
import { useSearchParams } from "wouter";
import { useDraft } from "@/api/queries";
import { AttackEvents, type AttackFilter, everything } from "@/components/attack-events";
import { FilterRules } from "@/components/filter-rules";
import { Failure } from "@/components/form";
import { Loading, Page } from "@/components/layout";
import { LearningList } from "@/components/learning-list";
import { SupportSearch } from "@/components/support-search";
import { TestAll } from "@/components/test-all";

const parts = [
  ["support", "Support ID"],
  ["rules", "Filter rules"],
  ["learning", "Learning reports"],
  ["test", "Test the filter"],
  ["events", "Events"],
] as const;

const jump = (id: string) => document.getElementById(id)?.scrollIntoView?.({ block: "start" });

export function Attacks() {
  const { data: draft, error } = useDraft();
  const [params, setParams] = useSearchParams();
  if (!draft) return error ? <Failure error={error} /> : <Loading />;
  const sites = draft.sites
    .filter((s) => s.body.kind === "http")
    .toSorted((a, b) => a.body.name.localeCompare(b.body.name));
  // In the address, so that a site can lead here and somebody else can open the same list.
  const filter: AttackFilter = {
    site: params.get("site") ?? "",
    outcome: params.get("outcome") ?? "",
    before: Number(params.get("before") ?? 0),
  };
  const setFilter = (next: AttackFilter) =>
    setParams(
      (now) => {
        for (const [name, value] of Object.entries(next)) value ? now.set(name, String(value)) : now.delete(name);
        return now;
      },
      { replace: true },
    );
  const showTrial = () => {
    setFilter({ ...everything, outcome: "trial" });
    jump("events");
  };
  return (
    <Page title="Attacks">
      <nav aria-label="On this page" className="flex flex-wrap gap-x-5 gap-y-1">
        {parts.map(([id, name]) => (
          <a key={id} href={`#${id}`} className="link">
            {name}
          </a>
        ))}
      </nav>
      <div id="support" className="scroll-mt-4">
        <SupportSearch sites={draft.sites} />
      </div>
      <div id="rules" className="scroll-mt-4 empty:hidden">
        <FilterRules onShowTrial={showTrial} />
      </div>
      <div id="learning" className="scroll-mt-4">
        <LearningList sites={sites} />
      </div>
      <div id="test" className="scroll-mt-4 empty:hidden">
        <TestAll sites={sites} />
      </div>
      <div id="events" className="scroll-mt-4">
        <AttackEvents sites={sites} filter={filter} setFilter={setFilter} />
      </div>
    </Page>
  );
}
