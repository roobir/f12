// Offers the simple health check for pools that have none, as F12 cannot say how those are doing.
import { type Draft, saveDraft, useAction } from "@/api/queries";
import { checkAll, unchecked } from "@/lib/health-check";
import { useAllowed } from "@/lib/roles";
import { count } from "@/lib/utils";
import { Failure } from "./form";
import { State } from "./state";
import { Button } from "./ui/button";

export function CheckAll({ draft }: { draft: Draft }) {
  const operator = useAllowed("operator");
  const saving = useAction(saveDraft);
  const open = unchecked(draft).length;
  if (open === 0 || !operator) return null;
  return (
    <div className="frame flex flex-wrap items-center justify-between gap-3 px-4 py-3">
      <div>
        <State state="unchecked">
          {count(open, "pool")} without a health check. F12 cannot say whether{" "}
          {open === 1 ? "its app works" : "their apps work"}.
        </State>
        <p className="mt-0.5 pl-5 text-[13px] text-muted">
          A simple check connects to every server every ten seconds. It asks for no page. You publish it like any
          change.
        </p>
        <Failure error={saving.error} />
      </div>
      <Button disabled={saving.isPending} onClick={() => saving.mutate({ save: checkAll(draft) })}>
        Check {open === 1 ? "it" : "them all"}
      </Button>
    </div>
  );
}
