// The result of a filter test: how much it stops, by kind, and every request where it was wrong.
import type { ReactNode } from "react";
import type { ExamAnswer, ExamResult } from "@/api/exam";
import { isAttack, isRight, kindTitle, letThrough, levelsOf, rowsOf, totalOf, verb } from "@/lib/exam";
import { cn, count, when } from "@/lib/utils";
import { TableBody } from "./layout";

export function ExamReport({ result }: { result: ExamResult }) {
  const all = totalOf(result);
  const lost = letThrough(result);
  const missed = result.answers.filter((a) => isAttack(a) && !isRight(a));
  const mistaken = result.answers.filter((a) => !isAttack(a) && !isRight(a));
  const levels = levelsOf(result);
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <div>
        <p className="text-lg font-semibold">
          The filter {verb(result.mode)} {all.stopped} of {all.attacks} attacks, and {all.mistaken} of {all.ordinary}{" "}
          ordinary requests by mistake.
        </p>
        <p className="mt-1 text-muted">
          {result.site}, {when(result.at)}. F12 {result.version}, rules {result.rules}, level {result.level}, blocking
          score {result.threshold}. {modes[result.mode]}
        </p>
      </div>
      <div className="grid grid-cols-[minmax(0,1fr)] gap-4 lg:grid-cols-2">
        <Kinds title="Attacks stopped" answers={result.answers.filter(isAttack)} good />
        <Kinds title="Ordinary requests stopped by mistake" answers={result.answers.filter((a) => !isAttack(a))} />
      </div>
      {lost.length > 0 && (
        <Part title={`Your exceptions let ${count(lost.length, "more attack")} through`} answers={lost}>
          An exception for one page and one field lets less through than one for the whole site.
        </Part>
      )}
      <Part title={`Attacks that pass: ${missed.length}`} answers={missed}>
        The app gets these, so it still has to be kept up to date.
      </Part>
      <Part title={`Ordinary requests that are stopped: ${mistaken.length}`} answers={mistaken}>
        Only a problem if people do this with your app. The attack list shows what really happened, and offers
        exceptions.
      </Part>
      {levels.length > 0 && (
        <section>
          <h3 className="mb-2 font-medium">Another filter level</h3>
          <div className="overflow-hidden rounded-md border">
            <TableBody head={["Level", "Attacks stopped", "Ordinary requests stopped"]}>
              {levels.map((t, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: the index is the level
                <tr key={i} className={cn(i + 1 === result.level && "bg-panel/60 font-medium")}>
                  <td>
                    {i + 1}
                    {i + 1 === result.level && " (now)"}
                  </td>
                  <td>
                    {t.stopped} of {t.attacks}
                  </td>
                  <td>
                    {t.mistaken} of {t.ordinary}
                  </td>
                </tr>
              ))}
            </TableBody>
          </div>
        </section>
      )}
      <p className="text-[13px] text-muted">
        This shows known kinds of attacks, many of them from the tests of the rules themselves. It says nothing about
        new ones, or about mistakes in the logic of the app, such as showing somebody else's order.
      </p>
    </div>
  );
}

const modes: Record<ExamResult["mode"], string> = {
  block: "This site is on Blocking.",
  learn: "This site is on Learning, so attacks still reach the app.",
  patches: "This site uses only virtual patches, so most of these attacks reach the app.",
  "": "The filter of this site is off, so attacks still reach the app.",
};

const Kinds = ({ title, answers, good }: { title: string; answers: ExamAnswer[]; good?: boolean }) => (
  <section className="overflow-hidden rounded-md border">
    <h3 className="px-4 py-2.5 font-medium">{title}</h3>
    <ul>
      {rowsOf(answers).map((r) => (
        <li
          key={r.kind}
          className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 border-t px-4 py-2"
        >
          <span>{kindTitle(r.kind)}</span>
          <span className="text-muted">
            {r.stopped} of {r.all}
          </span>
          <span className="col-span-2 h-1.5 overflow-hidden rounded-full bg-input">
            <span
              className={cn("block h-full", good ? "bg-accent" : "bg-pending")}
              style={{ width: `${(100 * r.stopped) / r.all}%` }}
            />
          </span>
          {r.without !== r.stopped && (
            <span className="col-span-2 text-[13px] text-muted">{r.without} without your exceptions</span>
          )}
        </li>
      ))}
    </ul>
  </section>
);

const Part = ({ title, answers, children }: { title: string; answers: ExamAnswer[]; children: ReactNode }) => (
  <section>
    <h3 className="font-medium">{title}</h3>
    {answers.length > 0 && (
      <>
        <p className="mt-0.5 mb-2 text-[13px] text-muted">{children}</p>
        <ul className="rounded-md border">
          {answers.map((a) => (
            <li key={a.id} className="border-t first:border-t-0">
              <details>
                <summary className="cursor-pointer px-3 py-2">
                  {kindTitle(a.kind)}: {a.about}
                </summary>
                <div className="grid gap-1 border-t bg-panel/40 px-3 py-2 text-[13px]">
                  <code className="break-all">
                    {a.method} {a.path}
                  </code>
                  {Object.entries(a.headers ?? {}).map(([name, value]) => (
                    <code key={name} className="break-all text-muted">
                      {name}: {value}
                    </code>
                  ))}
                  {a.body && <code className="max-h-32 overflow-y-auto break-all whitespace-pre-wrap">{a.body}</code>}
                  {(a.rules?.length ?? 0) > 0 && <p className="text-muted">Rules: {a.rules?.join(", ")}</p>}
                  {!a.stopped && a.levels?.includes(true) && (
                    <p className="text-muted">Stopped from level {a.levels.indexOf(true) + 1}.</p>
                  )}
                </div>
              </details>
            </li>
          ))}
        </ul>
      </>
    )}
  </section>
);
