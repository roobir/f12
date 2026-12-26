// The button that tests the filter of one site, and the dialog with the result, to read or to print.
import { useState } from "react";
import { type ExamResult, examine } from "@/api/exam";
import { useAction } from "@/api/queries";
import { ExamReport } from "./exam-report";
import { Failure } from "./form";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

const about =
  "F12 sends known attacks and ordinary requests through the filter of this site, with its saved level and exceptions. Your app gets none of them, and they do not count as attacks.";

type Props = { site: string; label?: string; look?: "plain" | "quiet" };

export function FilterTest({ site, label = "Test the filter", look = "plain" }: Props) {
  const [result, setResult] = useState<ExamResult | null>(null);
  const [open, setOpen] = useState(false);
  const run = useAction(() => examine(site));
  const start = () => {
    setOpen(true);
    setResult(null);
    run.mutate(undefined, { onSuccess: setResult });
  };
  return (
    <>
      <Button look={look} onClick={start}>
        {label}
      </Button>
      <Dialog open={open} onClose={() => setOpen(false)} title="Test of the attack filter" description={about} wide>
        <div className="print-this">
          {run.isPending && <p role="status">Testing about 200 requests...</p>}
          <Failure error={run.error} />
          {result && <ExamReport result={result} />}
        </div>
        {result && (
          <div className="mt-6 flex gap-2">
            <Button onClick={start}>Test again</Button>
            <Button onClick={() => print()}>Print or save as PDF</Button>
          </div>
        )}
      </Dialog>
    </>
  );
}
