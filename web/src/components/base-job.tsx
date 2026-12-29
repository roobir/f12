// How a job for the base system goes: a bar, what it does now, and its log.
import { useEffect, useRef } from "react";
import type { BaseJob } from "@/api/base";
import { State } from "./state";

const names: Record<string, [now: string, done: string]> = {
  check: ["Looking for updates", "Looked for updates"],
  update: ["Installing updates", "Installed all updates"],
  nightly: ["Nightly look for updates", "Nightly look for updates"],
  restart: ["Restarting. This page answers again in about half a minute", "Restarted"],
};

export function BaseJobView({ job }: { job: BaseJob }) {
  const [now, done] = names[job.command] ?? [job.command, job.command];
  const log = useRef<HTMLPreElement>(null);
  const lines = job.log.length;
  // biome-ignore lint/correctness/useExhaustiveDependencies: a new line is the reason to scroll
  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight;
  }, [lines]);
  return (
    <section aria-label="Progress" className="grid gap-2">
      <p role="status">
        {!job.ended && <State state="draining">{now}</State>}
        {job.ended && !job.problem && <State state="healthy">{done}</State>}
        {job.problem && <State state="failed">Failed: {job.problem}</State>}
      </p>
      {!job.ended && (
        <>
          <progress
            aria-label={now}
            max={100}
            value={job.percent}
            className="h-2 w-full overflow-hidden rounded-full border bg-input [&::-moz-progress-bar]:bg-accent [&::-webkit-progress-bar]:bg-input [&::-webkit-progress-value]:bg-accent"
          />
          <p className="truncate text-[13px] text-muted">
            {job.percent}% {job.doing}
          </p>
        </>
      )}
      {lines > 0 && (
        <pre
          ref={log}
          // biome-ignore lint/a11y/noNoninteractiveTabindex: people scroll it with the keyboard
          tabIndex={0}
          className="max-h-56 overflow-auto rounded-md border bg-panel p-3 font-mono text-[12px] whitespace-pre-wrap"
        >
          {job.log.join("\n")}
        </pre>
      )}
    </section>
  );
}
